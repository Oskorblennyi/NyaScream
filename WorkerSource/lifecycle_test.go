package main

import (
	"testing"
	"time"
)

func TestWoWImages(t *testing.T) {
	for _, s := range []string{"Wow.exe", "WOWFLASHWINDOW.EXE", "wow-64.exe"} {
		if !isWoWImage(s) {
			t.Fatal(s)
		}
	}
	for _, s := range []string{"launcher.exe", "wowflashwindow.exe.bak", "notwow.exe", ""} {
		if isWoWImage(s) {
			t.Fatal(s)
		}
	}
}
func TestGameSession(t *testing.T) {
	var s sessionState
	n := time.Unix(100, 0)
	check := func(sec int, present, wantStart, wantEnd bool) {
		t.Helper()
		a, b := s.update(n.Add(time.Duration(sec)*time.Second), present)
		if a != wantStart || b != wantEnd {
			t.Fatalf("%d %v got %v %v", sec, present, a, b)
		}
	}
	check(0, false, false, false)
	check(1, true, true, false)
	check(2, true, false, false)
	check(3, false, false, false)
	check(10, true, false, false)
	check(11, false, false, false)
	check(22, false, false, false)
	check(23, false, false, true)
	check(24, true, true, false)
	check(25, true, false, false)
}
