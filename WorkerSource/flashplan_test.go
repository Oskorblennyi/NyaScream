package main

import "testing"

func TestFlashClientPlan(t *testing.T) {
	for _, image := range []string{"WowFlashWindow.exe", "WOWFLASHWINDOW.EXE"} {
		p := flashPlanFor(image)
		if p != (flashPlan{2, 3, 400, false}) || flashTarget(p, 12, 34, true) != 12 {
			t.Fatalf("%s: %+v", image, p)
		}
	}
}
func TestNormalClientPlanUnchanged(t *testing.T) {
	for _, image := range []string{"Wow.exe", "wow-64.exe"} {
		p := flashPlanFor(image)
		if p != (flashPlan{0x0f, 0, 0, true}) || flashTarget(p, 12, 34, true) != 34 || flashTarget(p, 12, 34, false) != 12 || flashTarget(p, 12, 0, true) != 12 {
			t.Fatalf("%s: %+v", image, p)
		}
	}
}
