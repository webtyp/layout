package crudview

import (
	"testing"

	"webtyp.com/model"
	"webtyp.com/view"
)

// A screen offers the camera when its record shows a child that takes photos; a screen of rows with no such child
// does not.
func TestOffersCamera_OnlyWhenAChildTakesPhotos(t *testing.T) {
	records := view.NewRecords().Caller(&clinicCaller{})
	visits := view.New(view.NewCallerLister(records, view.Ops{Module: "clinic"}, func() model.TableSlice { return &visitList{} }), &Visit{})
	visitView, err := New(Config{Can: everyoneCan, ParentID: "cv-offers", Presenter: visits, IDs: testIDs})
	if err != nil {
		t.Fatal(err)
	}
	if !visitView.OffersCamera() {
		t.Error("a visit shows its photos: its screen offers the camera")
	}
	photos := view.New(view.NewCallerLister(records, view.Ops{Module: "clinic"}, func() model.TableSlice { return &photoList{} }), &Photo{})
	photoView, err := New(Config{Can: everyoneCan, ParentID: "cv-no-camera", Presenter: photos, IDs: testIDs})
	if err != nil {
		t.Fatal(err)
	}
	if photoView.OffersCamera() {
		t.Error("a photo shows no child: its screen offers no camera")
	}
}
