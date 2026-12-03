//go:build windows

package main

import (
	"fmt"
	"path/filepath"
	"sync"
	"time"
	"unsafe"
)

var players [4]*appState
var controllerIDs = [4]int{idStart, idController2, idController3, idController4}
var controllerStartMu, sharedWinMMMu sync.Mutex
var procWindowFromPoint227 = user32.NewProc("WindowFromPoint")
var procGetParent227 = user32.NewProc("GetParent")
var procGetAncestor227 = user32.NewProc("GetAncestor")
var procEnableWindow227 = user32.NewProc("EnableWindow")

func boolParam(v bool) uintptr {
	if v {
		return 1
	}
	return 0
}
func playerByIndex(i int) *appState {
	if i < 0 || i >= len(players) {
		return nil
	}
	return players[i]
}
func controllerIndex(id int) int {
	for i, v := range controllerIDs {
		if v == id {
			return i
		}
	}
	return -1
}
func controllerLabel(i int, starting, active bool) string {
	if starting {
		return fmt.Sprintf("Initiating Controller %d...", i+1)
	}
	if active {
		return fmt.Sprintf("Stop Xbox Controller %d", i+1)
	}
	return fmt.Sprintf("Initiate Xbox Controller %d", i+1)
}
func playerConfigPath(i int) string {
	return filepath.Join(filepath.Dir(configPath()), fmt.Sprintf("hosas_player%d_config.json", i+1))
}
func (a *appState) playerProfilesPath() string {
	if a.player == 0 {
		return profilesFilePath()
	}
	return filepath.Join(filepath.Dir(configPath()), fmt.Sprintf("hosas_player%d_profiles.json", a.player+1))
}
func initOtherPlayers(root *appState) {
	for i := 1; i < len(players); i++ {
		a := &appState{player: i, playerUI: root.playerUI, hwnd: root.hwnd, di: root.di, stopCh: make(chan struct{}), keyboardDown: make(map[uint16]bool)}
		a.xbox.player = i
		a.xboxSlot.Store(-1)
		a.cfg = defaultConfig()
		a.cfg.LeftID = -1
		a.cfg.RightID = -1
		loadConfigFrom(&a.cfg, playerConfigPath(i))
		initAxisProfiles(&a.cfg)
		if err := a.loadProfiles(); err != nil {
			a.postStatus("Profile load warning: " + err.Error())
		}
		if normalizeInputBackend(a.cfg.InputBackend) == "WinMM" {
			a.devices = enumerateDevices()
		}
		players[i] = a
	}
	root.refreshXboxUI()
}
func selectPlayer(i int) {
	next := playerByIndex(i)
	old := app
	if next == nil || next == old {
		return
	}
	if old.captureBusy.Load() {
		comboSetIndex(idPlayerSelect, old.player)
		old.postStatus("Wait for input learning/detection to finish before switching players.")
		return
	}
	old.flushTuningWhenDue(true)
	old.savePlayerConfig()
	old.selected.Store(false)
	app = next
	next.selected.Store(true)
	next.applyingProfile = true
	next.closeCombo(false)
	if next.tuning != nil {
		next.cfgMu.RLock()
		next.tuning.draft = cloneAxisProfiles(next.cfg.Tuning)
		next.cfgMu.RUnlock()
		next.tuning.entries = nil
	}
	next.populateCombos()
	next.applyConfigToUI()
	next.updateBindingLabels()
	next.refreshProfileButtons()
	if next.tuning != nil {
		next.cfgMu.RLock()
		next.tuning.draft = cloneAxisProfiles(next.cfg.Tuning)
		next.cfgMu.RUnlock()
		next.tuning.entries = nil
	}
	next.applyingProfile = false
	next.visualsPaused = false
	next.updateContextVisibility()
	next.refreshXboxUI()
	next.refreshMonitor()
	if next.xboxReady.Load() {
		setText(next.controls[idStatus], next.mappingStatus())
	} else {
		setText(next.controls[idStatus], fmt.Sprintf("Player %d selected. Virtual Xbox disconnected.", i+1))
	}
	next.drainStatus()
}
func togglePlayerController(i int) {
	p := playerByIndex(i)
	if p == nil {
		return
	}
	if p.mappingStarting.Load() {
		app.postStatus(fmt.Sprintf("Controller %d is still initiating.", i+1))
		return
	}
	if p.xboxReady.Load() || p.mappingActive.Load() {
		p.stopMapping()
		app.refreshXboxUI()
		return
	}
	if p == app {
		p.syncConfigFromUI()
		p.savePlayerConfig()
	}
	p.mappingStarting.Store(true)
	app.refreshXboxUI()
	p.postStatus(fmt.Sprintf("Initiating virtual Xbox Controller %d...", i+1))
	p.startWG.Add(1)
	go func() { defer p.startWG.Done(); p.startMappingAsync() }()
}

// TCM_HITTEST rejects the tab's empty content surface. WindowFromPoint also
// excludes invisible and covered controls, including scrolled-off rows.
func isTabHeader(h uintptr, screen point) bool {
	type tabHit struct {
		Pt    point
		Flags uint32
	}
	q := tabHit{Pt: screen}
	procScreenToClient.Call(h, uintptr(unsafe.Pointer(&q.Pt)))
	r, _, _ := procSendMessageW.Call(h, TCM_FIRST+13, 0, uintptr(unsafe.Pointer(&q)))
	return int32(r) >= 0 && q.Flags&6 != 0
}
func normalizeCentering(c *config) {
	c.WheelCenteringSource = normalizeCenteringMode(c.WheelCenteringSource)
}
func (a *appState) updateCenteringUI() {
	useApp := comboIndex(idCenteringSource) == 1
	procEnableWindow227.Call(a.controls[idWheelCenteringStrength], boolParam(useApp))
	procEnableWindow227.Call(a.controls[idWheelTrueforce], boolParam(useApp))
}
func broadcastTrackerError(s string) {
	for _, p := range players {
		if p != nil {
			p.tracker.mu.Lock()
			p.tracker.err = s
			p.tracker.mu.Unlock()
		}
	}
}

// A single wheel haptics owner prevents shared audio/Trueforce state or an
// exclusive DirectInput device from being driven by multiple controller loops.
var hapticMu sync.Mutex
var hapticOwner = -1
var hapticDenied [4]bool

func releaseHapticsLocked(di *directInputManager) {
	tfStream.Set(false)
	audioRumbleWanted.Store(false)
	rumbleLarge.Store(0)
	rumbleSmall.Store(0)
	lastThrottleAt.Store(0)
	tfCenterPct.Store(0)
	tfRumblePct.Store(0)
	tfAudioPct.Store(0)
	_ = di.UpdateWheelFFB("", 0, false, false, 0, 0, 0, false)
	hapticOwner = -1
}
func (a *appState) releasePlayerHaptics() {
	hapticMu.Lock()
	defer hapticMu.Unlock()
	if hapticOwner == a.player {
		releaseHapticsLocked(a.di)
	}
	hapticDenied[a.player] = false
}
func releaseAllHaptics() {
	hapticMu.Lock()
	defer hapticMu.Unlock()
	if players[0] != nil {
		releaseHapticsLocked(players[0].di)
	}
}
func (a *appState) updatePlayerHaptics(c config) {
	active := normalizeControlMode(c.ControlMode) == "WHEEL" && a.mappingActive.Load() && a.xboxReady.Load() && c.WheelHapticsEnabled && c.DrivingWheel.Wheel.DIGUID != ""
	hapticMu.Lock()
	defer hapticMu.Unlock()
	if !active {
		hapticDenied[a.player] = false
		if hapticOwner == a.player {
			releaseHapticsLocked(a.di)
		}
		return
	}
	if hapticDenied[a.player] {
		return
	}
	if hapticOwner != -1 && hapticOwner != a.player {
		hapticDenied[a.player] = true
		a.postStatus(fmt.Sprintf("Wheel haptics already in use by Player %d. Toggle haptics off/on after that player stops.", hapticOwner+1))
		return
	}
	native := c.WheelCenteringSource == "Native"
	trueforce := trueforceAllowed(c.WheelCenteringSource, c.WheelTrueforce)
	if native && ffbPercent(c.WheelAudioStrength, defaultWheelAudioStrength) == 0 && ffbPercent(c.WheelRumbleStrength, defaultWheelRumbleStrength) == 0 {
		if hapticOwner == a.player {
			releaseHapticsLocked(a.di)
		}
		return
	}
	// Wait non-blockingly for a previous HID session to finish before transferring ownership.
	if hapticOwner == -1 {
		tfStream.Set(false)
		if !tfStream.waitStopped(0) {
			return
		}
	}
	// Wait non-blockingly for the old HID stream to close before recreating DI effects.
	if !trueforce {
		tfStream.Set(false)
		if !tfStream.waitStopped(0 * time.Millisecond) {
			return
		}
	}
	hapticOwner = a.player
	rumbleLarge.Store(a.xbox.rumbleLarge.Load())
	rumbleSmall.Store(a.xbox.rumbleSmall.Load())
	lastThrottleAt.Store(a.xbox.throttleAt.Load())
	rp := ffbPercent(c.WheelRumbleStrength, defaultWheelRumbleStrength)
	ap := ffbPercent(c.WheelAudioStrength, defaultWheelAudioStrength)
	cp := ffbPercent(c.WheelCenteringStrength, defaultWheelCenteringStrength)
	if native {
		cp = 0
	}
	audioRumbleWanted.Store(ap > 0 || trueforce)
	tfCenterPct.Store(int32(cp))
	tfRumblePct.Store(int32(rp))
	tfAudioPct.Store(int32(ap))
	if err := a.di.UpdateWheelFFB(c.DrivingWheel.Wheel.DIGUID, c.DrivingWheel.Wheel.Axis, true, trueforce, rp, ap, cp, native); err != nil {
		a.postStatus("Wheel force feedback unavailable: " + err.Error() + ". Toggle haptics off/on to retry.")
		releaseHapticsLocked(a.di)
		hapticDenied[a.player] = true
		return
	}
	tfStream.Set(trueforce)
}

func anyControllerActive() bool {
	for _, p := range players {
		if p != nil && (p.mappingStarting.Load() || p.xboxReady.Load()) {
			return true
		}
	}
	return false
}
func copyBindings(in map[string]binding) map[string]binding {
	out := make(map[string]binding, len(in))
	for k, v := range in {
		out[k] = v
	}
	return out
}
func (x *xboxBridge) userIndex() (int, bool) {
	x.mu.Lock()
	defer x.mu.Unlock()
	if x.getUserIndex == nil {
		return -1, false
	}
	if !x.ready {
		return -1, true
	}
	var i uint32
	r, _, _ := x.getUserIndex.Call(x.client, x.target, uintptr(unsafe.Pointer(&i)))
	if uint32(r) == 0x20000000 && i < 4 {
		return int(i), true
	}
	return -1, true
}
