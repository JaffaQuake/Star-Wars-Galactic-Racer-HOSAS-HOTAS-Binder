package main

import (
	"encoding/binary"
	"errors"
	"math"
)

// OpenTrack 'UDP over network' is six little-endian float64 values:
// translation X/Y/Z in centimeters then yaw/pitch/roll in degrees.
type headPose struct{ X, Y, Z, Yaw, Pitch, Roll float64 }

func decodeHeadPose(packet []byte) (headPose, error) {
	if len(packet) != 48 {
		return headPose{}, errors.New("expected 48-byte OpenTrack UDP pose")
	}
	v := [6]float64{}
	for i := 0; i < 6; i++ {
		v[i] = math.Float64frombits(binary.LittleEndian.Uint64(packet[i*8:]))
		if math.IsNaN(v[i]) || math.IsInf(v[i], 0) {
			return headPose{}, errors.New("invalid OpenTrack pose")
		}
	}
	return headPose{v[0], v[1], v[2], v[3], v[4], v[5]}, nil
}

// The OpenTrack UI receives processed yaw/pitch angles, which can exceed
// physical head rotation when OpenTrack mapping curves amplify movement.
// Keep the adjustable deadzone large enough for those values.
const maxHeadThreshold = 360

// Rate-like Xbox right-stick output: head deviation outside a neutral angle
// commands movement, rather than trying to map to an absolute game camera pose.
func headCameraAxis(angle float64, threshold int, sensitivity int, invert bool) float64 {
	if threshold < 0 {
		threshold = 0
	}
	if threshold > maxHeadThreshold {
		threshold = maxHeadThreshold
	}
	if sensitivity < 0 {
		sensitivity = 0
	}
	if sensitivity > 200 {
		sensitivity = 200
	}
	a := math.Abs(angle)
	if a <= float64(threshold) {
		return 0
	}
	// Preserve the original 45-unit full-travel endpoint for old 0..30
	// configurations. For thresholds >=30, use a 15-unit ramp so entering
	// 100 does not invert or divide by zero at 45.
	fullAt := math.Max(45, float64(threshold)+15)
	out := math.Min(1, (a-float64(threshold))/(fullAt-float64(threshold))) * float64(sensitivity) / 100
	if out > 1 {
		out = 1
	}
	if angle < 0 {
		out = -out
	}
	if invert {
		out = -out
	}
	return out
}
