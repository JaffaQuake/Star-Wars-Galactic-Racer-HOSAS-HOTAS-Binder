package main

import "testing"

func TestHoverPriorityStable(t *testing.T) {
	tab := hoverChoice{10, 10000, true, false}
	label := hoverChoice{20, 300, false, false}
	button := hoverChoice{30, 500, false, true}
	for _, order := range [][]hoverChoice{{tab, label, button}, {button, tab, label}, {label, button, tab}} {
		best := hoverChoice{}
		for _, c := range order {
			if betterHover(c, best) {
				best = c
			}
		}
		if best != button {
			t.Fatal(best)
		}
	}
	if !betterHover(label, tab) || betterHover(tab, label) {
		t.Fatal("generic tab beat specific")
	}
	if !betterHover(hoverChoice{1, 300, false, false}, label) {
		t.Fatal("tie-break")
	}
}
func TestUniqueNewSlot(t *testing.T) {
	for _, c := range []struct {
		b, a []int
		want int
	}{{nil, []int{0}, 0}, {[]int{0, 2}, []int{0, 1, 2}, 1}, {[]int{0}, []int{0, 1, 2}, -1}, {[]int{1}, []int{1}, -1}, {[]int{0, 1, 2}, []int{0, 1, 2, 3}, 3}} {
		if got := uniqueNewSlot(c.b, c.a); got != c.want {
			t.Fatalf("got %d want %d", got, c.want)
		}
	}
}

func TestCenteringModePolicy(t *testing.T) {
	if normalizeCenteringMode("") != "Application" || normalizeCenteringMode("Native") != "Native" {
		t.Fatal("migration changed spring preference")
	}
	if trueforceAllowed("Native", true) || !trueforceAllowed("Application", true) || trueforceAllowed("Application", false) {
		t.Fatal("wrong Trueforce mode gate")
	}
	for i := 0; i < 4; i++ {
		if createCenteringEffect(true, i) != (i != 0) || !createCenteringEffect(false, i) {
			t.Fatalf("bad effect policy %d", i)
		}
	}
}
