package main

import "strings"

type flashPlan struct {
	flags, count, timeout uint32
	useOwner              bool
}

func flashPlanFor(image string) flashPlan {
	if strings.EqualFold(image, "WowFlashWindow.exe") {
		// Match the finite taskbar request used by the earlier shell bridge.
		return flashPlan{2, 3, 400, false}
	}
	return flashPlan{0x0f, 0, 0, true}
}

func flashTarget(p flashPlan, hwnd, owner uintptr, ownerOK bool) uintptr {
	if p.useOwner && ownerOK && owner != 0 {
		return owner
	}
	return hwnd
}
