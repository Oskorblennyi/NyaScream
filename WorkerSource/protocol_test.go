package main

import "testing"

func encode(p packet) []int {
	d := []int{p.Seq / 64, p.Seq / 16 % 4, p.Seq / 4 % 4, p.Seq % 4, p.Event / 4, p.Event % 4, p.Volume / 64, p.Volume / 16 % 4, p.Volume / 4 % 4, p.Volume % 4, p.Sound, p.Flags / 4, p.Flags % 4}
	s := 0
	for i, v := range d {
		s += (i + 1) * v
	}
	return append(d, s%64/16, s%16/4, s%4)
}
func TestPackets(t *testing.T) {
	for e := 1; e <= 13; e++ {
		for v := 0; v <= 100; v++ {
			for s := 0; s < 4; s++ {
				for f := 0; f < 8; f++ {
					p := packet{(v + e) % 256, e, v, s, f}
					q, ok := parse(encode(p))
					if !ok || q != p {
						t.Fatal(p, q)
					}
				}
			}
		}
	}
}
func TestCapture(t *testing.T) {
	pal := [][3]byte{{0, 0, 255}, {0, 255, 0}, {255, 0, 0}, {0, 255, 255}, {255, 0, 255}, {255, 255, 0}}
	for _, scale := range []float64{5, 7.3, 9.5, 14, 21.7, 25, 31, 39} {
		for _, p := range []packet{{0, 1, 30, 0, 3}, {15, 13, 100, 3, 0}, {3, 8, 70, 1, 1}} {
			w, h := 900, 150
			b := make([]byte, w*h*4)
			d := append([]int{4, 5, 4, 5}, encode(p)...)
			for i, c := range d {
				for y := 13; y < 35; y++ {
					for x := 17 + int(float64(i)*scale); x < 17+int(float64(i+1)*scale); x++ {
						j := (y*w + x) * 4
						copy(b[j:j+3], pal[c][:])
					}
				}
			}
			q, ok := decode(b, w, h)
			if !ok || q != p {
				t.Fatalf("scale %v: %v %v %v", scale, p, q, ok)
			}
		}
	}
}
func TestBad(t *testing.T) {
	p := packet{0, 2, 70, 0, 3}
	d := encode(p)
	d[15] = (d[15] + 1) % 4
	if _, ok := parse(d); ok {
		t.Fatal("checksum")
	}
	if _, ok := decode(make([]byte, 800*100*4), 800, 100); ok {
		t.Fatal("black")
	}
	if _, ok := parse(encode(packet{0, 0, 70, 0, 3})); ok {
		t.Fatal("event")
	}
	if _, ok := parse(encode(packet{0, 2, 101, 0, 3})); ok {
		t.Fatal("volume")
	}
}
