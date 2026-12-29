package crudview

import (
	"testing"

	"webtyp.com/model"
	"webtyp.com/router"
	"webtyp.com/view"
)

// room is a record people put in order.
type room struct {
	Device
	Position int64
}

func (r *room) IsNil() bool { return r == nil }
func (r *room) Schema() []model.Field {
	return append(append([]model.Field(nil), r.Device.Schema()...), model.Field{Name: "position", Type: model.Int()})
}
func (r *room) Pointers() []any { return append(r.Device.Pointers(), &r.Position) }

type roomList []*room

func (l *roomList) Len() int               { return len(*l) }
func (l *roomList) At(i int) model.Fielder { return (*l)[i] }
func (l *roomList) Allow() model.Action    { return model.Read | model.Create | model.Update }
func (l *roomList) IsNil() bool            { return l == nil }
func (l *roomList) Append() model.Fielder {
	r := &room{}
	*l = append(*l, r)
	return r
}
func (l *roomList) DecodeFields(model.FieldReader) {}

// roomCaller answers three rooms in order and accepts every change.
type roomCaller struct{}

func (roomCaller) Call(op router.Operation, _ model.Encodable, into model.Decodable, done func(error)) {
	if l, ok := into.(*roomList); ok && op.Action == model.Read {
		for i, name := range []string{"North", "Centre", "South"} {
			*l = append(*l, &room{Device: Device{Id: name, Name: name}, Position: int64(i + 1)})
		}
	}
	done(nil)
}
func (roomCaller) Dispatch(router.Operation, model.Encodable) {}

// newRooms is a screen over records people put in order.
func newRooms(t *testing.T) *CrudView {
	t.Helper()
	lister := view.NewCallerLister(view.NewRecords().Caller(roomCaller{}), view.Ops{Module: "m", Page: view.Page{First: view.All}},
		func() model.TableSlice { return &roomList{} })
	v, err := New(Config{ParentID: "rooms", Presenter: view.New(lister, &room{}, view.WithManualOrder("position")), IDs: testIDs, Can: everyoneCan})
	if err != nil {
		t.Fatal(err)
	}
	return v
}
