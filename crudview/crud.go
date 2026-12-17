package crudview

import (
	"webtyp.com/components/searchbar"
	"webtyp.com/document"
	"webtyp.com/dom"
	"webtyp.com/fmt"
	"webtyp.com/form"
	"webtyp.com/model"
	"webtyp.com/view"
)

// Config is what a renderer needs to draw a view.Presenter — nothing about ops, transport, or
// codec: that is ALL inside the Presenter already. The module builds the Presenter via
// view.New(...) (importing view+model+router, never layout) and hands it here.
type Config struct {
	// ParentID is the DOM id the form mounts under.
	ParentID string
	// Presenter is built by the module via view.New(...). Required.
	Presenter view.Presenter
	// IDs supplies new ids for hidden text-PK auto-assignment on submit (the
	// form's composition-root injection, see form.New). Required — New fails
	// if nil. Pass unixid.NewUnixID() at your composition root.
	IDs model.IDGenerator

	// Filter is the control that narrows the list. Optional: nil renders no
	// controls band. When nil, New installs a searchbar.SearchBar carrying the
	// presenter's placeholder — the ergonomic default, not a decision imposed:
	// pass any widget.Filterable to replace it.
	Filter dom.Component

	// Scope is a selector that decides which records the list shows (e.g. which
	// professional). It is rendered in the list header, above Filter. Changing
	// it re-scopes the data: the composing module reloads its presenter;
	// crudview only renders it, and NEVER wires it to the list filter even if
	// it satisfies widget.Filterable. A value that belongs to the record is a
	// form field, never a Scope.
	Scope dom.Component

	// HideSearch drops the search bar New would install when Filter is nil: the list is short and already reached
	// by picking in Scope (one patient's records), so a search over it only takes room.
	HideSearch bool

	// List builds the row-rendering widget. Optional: nil installs a
	// targetlist.TargetList factory — the ergonomic default, not a decision
	// imposed: pass a targetdate.TargetDate (or anything satisfying
	// ListView) factory instead when the data wants a leading date/time
	// badge (the item's Badge) rather than a plain label.
	List func(selected *dom.SignalString, onSelect func(model.Item)) ListView

	// OnAfterReload se invoca al final de Reload(), justo después de que la lista
	// se re-llena con los items del presenter (list.SetItems). Recibe el list
	// concreto ya pintado, para que el consumidor acomode detalles que el widget no
	// puede derivar — p. ej. type-assert a *targetdate.TargetDate / *targethour.
	// TargetHour y setear sus campos (FreeSlots). nil = hook ausente.
	//
	// Un solo argumento a propósito: items[] no viajan (list.Items() /
	// Presenter.Items() ya los dan); lo único que NO se puede conseguir de otro
	// lado es el list concrete que Config.List construyó.
	OnAfterReload func(list ListView)

	// NewRecord returns the record a NEW draft starts from — the "+" button's
	// seed. nil (the default) starts from an empty form, which is what a screen
	// with nothing to pre-fill wants.
	//
	// Called once per "+", and it must return a FRESH record every time: a
	// shared instance would carry the previous draft's edits into the next one.
	NewRecord func() model.Model

	// Can says whether the signed-in person may do action on resource (view.BrowserDeps.Can, view.User.Can): the
	// view offers only the actions it allows — create, edit and delete on the record and on its child tables. nil
	// offers none of them (closed by default): the list still shows and opens.
	Can func(resource model.Resource, action model.Action) bool

	// Documents draws the printable documents the record and its children describe (view.PrintableRecord): the app's
	// engines and letterhead (view.BrowserDeps.Documents). Required when one does; nil otherwise.
	Documents *document.Catalog
}

// New builds the renderer around an already-constructed Presenter. It generates the form from
// Presenter.Record().Schema(), and wires save/delete to sync the form INTO Record() before
// calling Presenter.Save/Delete — crudview never talks to a Caller directly anymore.
func New(cfg Config) (*CrudView, error) {
	if cfg.Presenter == nil {
		return nil, fmt.Errf("crudview.New: Presenter is required")
	}
	if cfg.IDs == nil {
		return nil, fmt.Errf("crudview.New: IDs is required (e.g. unixid.NewUnixID())")
	}

	// A record with no widgets fails HERE, loudly — when the presenter can write
	// it (Saver/Updater): an editable record without widgets is a missing
	// declaration. A read-only presenter (a list of output rows: a plan, an
	// audit log) legitimately has no form: the view runs in standalone mode.
	_, canSave := cfg.Presenter.(view.Saver)
	_, canUpdate := cfg.Presenter.(view.Updater)
	hasChosen := false
	if ca, ok := cfg.Presenter.(view.ChosenActioner); ok && len(ca.ChosenButtons()) > 0 {
		hasChosen = true
	}
	f, err := form.New(cfg.ParentID, cfg.Presenter.Record(), cfg.IDs)
	if err != nil {
		if canSave || (canUpdate && !hasChosen) {
			return nil, err
		}
		f = nil
	}
	if f != nil {
		f.HideSubmit() // there is no Save button — auto-save (OnFieldChange) replaces it
		// The choices the app gave (view.WithOptions): the module declares the
		// field, the app decides the list.
		for _, c := range cfg.Presenter.FieldOptions() {
			f.SetOptions(c.Field, c.Options...)
		}
	}

	// The default filter keeps every existing consumer compiling: a host that
	// does not care which control it gets still gets a working search bar with
	// the presenter's placeholder. The demo injects its own — see platformd.
	filter := cfg.Filter
	if filter == nil && !cfg.HideSearch {
		searchFirst := false
		if sf, ok := cfg.Presenter.Record().(model.SearchFirst); ok {
			searchFirst = sf.ListsOnlyAfterSearch()
		}
		filter = &searchbar.SearchBar{
			Placeholder: cfg.Presenter.SearchPlaceholder(),
			Live:        !searchFirst,
		}
	}

	// The module's own start (view.WithNewRecord) unless the host passed one.
	newRecord := cfg.NewRecord
	if newRecord == nil && cfg.Presenter.NewRecord() != nil {
		newRecord = func() model.Model { return cfg.Presenter.NewRecord() }
	}

	v := &CrudView{
		form:      f,
		Presenter: cfg.Presenter,
		Filter:    filter,
		Scope:     cfg.Scope,
		NewRecord: newRecord,
		// List is passed through as-is, nil included: Init resolves the
		// same targetlist.TargetList default that a nil List would get
		// here, so there is exactly one place that decision lives.
		List:          cfg.List,
		OnAfterReload: cfg.OnAfterReload,
		can:           cfg.Can,
	}

	// The child tables the record shows in its form (model.Field.ShownInParentForm): drawn under the fields.
	children, err := newChildSections(cfg.ParentID, cfg.Presenter, cfg.IDs, cfg.Can, v.notifyError)
	if err != nil {
		return nil, err
	}
	v.children = children
	for _, c := range children {
		c.askDelete = v.askDelete // the ✕ of a row asks first, with the screen's one confirmation
		c.whenSaved = v.whenSaved // a file chosen while the record is being created waits for its id
	}
	oneRows, err := newOneRowSections(cfg.ParentID, cfg.Presenter, cfg.IDs, cfg.Can, v.notifyError)
	if err != nil {
		return nil, err
	}
	// The documents the screen prints: the record's own first, then each one-row child's (view.PrintableRecord).
	v.recordStored = dom.NewBool(false)
	selected := cfg.Presenter.Selected
	if src, ok := recordSource(v, v.recordStored); ok {
		rp, err := newReportPreview(src, selected, children, cfg.Documents, v.notifyError)
		if err != nil {
			return nil, err
		}
		v.reports = append(v.reports, rp)
		v.afterSave = append(v.afterSave, rp.changed)
	}
	for _, r := range oneRows {
		r.saveParent = v.autoSaveAction
		src, ok := rowSource(r)
		if !ok {
			continue
		}
		rp, err := newReportPreview(src, selected, children, cfg.Documents, v.notifyError)
		if err != nil {
			return nil, err
		}
		r.saved = rp.changed
		v.reports = append(v.reports, rp)
	}
	v.oneRows = oneRows
	if f != nil && len(oneRows) > 0 {
		f.OnlyKeptBesideChild(v.showsOneRow)
	}

	// Form is a Component interface: assign it only when there is a form, or a
	// typed nil would read as "has a form" in Render.
	if f != nil {
		v.Form = f
		// Auto-save: every field commit (blur/change) persists immediately — see
		// docs/ROADMAP.md "Save: auto-save". On a chosen-only screen (ChosenButtons
		// without Saver) editable fields are inputs for the chosen button, not
		// auto-saved on blur.
		if !(hasChosen && !canSave) {
			f.OnFieldChange(func() { v.autoSaveAction() })
		}
		// A file field (input.FileKind): each file dropped or picked is a new record of the entity, with the
		// form's other fields (ARCHITECTURE D46); view sends it with the transport's router.FileSender.
		if fs, ok := cfg.Presenter.(view.FileSaver); ok {
			f.OnFileChosen(func(_ string, file []byte, done func(error)) {
				rec := cfg.Presenter.Record()
				if err := f.SyncValues(rec); err != nil {
					done(err)
					return
				}
				fs.SaveFile(rec, file, done)
			})
		}
	}

	cfg.Presenter.OnChange(func() {
		if v.list != nil {
			v.paint()
		}
		v.refreshLoaded()
	})

	return v, nil
}
