package main

import "fmt"

type packet struct{ Seq, Event, Volume, Sound, Flags int }

func color(r, g, b byte) int {
	hi := func(v byte) bool { return v >= 220 }
	lo := func(v byte) bool { return v <= 35 }
	switch {
	case hi(r) && lo(g) && lo(b):
		return 0
	case lo(r) && hi(g) && lo(b):
		return 1
	case lo(r) && lo(g) && hi(b):
		return 2
	case hi(r) && hi(g) && lo(b):
		return 3
	case hi(r) && lo(g) && hi(b):
		return 4
	case lo(r) && hi(g) && hi(b):
		return 5
	}
	return -1
}
func parse(d []int) (packet, bool) {
	if len(d) != 16 {
		return packet{}, false
	}
	sum := 0
	for i, v := range d {
		if v < 0 || v > 3 {
			return packet{}, false
		}
		if i < 13 {
			sum += (i + 1) * v
		}
	}
	if sum%64 != d[13]*16+d[14]*4+d[15] {
		return packet{}, false
	}
	p := packet{d[0]*64 + d[1]*16 + d[2]*4 + d[3], d[4]*4 + d[5], d[6]*64 + d[7]*16 + d[8]*4 + d[9], d[10], d[11]*4 + d[12]}
	return p, p.Event >= 1 && p.Event <= 14 && p.Volume <= 100 && p.Flags <= 7 && (p.Event != 14 || p.Flags == 5)
}
func (p packet) String() string {
	return fmt.Sprintf("seq=%d event=%d volume=%d sound=%d flags=%d", p.Seq, p.Event, p.Volume, p.Sound, p.Flags)
}

// BGRA top-down client image. Only the top-left rectangle is inspected.
func decode(b []byte, w, h int) (packet, bool) {
	if w <= 0 || h <= 0 || len(b)/4/w < h {
		return packet{}, false
	}
	maxX, maxY := w, h
	if maxX > 850 {
		maxX = 850
	}
	if maxY > 160 {
		maxY = 160
	}
	at := func(x, y int) int {
		if x < 0 || x >= w || y < 0 || y >= h {
			return -1
		}
		i := (y*w + x) * 4
		return color(b[i+2], b[i+1], b[i])
	}
	for y := 0; y < maxY; y += 2 {
		for x := 0; x < maxX; x++ {
			if at(x, y) != 4 || (x > 0 && at(x-1, y) == 4) {
				continue
			}
			end := x
			valid := true
			for j := 0; j < 4; j++ {
				want := 4 + j%2
				begin := end
				for end < maxX && at(end, y) == want && end-begin <= 64 {
					end++
				}
				if end-begin < 4 || end-begin > 64 {
					valid = false
					break
				}
			}
			if !valid {
				continue
			}
			step := float64(end-x) / 4
			if step < 4 || step > 64 {
				continue
			}
			var d [16]int
			for j := 0; j < 16; j++ {
				d[j] = at(int(float64(x)+(float64(j)+4.5)*step), y)
			}
			if p, ok := parse(d[:]); ok {
				return p, true
			}
		}
	}
	return packet{}, false
}
