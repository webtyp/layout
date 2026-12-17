package platformd

import "testing"

func TestFormatCountdown(t *testing.T) {
	cases := []struct {
		sec  int
		want string
	}{
		{120, "2:00"},
		{65, "1:05"},
		{9, "0:09"},
		{0, "0:00"},
		{-3, "0:00"},
	}
	for _, tc := range cases {
		if got := formatCountdown(tc.sec); got != tc.want {
			t.Errorf("formatCountdown(%d) = %q, want %q", tc.sec, got, tc.want)
		}
	}
}

func TestIdleGuard_WarningStayAndFire(t *testing.T) {
	kept := 0
	fired := 0
	g := newIdleGuard(1800, func() { fired++ }, func() { kept++ })
	if g.warnSec != idleWarningSeconds || g.dialog == nil {
		t.Fatalf("expected 120s warning dialog for 30min idle timeout, got warnSec=%d dialog=%v", g.warnSec, g.dialog)
	}
	g.openWarning()
	if !g.warnOpen || g.countdown.Get() != "2:00" {
		t.Fatalf("warning not opened properly: open=%v countdown=%q", g.warnOpen, g.countdown.Get())
	}
	g.stay()
	if g.warnOpen || kept != 1 || fired != 0 {
		t.Fatalf("stay() should close warning and call keepAlive: open=%v kept=%d fired=%d", g.warnOpen, kept, fired)
	}
	g.openWarning()
	g.fireIdle()
	if g.warnOpen || fired != 1 {
		t.Fatalf("fireIdle() should close warning and fire onIdle once: open=%v fired=%d", g.warnOpen, fired)
	}
}
