//go:build wasm

package tests

import (
	"strings"
	"testing"
	"time"
	"webtyp.com/js"

	"webtyp.com/input"
	layoutapp "webtyp.com/layout/app"
	"webtyp.com/model"
	"webtyp.com/router"
	"webtyp.com/view"
)

var visitModel = model.Definition{
	Name:  "visit",
	Allow: model.Read | model.Create,
	Fields: model.Fields{
		{Name: "id", Type: model.Text(), DB: &model.FieldDB{PK: true}},
		{Name: "reason", Type: input.Text(), Label: "Reason", Item: model.ItemLabel},
	},
}

var photoModel = model.Definition{
	Name:  "photo",
	Allow: model.Read | model.Create,
	Fields: model.Fields{
		{Name: "id", Type: model.Text(), DB: &model.FieldDB{PK: true}},
		{Name: "visit_id", Type: model.Text(), Ref: &visitModel, ShownInParentForm: true},
		{Name: "file", Type: input.ScanFile(1 << 20), Label: "Attachments", Item: model.ItemLabel},
	},
}

// visit shows its photos (photo.visit_id is ShownInParentForm): its screen offers the camera.
type visit struct{ Id, Reason string }

func (r *visit) ModelName() string     { return "visit" }
func (r *visit) Schema() []model.Field { return visitModel.Fields }
func (r *visit) Pointers() []any       { return []any{&r.Id, &r.Reason} }
func (r *visit) IsNil() bool           { return r == nil }
func (r *visit) EncodeFields(w model.FieldWriter) {
	w.String("id", r.Id)
	w.String("reason", r.Reason)
}
func (r *visit) DecodeFields(model.FieldReader) {}
func (r *visit) Item() model.Item               { return model.Item{ID: r.Id, Label: r.Reason} }
func (*visit) Children() []model.Child {
	return []model.Child{{Definition: &photoModel, ParentField: "visit_id", NewList: func() model.TableSlice { return &photoList{} }}}
}

type visitList []*visit

func (l *visitList) Allow() model.Action            { return visitModel.Allow }
func (l *visitList) IsNil() bool                    { return l == nil }
func (l *visitList) Len() int                       { return len(*l) }
func (l *visitList) At(i int) model.Fielder         { return (*l)[i] }
func (l *visitList) Append() model.Fielder          { r := &visit{}; *l = append(*l, r); return r }
func (l *visitList) EncodeFields(model.FieldWriter) {}
func (l *visitList) DecodeFields(model.FieldReader) {}

type photo struct{ Id, VisitId, File string }

func (r *photo) ModelName() string     { return "photo" }
func (r *photo) Schema() []model.Field { return photoModel.Fields }
func (r *photo) Pointers() []any       { return []any{&r.Id, &r.VisitId, &r.File} }
func (r *photo) IsNil() bool           { return r == nil }
func (r *photo) EncodeFields(w model.FieldWriter) {
	w.String("id", r.Id)
	w.String("visit_id", r.VisitId)
	w.String("file", r.File)
}
func (r *photo) DecodeFields(model.FieldReader) {}
func (r *photo) Item() model.Item               { return model.Item{ID: r.Id, Label: r.File} }

type photoList []*photo

func (l *photoList) Allow() model.Action            { return photoModel.Allow }
func (l *photoList) IsNil() bool                    { return l == nil }
func (l *photoList) Len() int                       { return len(*l) }
func (l *photoList) At(i int) model.Fielder         { return (*l)[i] }
func (l *photoList) Append() model.Fielder          { r := &photo{}; *l = append(*l, r); return r }
func (l *photoList) EncodeFields(model.FieldWriter) {}
func (l *photoList) DecodeFields(model.FieldReader) {}

// emptyServer answers every call with no rows.
type emptyServer struct{}

func (emptyServer) Call(_ router.Operation, _ model.Encodable, _ model.Decodable, done func(error)) {
	done(nil)
}
func (emptyServer) Dispatch(router.Operation, model.Encodable) {}
func (emptyServer) SendFile(_ router.Operation, _ model.Encodable, _ []byte, _ model.Decodable, done func(error)) {
	done(nil)
}

// showMenuOf draws a session with screen and returns the text of the person's menu.
func showMenuOf(t *testing.T, screen view.Screen) string {
	t.Helper()
	freshAppRoot(t)
	s := view.Session{
		Name:    "clinic",
		User:    view.User{ID: "u1", Name: "Ana", Grants: []model.Grant{{Resource: "visit", Actions: model.Read | model.Create}}},
		Screens: []view.Screen{screen},
		Log:     func(...any) {},
	}
	go layoutapp.New(layoutapp.Tools{}).Show(s)
	body := js.Global().Get("document").Get("body")
	for deadline := time.Now().Add(2 * time.Second); time.Now().Before(deadline); time.Sleep(20 * time.Millisecond) {
		// textContent, not innerText: the menu is a closed <details>, its text is not rendered
		if text := body.Get("textContent").String(); strings.Contains(text, "Log out") {
			return text
		}
	}
	t.Fatal("the person's menu never showed «Log out»")
	return ""
}

// An app with a screen that takes photos gets the «Peripherals» row in the person's menu; one without does not.
func TestShow_PersonMenuOffersPeripheralsOnlyWhenAScreenTakesPhotos(t *testing.T) {
	lister := view.NewCallerLister(view.NewRecords().Caller(emptyServer{}), view.Ops{Module: "clinic"}, func() model.TableSlice { return &visitList{} })
	visits := view.Screen{ID: "visits", Label: "Visits", Icon: "visit", Permission: "visit", Presenter: view.New(lister, &visit{})}
	if text := showMenuOf(t, visits); !strings.Contains(text, "Peripherals") {
		t.Error("a screen that takes photos must add «Peripherals» to the person's menu")
	}
	plain := view.Screen{ID: "inventory", Label: "Inventario", Icon: "inventory", Permission: "visit", Help: "Shows the inventory.", PrimaryCard: &screenBody{}}
	if text := showMenuOf(t, plain); strings.Contains(text, "Peripherals") {
		t.Error("an app with no camera screen must not offer the peripheral check")
	}
}
