package main

import (
	"os"
	"strings"
	"testing"
)

func TestV224DualMappingAndScrollablePanelSource(t *testing.T) {
	b, e := os.ReadFile("main.go")
	if e != nil {
		t.Fatal(e)
	}
	s := string(b)
	for _, sub := range []string{"secondaryKey(bo.Key)", "mappingBindingPressed(c, bo.Key", "idSecondLearnBase+i", "idSecondClearBase+i", "idMappingScroll", "mappingWheelScroll", "updateMappingViewport", "idHeadEnabled", "idHeadYawThreshold", "idHeadPitchThreshold", "applyHeadTracking(&rep, c", "HEADRECENTER"} {
		if !strings.Contains(s, sub) {
			t.Errorf("missing feature %s", sub)
		}
	}
}
func TestV224HapticsOptInSource(t *testing.T) {
	b, e := os.ReadFile("main.go")
	if e != nil {
		t.Fatal(e)
	}
	h, err := os.ReadFile("players_windows.go")
	if err != nil {
		t.Fatal(err)
	}
	s := string(b) + string(h)
	for _, sub := range []string{"WheelHapticsEnabled", "c.WheelHapticsEnabled", "Enable wheel haptics (opt in)", "audioRumbleWanted.Store(ap > 0 || trueforce)", "if !active", "releaseHapticsLocked"} {
		if !strings.Contains(s, sub) {
			t.Errorf("missing haptics safety guard %s", sub)
		}
	}
}
