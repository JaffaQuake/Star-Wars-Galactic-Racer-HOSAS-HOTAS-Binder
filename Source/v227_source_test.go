package main

import (
	"os"
	"strings"
	"testing"
)

func TestV227ControllerAndHoverWiring(t *testing.T) {
	read := func(n string) string {
		b, e := os.ReadFile(n)
		if e != nil {
			t.Fatal(e)
		}
		return string(b)
	}
	m, p, w := read("main.go"), read("players_windows.go"), read("wheel_ffb_windows.go")
	for _, check := range []struct{ s, needle string }{
		{m, `a.setComboOptions(idPlayerSelect, []string{"Player 1", "Player 2", "Player 3", "Player 4"})`},
		{m, `startX+i*220, 1027`}, {m, `"Test Xbox A", 290, 1027`},
		{m, `togglePlayerController(controllerIndex(id))`}, {m, `uintptr(a.player)`},
		{m, `!a.selected.Load() && !a.mappingActive.Load()`},
		{p, `var players [4]*appState`}, {p, `p.startMappingAsync()`},
		{p, `old.selected.Store(false)`}, {p, `next.selected.Store(true)`},
		{p, `hosas_player%d_profiles.json`}, {p, `p.stopMapping()`},
		{m, `vigem_target_x360_get_user_index`}, {m, `uintptr(x.player+1)`},
		{m, `tab && !isTabHeader(h, pt)`}, {m, `betterHover(candidate, best)`}, {m, `message != a.lastHelp`},
		{w, `if !native {`}, {w, `!createCenteringEffect(native, i)`}, {w, `m.releaseWheelFFBLocked()`},
		{w, `m.ffb.autocenterKnown`}, {p, `trueforceAllowed(c.WheelCenteringSource, c.WheelTrueforce)`},
	} {
		if !strings.Contains(check.s, check.needle) {
			t.Errorf("missing %s", check.needle)
		}
	}
}
