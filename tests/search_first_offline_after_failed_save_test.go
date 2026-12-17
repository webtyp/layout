//go:build !wasm

package tests

import (
	"net/http/httptest"
	"strings"
	"testing"

	"webtyp.com/changelog"
	"webtyp.com/crud"
	"webtyp.com/dbsync"
	"webtyp.com/dom"
	wfmt "webtyp.com/fmt"
	"webtyp.com/input"
	"webtyp.com/layout/crudview"
	"webtyp.com/model"
	"webtyp.com/orm"
	"webtyp.com/router"
	"webtyp.com/router/backend/mock"
	"webtyp.com/router/backend/routertest"
	"webtyp.com/rpc"
	"webtyp.com/storage/mem"
	wtime "webtyp.com/time"
	"webtyp.com/unixid"
	"webtyp.com/view"
)

type sfOfflineFailPerson struct {
	ID   string
	Rut  string
	Name string
}

func (p *sfOfflineFailPerson) ModelName() string          { return "person" }
func (p *sfOfflineFailPerson) Allow() model.Action        { return model.AllActions }
func (p *sfOfflineFailPerson) ListsOnlyAfterSearch() bool { return true }
func (p *sfOfflineFailPerson) IsNil() bool                { return p == nil }
func (p *sfOfflineFailPerson) Pointers() []any            { return []any{&p.ID, &p.Rut, &p.Name} }
func (p *sfOfflineFailPerson) Schema() []model.Field {
	return []model.Field{
		{Name: "id", Type: model.Text(), DB: &model.FieldDB{PK: true}, OmitEmpty: true, ServerOnly: true},
		{Name: "rut", Type: input.Text(), Label: "RUT", NotNull: true, Permitted: model.Permitted{Letters: true, Numbers: true, Extra: []rune{'-', '.'}, Maximum: 30}},
		{Name: "name", Type: input.Text(), Label: "Name", NotNull: true, Item: model.ItemLabel},
	}
}
func (p *sfOfflineFailPerson) Item() model.Item {
	return model.Item{ID: p.ID, Label: p.Name}
}
func (p *sfOfflineFailPerson) EncodeFields(w model.FieldWriter) {
	w.String("id", p.ID)
	w.String("rut", p.Rut)
	w.String("name", p.Name)
}
func (p *sfOfflineFailPerson) DecodeFields(r model.FieldReader) {
	if v, ok := r.String("id"); ok {
		p.ID = v
	}
	if v, ok := r.String("rut"); ok {
		p.Rut = v
	}
	if v, ok := r.String("name"); ok {
		p.Name = v
	}
}

type sfOfflineFailPersonList []*sfOfflineFailPerson

func newSfOfflineFailPersonList() model.TableSlice { return &sfOfflineFailPersonList{} }

func (l *sfOfflineFailPersonList) Len() int               { return len(*l) }
func (l *sfOfflineFailPersonList) At(i int) model.Fielder { return (*l)[i] }
func (l *sfOfflineFailPersonList) AtModel(i int) model.Model {
	return (*l)[i]
}
func (l *sfOfflineFailPersonList) AppendModel() model.Model {
	item := &sfOfflineFailPerson{}
	*l = append(*l, item)
	return item
}
func (l *sfOfflineFailPersonList) Allow() model.Action {
	return model.Read | model.Create | model.Update | model.Delete
}
func (l *sfOfflineFailPersonList) DecodeFields(_ model.FieldReader) {}
func (l *sfOfflineFailPersonList) IsNil() bool                      { return l == nil }
func (l *sfOfflineFailPersonList) Append() model.Fielder {
	item := &sfOfflineFailPerson{}
	*l = append(*l, item)
	return item
}

type sfOfflineFailMod struct {
	store *orm.Store
}

func (m sfOfflineFailMod) ModelName() string { return "m" }
func (m sfOfflineFailMod) Definition() model.ModuleDefinition {
	return model.ModuleDefinition{
		Name: "m",
		Entities: []model.Definition{{
			Name:  "person",
			Allow: model.AllActions,
			Rules: model.Rules{
				Create: func(ctx *model.Context) error {
					p, ok := ctx.Value.(*sfOfflineFailPerson)
					if ok && p.Rut == "12345678-0" {
						return &model.FieldError{Field: "rut", Err: wfmt.Err("Digit Invalid")}
					}
					return nil
				},
				Read:   model.HaveNoBusinessRule,
				Update: model.HaveNoBusinessRule,
				Delete: model.HaveNoBusinessRule,
			},
		}},
	}
}
func (m sfOfflineFailMod) MountOperations(reg crud.Registry) {
	reg.AddStoredEntity(crud.StoredEntity{
		Model:   &sfOfflineFailPerson{},
		NewList: func() model.ModelSlice { return &sfOfflineFailPersonList{} },
		Store:   m.store,
		Rules:   m.Definition().Entities[0].Rules,
	})
}

func TestCrudView_Offline_SearchFirstCreateShowsInList_AfterFailedSave(t *testing.T) {
	srvDB := mem.New()
	srvLog, err := changelog.New(srvDB.(changelog.TxConn), func() model.Model { return &sfOfflineFailPerson{} })
	if err != nil {
		t.Fatalf("changelog.New: %v", err)
	}
	r := &mock.Router{}
	r.Configure(mock.Config{
		Authn: func(next router.HandlerFunc) router.HandlerFunc {
			return func(ctx router.Context) {
				ctx.SetUserID("u1")
				next(ctx)
			}
		},
		Authorize: func(string, model.Resource, model.Action) bool { return true },
	})
	srvORM := orm.New(srvLog)
	srvIDs, err := unixid.NewUnixID()
	if err != nil {
		t.Fatal(err)
	}
	if err := rpc.Mount(r, rpc.DefaultPrefix, nil, nil, nil, sfOfflineFailMod{store: orm.GlobalStore(srvORM, srvIDs)}); err != nil {
		t.Fatalf("rpc.Mount: %v", err)
	}
	syncSrv, err := dbsync.NewServer(dbsync.ServerConfig{
		DB:        srvORM,
		Log:       srvLog,
		Rules:     []dbsync.Rule{{Model: func() model.Model { return &sfOfflineFailPerson{} }, Resource: "person"}},
		Authorize: func(string, model.Resource, model.Action) bool { return true },
		Now:       wtime.NowNano,
	})
	if err != nil {
		t.Fatalf("dbsync.NewServer: %v", err)
	}
	syncSrv.MountAPI(r)
	ts := httptest.NewServer(routertest.Handler(r))
	defer ts.Close()

	shared := view.NewRecords()
	c, err := dbsync.Open(dbsync.ClientConfig{
		Local:  mem.New(),
		Remote: rpc.NewCaller(ts.URL),
		Origin: ts.URL,
		Tables: []func() model.Model{func() model.Model { return &sfOfflineFailPerson{} }},
		Modules: func(db *orm.DB, ids model.IDGenerator) ([]crud.Module, error) {
			return []crud.Module{sfOfflineFailMod{store: orm.GlobalStore(db, ids)}}, nil
		},
		TenantID:  "t1",
		UserID:    "u1",
		Now:       wtime.NowNano,
		Records:   shared,
		Lock:      sfLock{},
		Persister: sfPersister{},
	})
	if err != nil {
		t.Fatalf("dbsync.Open: %v", err)
	}
	defer c.Close()

	b := view.NewCallerLister(shared.Caller(c.Caller()),
		view.Ops{Module: "m", Page: view.Page{First: 0, Size: 20, More: true}}, newSfOfflineFailPersonList)
	p := view.New(b, &sfOfflineFailPerson{}, view.WithDescription("Personas."))
	ids, err := unixid.NewUnixID()
	if err != nil {
		t.Fatal(err)
	}
	v, err := crudview.New(crudview.Config{
		ParentID:  "person",
		Presenter: p,
		IDs:       ids,
		Can:       func(model.Resource, model.Action) bool { return true },
	})
	if err != nil {
		t.Fatalf("crudview.New: %v", err)
	}
	v.Init(&sfCtx{})
	v.Reload(nil)
	v.New()

	// 1er guardado: falla en rut
	var firstErr error
	p.(view.Saver).Save([]model.Model{&sfOfflineFailPerson{Rut: "12345678-0", Name: "María Paz González"}}, func(err error) {
		firstErr = err
	})
	if firstErr == nil {
		t.Fatal("expected first Save to fail with rut FieldError")
	}

	// Cierra/abre y 2do guardado con RUT válido
	v.New()
	var secondErr error
	p.(view.Saver).Save([]model.Model{&sfOfflineFailPerson{Rut: "22333444-K", Name: "María Paz González"}}, func(err error) {
		secondErr = err
	})
	if secondErr != nil {
		t.Fatalf("second Save: %v", secondErr)
	}

	rendered := v.Cards().SecondaryCard.List.(interface{ Render() *dom.Element }).Render().String()
	if !strings.Contains(rendered, "María Paz González") || !strings.Contains(rendered, "0 / 1") {
		t.Fatalf("offline create after failed save: expected María Paz González and 0 / 1 in secondary card; got:\n%s", rendered)
	}
}
