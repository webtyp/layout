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

type sfOfflinePerson struct {
	ID   string
	Name string
}

func (p *sfOfflinePerson) ModelName() string          { return "person" }
func (p *sfOfflinePerson) Allow() model.Action        { return model.AllActions }
func (p *sfOfflinePerson) ListsOnlyAfterSearch() bool { return true }
func (p *sfOfflinePerson) IsNil() bool                { return p == nil }
func (p *sfOfflinePerson) Pointers() []any            { return []any{&p.ID, &p.Name} }
func (p *sfOfflinePerson) Schema() []model.Field {
	return []model.Field{
		{Name: "id", Type: model.Text(), DB: &model.FieldDB{PK: true}, OmitEmpty: true, ServerOnly: true},
		{Name: "name", Type: input.Text(), Label: "Name", NotNull: true, Item: model.ItemLabel},
	}
}
func (p *sfOfflinePerson) Item() model.Item {
	return model.Item{ID: p.ID, Label: p.Name}
}
func (p *sfOfflinePerson) EncodeFields(w model.FieldWriter) {
	w.String("id", p.ID)
	w.String("name", p.Name)
}
func (p *sfOfflinePerson) DecodeFields(r model.FieldReader) {
	if v, ok := r.String("id"); ok {
		p.ID = v
	}
	if v, ok := r.String("name"); ok {
		p.Name = v
	}
}

type sfOfflinePersonList []*sfOfflinePerson

func newSfOfflinePersonList() model.TableSlice { return &sfOfflinePersonList{} }

func (l *sfOfflinePersonList) Len() int               { return len(*l) }
func (l *sfOfflinePersonList) At(i int) model.Fielder { return (*l)[i] }
func (l *sfOfflinePersonList) AtModel(i int) model.Model {
	return (*l)[i]
}
func (l *sfOfflinePersonList) AppendModel() model.Model {
	item := &sfOfflinePerson{}
	*l = append(*l, item)
	return item
}
func (l *sfOfflinePersonList) Allow() model.Action {
	return model.Read | model.Create | model.Update | model.Delete
}
func (l *sfOfflinePersonList) DecodeFields(_ model.FieldReader) {}
func (l *sfOfflinePersonList) IsNil() bool                      { return l == nil }
func (l *sfOfflinePersonList) Append() model.Fielder {
	item := &sfOfflinePerson{}
	*l = append(*l, item)
	return item
}

type sfOfflineMod struct {
	store *orm.Store
}

func (m sfOfflineMod) ModelName() string { return "m" }
func (m sfOfflineMod) Definition() model.ModuleDefinition {
	return model.ModuleDefinition{
		Name: "m",
		Entities: []model.Definition{{
			Name:  "person",
			Allow: model.AllActions,
			Rules: model.Rules{
				Create: model.HaveNoBusinessRule,
				Read:   model.HaveNoBusinessRule,
				Update: model.HaveNoBusinessRule,
				Delete: model.HaveNoBusinessRule,
			},
		}},
	}
}
func (m sfOfflineMod) MountOperations(reg crud.Registry) {
	reg.AddStoredEntity(crud.StoredEntity{
		Model:   &sfOfflinePerson{},
		NewList: func() model.ModelSlice { return &sfOfflinePersonList{} },
		Store:   m.store,
		Rules:   m.Definition().Entities[0].Rules,
	})
}

type sfLock struct{}

func (sfLock) TryLock(string) (bool, error) { return true, nil }

type sfPersister struct{}

func (sfPersister) Persist() (bool, error) { return true, nil }

type sfCtx struct{}

func (*sfCtx) OnCleanup(func()) {}

func TestCrudView_Offline_SearchFirstCreateShowsInList(t *testing.T) {
	srvDB := mem.New()
	srvLog, err := changelog.New(srvDB.(changelog.TxConn), func() model.Model { return &sfOfflinePerson{} })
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
	if err := rpc.Mount(r, rpc.DefaultPrefix, nil, nil, nil, sfOfflineMod{store: orm.GlobalStore(srvORM, srvIDs)}); err != nil {
		t.Fatalf("rpc.Mount: %v", err)
	}
	syncSrv, err := dbsync.NewServer(dbsync.ServerConfig{
		DB:        srvORM,
		Log:       srvLog,
		Rules:     []dbsync.Rule{{Model: func() model.Model { return &sfOfflinePerson{} }, Resource: "person"}},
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
		Tables: []func() model.Model{func() model.Model { return &sfOfflinePerson{} }},
		Modules: func(db *orm.DB, ids model.IDGenerator) ([]crud.Module, error) {
			return []crud.Module{sfOfflineMod{store: orm.GlobalStore(db, ids)}}, nil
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
		view.Ops{Module: "m", Page: view.Page{First: 0, Size: 20, More: true}}, newSfOfflinePersonList)
	p := view.New(b, &sfOfflinePerson{}, view.WithDescription("Personas."))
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

	var saveErr error
	p.(view.Saver).Save([]model.Model{&sfOfflinePerson{Name: "María Paz González"}}, func(err error) {
		saveErr = err
	})
	if saveErr != nil {
		t.Fatalf("Save: %v", saveErr)
	}

	rendered := v.Cards().SecondaryCard.List.(interface{ Render() *dom.Element }).Render().String()
	if !strings.Contains(rendered, "María Paz González") || !strings.Contains(rendered, "0 / 1") {
		t.Fatalf("offline create: expected María Paz González and 0 / 1 in secondary card; got:\n%s", rendered)
	}
}
