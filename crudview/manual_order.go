package crudview

import (
	. "webtyp.com/dom"
	. "webtyp.com/html"

	"webtyp.com/fmt"
	"webtyp.com/lang"
	"webtyp.com/view"
	"webtyp.com/widget"
)

const (
	textPosition lang.Text = "Position"
	textMoveUp   lang.Text = "Move up"
	textMoveDown lang.Text = "Move down"

	moveUpName   = "cv-move-up"
	moveDownName = "cv-move-down"
)

var (
	clsOrdered    = NameCrudView.Class("ordered")
	clsOrder      = NameCrudView.Class("order")
	clsOrderPlace = NameCrudView.Class("order-place")
	clsOrderBtn   = NameCrudView.Class("order-btn")
)

// orderBar is where the open record is in a list people order by hand (view.WithManualOrder), and the two buttons
// that move it. The place is shown, never typed.
type orderBar struct {
	records             view.ManualOrderer
	place               int
	text                *SignalString // «2 / 6»; "" = no place to show, and the bar hides
	first, last, moving *SignalBool
}

func newOrderBar(p view.Presenter) *orderBar {
	records, ok := p.(view.ManualOrderer)
	if !ok || !records.OrderedByHand() {
		return nil
	}
	return &orderBar{records: records, text: NewString(""), first: NewBool(false), last: NewBool(false), moving: NewBool(false)}
}

// refreshOrder reads again where the open record is. A draft, a searched list and a person who may not edit have none.
func (v *CrudView) refreshOrder() {
	o := v.order
	if o == nil {
		return
	}
	of := 0
	o.place = 0
	if _, can := v.updater(); can && v.selected.Get() != "" {
		o.place, of = o.records.Place(v.selected.Get())
	}
	if o.place == 0 {
		o.text.Set("")
		return
	}
	o.first.Set(o.place == 1)
	o.last.Set(o.place == of)
	o.text.Set(fmt.Sprintf("%d / %d", o.place, of))
}

// moveChosen takes the open record by places: -1 is one up.
func (v *CrudView) moveChosen(by int) {
	o := v.order
	if o.place == 0 || o.moving.Get() {
		return
	}
	o.moving.Set(true)
	o.records.Move(v.selected.Get(), o.place+by, func(err error) {
		o.moving.Set(false)
		if err != nil {
			v.NotifyError(textPosition, err)
		}
		v.paint()
	})
}

// renderOrder draws the bar over the form.
func (v *CrudView) renderOrder(form Component) *Element {
	o := v.order
	button := func(name string, label lang.Text, by int, atEnd *SignalBool) *Element {
		return Button().Attr("type", "button").Attr("name", name).Set(clsOrderBtn.AsAttr()).
			Text(lang.Translate(label).String()).
			BindAttrBool("disabled", DeriveBool(func() bool {
				end, moving := atEnd.Get(), o.moving.Get()
				return end || moving
			})).
			OnClick(func(Event) { v.moveChosen(by) })
	}
	bar := Div().Set(clsOrder.AsAttr()).
		BindStateFunc(widget.Open, func() bool { return o.text.Get() != "" }).
		Child(
			Span().Set(clsOrderPlace.AsAttr()).Attr("role", "status").
				BindTextFunc(func() string { return lang.Translate(textPosition).String() + " " + o.text.Get() }),
			button(moveUpName, textMoveUp, -1, o.first),
			button(moveDownName, textMoveDown, 1, o.last),
		)
	return Div().Set(clsOrdered.AsAttr()).Child(bar, form)
}
