package crudview

import (
	"testing"

	"webtyp.com/input"
	"webtyp.com/model"
	"webtyp.com/msgtype"
	"webtyp.com/router"
	"webtyp.com/view"
	"webtyp.com/view/conformance"
)

var siteSettingsModel = model.Definition{
	Name:               "site_settings_stub",
	OneRecordPerTenant: true,
	Fields: model.Fields{
		{Name: "id", Type: model.Text(), DB: &model.FieldDB{PK: true}, ServerOnly: true},
		{Name: "domain", Type: input.Text(), Label: "Domain"},
	},
}

// SiteSettingsStub is a table that keeps one record per organization (definitionc generates OneRecordPerTenant).
type SiteSettingsStub struct{ Id, Domain string }

func (r *SiteSettingsStub) ModelName() string        { return siteSettingsModel.Name }
func (r *SiteSettingsStub) Schema() []model.Field    { return siteSettingsModel.Fields }
func (r *SiteSettingsStub) Pointers() []any          { return []any{&r.Id, &r.Domain} }
func (r *SiteSettingsStub) IsNil() bool              { return r == nil }
func (r *SiteSettingsStub) OneRecordPerTenant() bool { return true }
func (r *SiteSettingsStub) EncodeFields(w model.FieldWriter) {
	w.String("id", r.Id)
	w.String("domain", r.Domain)
}
func (r *SiteSettingsStub) DecodeFields(rd model.FieldReader) {
	r.Id, _ = rd.String("id")
	r.Domain, _ = rd.String("domain")
}
func (r *SiteSettingsStub) Item() model.Item { return model.Item{ID: r.Id, Label: r.Domain} }

func oneRecordView(t *testing.T, rows []view.Record, opts ...view.Option) (*CrudView, *conformance.FakeLister) {
	t.Helper()
	fl := &conformance.FakeLister{Rows: rows}
	v, err := New(Config{Can: everyoneCan, ParentID: "site", Presenter: view.New(fl, &SiteSettingsStub{}, opts...), IDs: testIDs})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	v.Init(&fakeCtx{})
	return v, fl
}

// The screen of a table with one record per organization is that record's form, already open: no list, no «+».
func TestOneRecordPerTenant_OpensItsRecordWithNoList(t *testing.T) {
	v, _ := oneRecordView(t, []view.Record{&SiteSettingsStub{Id: "s1", Domain: "example.com"}})
	v.Reload(nil)
	if got := v.selected.Get(); got != "s1" {
		t.Fatalf("selected %q after the read, want the one record s1", got)
	}
	if c := v.Cards(); c.SecondaryCard.List != nil || c.SecondaryCard.Footer != nil || c.SecondaryCard.Controls != nil {
		t.Fatal("a one-record screen must have no side card (list, «+», controls)")
	}
}

// With no record yet, the screen opens the new draft: the person fills the one record in place.
func TestOneRecordPerTenant_WithoutItsRecordOpensTheDraft(t *testing.T) {
	v, _ := oneRecordView(t, nil)
	v.Reload(nil)
	if !v.composing.Get() || v.selected.Get() != "" {
		t.Fatalf("composing=%v selected=%q, want the new draft open", v.composing.Get(), v.selected.Get())
	}
}

// A chosen-record button says what it is doing while it runs and what it did when it ends without error, and its
// Args get the record's key even when the form never sends it (a server-only id).
func TestChosenButton_TellsWhileRunningThenWhenDone(t *testing.T) {
	publish := router.Operation{Module: "site", Entity: siteSettingsModel.Name, Action: model.Update}
	var gotID string
	v, fl := oneRecordView(t, []view.Record{&SiteSettingsStub{Id: "s1", Domain: "example.com"}},
		view.WithButtonForChosen(view.ChosenButton{Operation: publish, Label: "Publish", WhileRunning: "Publishing", WhenDone: "Site published",
			Args: func(chosen model.Model) model.Encodable { gotID = chosen.(*SiteSettingsStub).Id; return chosen }}))
	told := &recordingNotifier{}
	v.UseNotifier(told)
	v.Reload(nil)
	v.chosenButtonRequest(v.chosenButtons()[0])
	if len(fl.Ran) != 1 {
		t.Fatalf("Ran = %v, want the publish", fl.Ran)
	}
	if gotID != "s1" {
		t.Fatalf("Args got id %q, want s1: the button must know which record it acts on", gotID)
	}
	want := []bulkNotifyEntry{{msgtype.Info, "Publishing"}, {msgtype.Success, "Site published"}}
	var got []bulkNotifyEntry
	for _, e := range told.entries {
		if e.msg == "Publishing" || e.msg == "Site published" {
			got = append(got, e)
		}
	}
	if len(got) != 2 || got[0] != want[0] || got[1] != want[1] {
		t.Fatalf("told %v, want %v", told.entries, want)
	}
}
