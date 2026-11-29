package layout

import (
	"webtyp.com/components/countbadge"
	"webtyp.com/dom"
	"webtyp.com/fmt"
	"webtyp.com/svg"
	"webtyp.com/view"
)

// NewUIModule returns an implementation of UIModule with an optional onActivate hook. The capabilities of the
// screen (Activate, notifier, badge) are read from cards.PrimaryCard.
func NewUIModule(id, label string, icon svg.Icon, cards Cards, onActivate ...func()) UIModule {
	var act func()
	if len(onActivate) > 0 {
		act = onActivate[0]
	}
	return &uiModule{
		id:         id,
		label:      label,
		icon:       icon,
		cards:      cards,
		onActivate: act,
	}
}

type uiModule struct {
	id         string
	label      string
	icon       svg.Icon
	cards      Cards
	onActivate func()
}

func (m *uiModule) ModelName() string { return m.id }
func (m *uiModule) Label() string     { return m.label }
func (m *uiModule) Icon() svg.Icon    { return m.icon }
func (m *uiModule) Cards() Cards      { return m.cards }
func (m *uiModule) Activate() {
	if m.onActivate != nil {
		m.onActivate()
	} else if act, ok := m.cards.PrimaryCard.(interface{ Activate() }); ok {
		act.Activate()
	}
}

func (m *uiModule) UseNotifier(n view.Notifier) {
	if u, ok := m.cards.PrimaryCard.(view.UsesNotifier); ok {
		u.UseNotifier(n)
	}
}

func (m *uiModule) Badge() *countbadge.CountBadge {
	if b, ok := m.cards.PrimaryCard.(Badged); ok {
		return b.Badge()
	}
	return nil
}

var _ UIModule = (*uiModule)(nil)
var _ view.UsesNotifier = (*uiModule)(nil)
var _ Badged = (*uiModule)(nil)

// NewGroupUIModule returns an implementation of GroupModule that wraps child UIModules.
func NewGroupUIModule(id, label string, icon svg.Icon, children []UIModule) UIModule {
	return &uiGroupModule{
		id:       id,
		label:    label,
		icon:     icon,
		children: children,
	}
}

type uiGroupModule struct {
	id       string
	label    string
	icon     svg.Icon
	children []UIModule
}

func (m *uiGroupModule) ModelName() string    { return m.id }
func (m *uiGroupModule) Label() string        { return m.label }
func (m *uiGroupModule) Icon() svg.Icon       { return m.icon }
func (m *uiGroupModule) Cards() Cards         { return Cards{} }
func (m *uiGroupModule) Children() []UIModule { return m.children }
func (m *uiGroupModule) Activate() {
	if len(m.children) > 0 {
		m.children[0].Activate()
	}
}

func (m *uiGroupModule) UseNotifier(n view.Notifier) {
	for _, ch := range m.children {
		if u, ok := ch.(view.UsesNotifier); ok {
			u.UseNotifier(n)
		}
	}
}

func (m *uiGroupModule) Badge() *countbadge.CountBadge {
	return SumBadges(m.children)
}

// SumBadges combines the CountBadges of every Badged module in modules into a
// single reactive badge (sum of visible positive counts; Danger if any child
// badge is Danger). Returns nil when no module exposes a badge.
func SumBadges(modules []UIModule) *countbadge.CountBadge {
	var childBadges []*countbadge.CountBadge
	anyDanger := false
	for _, ch := range modules {
		if b, ok := ch.(Badged); ok {
			if cb := b.Badge(); cb != nil {
				childBadges = append(childBadges, cb)
				if cb.Danger {
					anyDanger = true
				}
			}
		}
	}
	if len(childBadges) == 0 {
		return nil
	}
	total := func() int {
		sum := 0
		for _, cb := range childBadges {
			if cb.Visible != nil && !cb.Visible.Get() {
				continue
			}
			if cb.Count != nil {
				n, err := fmt.Convert(cb.Count.Get()).Int()
				if err == nil && n > 0 {
					sum += n
				}
			}
		}
		return sum
	}
	return &countbadge.CountBadge{
		Count:   dom.DeriveString(func() string { return fmt.Sprint(total()) }),
		Visible: dom.DeriveBool(func() bool { return total() > 0 }),
		Danger:  anyDanger,
	}
}

var _ GroupModule = (*uiGroupModule)(nil)
var _ view.UsesNotifier = (*uiGroupModule)(nil)
var _ Badged = (*uiGroupModule)(nil)
