//go:build !wasm

package layout

import (
	"testing"

	"webtyp.com/components/countbadge"
	. "webtyp.com/dom"
	"webtyp.com/svg"
)

// badgedModule is a nav entry with a bubble: all SumBadges reads.
type badgedModule struct{ badge *countbadge.CountBadge }

func (m badgedModule) ModelName() string             { return "m" }
func (m badgedModule) Label() string                 { return "m" }
func (m badgedModule) Icon() svg.Icon                { return "" }
func (m badgedModule) Cards() Cards                  { return Cards{} }
func (m badgedModule) Activate()                     {}
func (m badgedModule) Badge() *countbadge.CountBadge { return m.badge }

func bubble(count string, level countbadge.Level) badgedModule {
	return badgedModule{&countbadge.CountBadge{Count: NewString(count), Visible: NewBool(count != "0"), Level: countbadge.Fixed(level)}}
}

func TestSumBadges_ShowsTheMostUrgentLevelAndOnlyItsCount(t *testing.T) {
	sum := SumBadges([]UIModule{bubble("3", countbadge.Notice), bubble("2", countbadge.Warning), bubble("4", countbadge.Warning)})
	if sum.CurrentLevel() != countbadge.Warning || sum.Count.Get() != "6" {
		t.Fatalf("want Warning 6 (the two warnings, not the 3 notices), got level %d count %s", sum.CurrentLevel(), sum.Count.Get())
	}
}

func TestSumBadges_AHiddenBubbleNeitherCountsNorRaisesTheLevel(t *testing.T) {
	sum := SumBadges([]UIModule{bubble("3", countbadge.Notice), bubble("0", countbadge.Error)})
	if sum.CurrentLevel() != countbadge.Notice || sum.Count.Get() != "3" || !sum.Visible.Get() {
		t.Fatalf("want a visible Notice 3, got level %d count %s visible %v", sum.CurrentLevel(), sum.Count.Get(), sum.Visible.Get())
	}
}

func TestSumBadges_FollowsAChildThatChangesLevel(t *testing.T) {
	level := countbadge.Warning
	child := badgedModule{&countbadge.CountBadge{Count: NewString("1"), Visible: NewBool(true), Level: func() countbadge.Level { return level }}}
	sum := SumBadges([]UIModule{bubble("5", countbadge.Notice), child})
	if sum.CurrentLevel() != countbadge.Warning {
		t.Fatalf("want Warning, got %d", sum.CurrentLevel())
	}
	level = countbadge.Error // a pending change was refused
	if sum.CurrentLevel() != countbadge.Error || sum.Count.Get() != "1" {
		t.Fatalf("want Error 1, got level %d count %s", sum.CurrentLevel(), sum.Count.Get())
	}
}
