//go:build windows

package main

import (
	"fmt"
	"net"
	"sync"
	"time"
)

const openTrackPort = 4243
const trackerStaleAfter = 400 * time.Millisecond

type headTracker struct {
	mu      sync.RWMutex
	current headPose
	center  headPose
	last    time.Time
	err     string
}

func (t *headTracker) receive(stop <-chan struct{}) {
	addr := &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1), Port: openTrackPort}
	conn, err := net.ListenUDP("udp4", addr)
	if err != nil {
		broadcastTrackerError(err.Error())
		return
	}
	defer conn.Close()
	var buf [256]byte
	for {
		select {
		case <-stop:
			return
		default:
		}
		_ = conn.SetReadDeadline(time.Now().Add(200 * time.Millisecond))
		n, _, e := conn.ReadFromUDP(buf[:])
		if e != nil {
			if ne, ok := e.(net.Error); ok && ne.Timeout() {
				continue
			}
			broadcastTrackerError(e.Error())
			continue
		}
		pose, e := decodeHeadPose(buf[:n])
		if e != nil {
			continue
		}
		for _, a := range players {
			if a != nil {
				a.tracker.mu.Lock()
				a.tracker.current = pose
				a.tracker.last = time.Now()
				a.tracker.err = ""
				a.tracker.mu.Unlock()
			}
		}
	}
}
func (t *headTracker) recenter() bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	if time.Since(t.last) > trackerStaleAfter {
		return false
	}
	t.center = t.current
	return true
}
func (t *headTracker) sample() (yaw, pitch float64, connected bool, status string) {
	t.mu.RLock()
	defer t.mu.RUnlock()
	if t.err != "" {
		return 0, 0, false, "Port unavailable: " + t.err
	}
	if t.last.IsZero() {
		return 0, 0, false, fmt.Sprintf("Listening on 127.0.0.1:%d", openTrackPort)
	}
	if time.Since(t.last) > trackerStaleAfter {
		return 0, 0, false, "Tracking lost - outputs neutral"
	}
	return t.current.Yaw - t.center.Yaw, t.current.Pitch - t.center.Pitch, true, "Receiving UDP head pose"
}
func applyHeadTracking(rep *xusbReport, c config, yaw, pitch float64, connected, walking bool) {
	if !c.OpenTrackEnabled || !connected {
		return
	}
	yv := headCameraAxis(yaw, c.OpenTrackYawThreshold, c.OpenTrackSensitivity, c.OpenTrackYawInvert)
	pv := headCameraAxis(pitch, c.OpenTrackPitchThreshold, c.OpenTrackSensitivity, c.OpenTrackPitchInvert)
	for _, m := range []struct {
		dest string
		v    float64
	}{{c.OpenTrackYawMap, yv}, {c.OpenTrackPitchMap, pv}} {
		switch m.dest {
		case "Camera X":
			rep.ThumbRX = floatToStick(clamp(float64(rep.ThumbRX)/32767+m.v, -1, 1))
		case "Camera Y":
			rep.ThumbRY = floatToStick(clamp(float64(rep.ThumbRY)/32767+m.v, -1, 1))
		case "Vehicle Pitch":
			if !walking {
				rep.ThumbLY = floatToStick(clamp(float64(rep.ThumbLY)/32767+m.v, -1, 1))
			}
		}
	}
}
