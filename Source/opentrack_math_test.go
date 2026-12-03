package main

import (
	"encoding/binary"
	"math"
	"testing"
)

func TestOpenTrackUDPFrame(t *testing.T) {
	p := make([]byte, 48)
	in := []float64{1, 2, 3, -14, 21, 5}
	for i, v := range in {
		binary.LittleEndian.PutUint64(p[i*8:], math.Float64bits(v))
	}
	x, err := decodeHeadPose(p)
	if err != nil || x.Yaw != -14 || x.Pitch != 21 {
		t.Fatalf("pose %v %v", x, err)
	}
	if _, e := decodeHeadPose(p[:47]); e == nil {
		t.Fatal("accepted short packet")
	}
	binary.LittleEndian.PutUint64(p[24:], math.Float64bits(math.NaN()))
	if _, e := decodeHeadPose(p); e == nil {
		t.Fatal("accepted NaN")
	}
}
func TestHeadThreshold(t *testing.T) {
	for _, c := range []struct {
		a    float64
		want float64
	}{{0, 0}, {9, 0}, {10, 0}, {20, 10.0 / 35}, {-20, -10.0 / 35}, {45, 1}} {
		if v := headCameraAxis(c.a, 10, 100, false); math.Abs(v-c.want) > 1e-5 {
			t.Fatalf("%v => %v want %v", c.a, v, c.want)
		}
	}
	if headCameraAxis(20, 10, 100, true) >= 0 {
		t.Fatal("invert")
	}
}

// Large thresholds must use the actual incoming OpenTrack processed angle,
// rather than silently clamping back to 30 or dividing by a negative ramp.
func TestHeadThresholdAboveLegacyRange(t *testing.T) {
	cases := []struct {
		angle     float64
		threshold int
		want      float64
	}{
		{-100, 100, 0}, {100, 100, 0}, {99.9, 100, 0},
		{107.5, 100, .5}, {-107.5, 100, -.5}, {115, 100, 1},
		{360, 360, 0}, {367.5, 360, .5}, {375, 360, 1},
		{60, 45, 1}, {30, 30, 0}, {45, 30, 1},
	}
	for _, tc := range cases {
		got := headCameraAxis(tc.angle, tc.threshold, 100, false)
		if math.Abs(got-tc.want) > 1e-6 {
			t.Errorf("angle %v threshold %d: got %.6f want %.6f", tc.angle, tc.threshold, got, tc.want)
		}
	}
	if got := headCameraAxis(107.5, 100, 50, true); math.Abs(got+0.25) > 1e-6 {
		t.Fatalf("invert/sensitivity with threshold 100: %v", got)
	}
	if got := headCameraAxis(300, 999, 100, false); got != 0 {
		t.Fatalf("threshold should clamp to 360, got %v", got)
	}
}
