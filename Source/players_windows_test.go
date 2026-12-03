//go:build windows

package main

import (
	"encoding/json"
	"os"
	"testing"
)

func TestV227PlayerPersistenceIsolation(t *testing.T) {
	t.Setenv("LOCALAPPDATA", t.TempDir())
	for i := 0; i < 4; i++ {
		c := defaultConfig()
		c.PollingHz = []int{100, 200, 500, 1000}[i]
		c.Bindings["A"] = binding{Kind: "button", Button: i + 1}
		a := &appState{player: i, cfg: c}
		a.profiles = defaultProfileCollection(c)
		a.profiles.CycleEnabled[i] = false
		a.profiles.CycleBinding = &binding{Kind: "button", Button: i + 10}
		if err := a.persistProfiles(c); err != nil {
			t.Fatal(err)
		}
		if i == 0 && a.playerProfilesPath() != profilesFilePath() {
			t.Fatal("legacy path changed")
		}
	}
	for i := 0; i < 4; i++ {
		a := &appState{player: i, cfg: defaultConfig()}
		if err := a.loadProfiles(); err != nil {
			t.Fatal(err)
		}
		if a.cfg.Bindings["A"].Button != i+1 || a.cfg.PollingHz != []int{100, 200, 500, 1000}[i] || a.profiles.CycleEnabled[i] || a.profiles.CycleBinding.Button != i+10 {
			t.Fatalf("cross-player state leak %d", i)
		}
	}
}
func TestV227CenteringMigration(t *testing.T) {
	if defaultConfig().WheelCenteringSource != "Native" {
		t.Fatal("fresh default")
	}
	c := defaultConfig()
	c.WheelCenteringSource = ""
	c.WheelCenteringStrength = 42
	raw, err := json.Marshal(defaultProfileCollection(c))
	if err != nil {
		t.Fatal(err)
	}
	p, err := readProfileCollection(raw)
	if err != nil {
		t.Fatal(err)
	}
	if p.Slots[0].WheelCenteringSource != "Application" || p.Slots[0].WheelCenteringStrength != 42 {
		t.Fatal("legacy spring choice lost")
	}
	c.WheelCenteringSource = "Native"
	raw, _ = json.Marshal(defaultProfileCollection(c))
	p, err = readProfileCollection(raw)
	if err != nil || p.Slots[0].WheelCenteringSource != "Native" {
		t.Fatal("native persistence failed")
	}
	t.Setenv("LOCALAPPDATA", t.TempDir())
	raw, _ = json.Marshal(c)
	if err = os.WriteFile(configPath(), raw, 0644); err != nil {
		t.Fatal(err)
	}
	got := defaultConfig()
	loadConfig(&got)
	if got.WheelCenteringSource != "Native" {
		t.Fatal("active config lost native")
	}
}
func TestV227RumbleRoutesToOwningController(t *testing.T) {
	old := players
	defer func() { players = old }()
	for i := range players {
		players[i] = &appState{player: i}
	}
	// Invoke registered callback via its Go implementation's routing helper.
	routePlayerRumble(2, 128, 64)
	for i, p := range players {
		want := uint32(0)
		if i == 1 {
			want = 128
		}
		if p.xbox.rumbleLarge.Load() != want {
			t.Fatalf("rumble leak to player %d", i+1)
		}
	}
	if players[1].xbox.rumbleSmall.Load() != 64 {
		t.Fatal("small motor not routed")
	}
}
