package main

import (
	"os"
	"strings"
	"testing"
)

// Safeguard the known v2.2.4 UI behavior, as requested after v2.2.5
// caused missing/overlapping controls and live input monitor glitches.
func TestV226RestoresV224ScrollRendering(t *testing.T) {
	b, err := os.ReadFile("main.go")
	if err != nil {
		t.Fatal(err)
	}
	s := string(b)
	for _, want := range []string{
		"func (a *appState) redrawAfterScroll()",
		"RDW_INVALIDATE|RDW_ERASE|RDW_ALLCHILDREN|RDW_UPDATENOW",
		"a.repositionScrolledChildren()",
		"func (a *appState) updateMappingViewport()",
		"func (a *appState) mappingWheelScroll(",
		"idHeadOutput",
		"maxHeadThreshold",
	} {
		if !strings.Contains(s, want) {
			t.Errorf("rollback missing %q", want)
		}
	}
	for _, forbidden := range []string{
		"WS_CLIPCHILDREN", "repositionMappingChildren", "CB_GETDROPPEDSTATE", "procGetWindowLongPtrW",
	} {
		if strings.Contains(s, forbidden) {
			t.Errorf("v2.2.5 rendering feature still present: %q", forbidden)
		}
	}
}

func TestV226HeadThresholdPersistenceSource(t *testing.T) {
	b, err := os.ReadFile("main.go")
	if err != nil {
		t.Fatal(err)
	}
	s := string(b)
	for _, want := range []string{
		"OpenTrackYawThreshold, maxHeadThreshold",
		"OpenTrackPitchThreshold, maxHeadThreshold",
		"idHeadOutput",
	} {
		if !strings.Contains(s, want) {
			t.Errorf("OpenTrack capability missing: %q", want)
		}
	}
}
