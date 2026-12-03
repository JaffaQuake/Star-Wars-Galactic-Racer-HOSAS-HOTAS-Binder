package main

// Choose the actual specific window first, then the most specific visible rectangle,
// then generic tab headers. Stable HWND tie-break is independent of map iteration.
type hoverChoice struct {
	handle         uintptr
	area           int64
	generic, exact bool
}

func betterHover(c, b hoverChoice) bool {
	if c.handle == 0 {
		return false
	}
	if b.handle == 0 {
		return true
	}
	if c.generic != b.generic {
		return !c.generic
	}
	if c.exact != b.exact {
		return c.exact
	}
	if c.area != b.area {
		return c.area < b.area
	}
	return c.handle < b.handle
}

// Only identify a newly attached XInput slot when exactly one appeared.
func uniqueNewSlot(before, after []int) int {
	found := -1
	for _, i := range after {
		old := false
		for _, j := range before {
			if j == i {
				old = true
				break
			}
		}
		if !old {
			if found != -1 {
				return -1
			}
			found = i
		}
	}
	return found
}

// Omitted mode in old JSON retains the original application centering. New
// installations explicitly initialize Native in defaultConfig.
func normalizeCenteringMode(mode string) string {
	if mode == "Native" {
		return "Native"
	}
	return "Application"
}
func trueforceAllowed(mode string, enabled bool) bool {
	return enabled && normalizeCenteringMode(mode) == "Application"
}
func createCenteringEffect(native bool, i int) bool { return !native || i != 0 }
