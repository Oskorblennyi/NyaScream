package main

import (
	"bytes"
	"encoding/binary"
	"os"
	"testing"
)

func TestAudio(t *testing.T) {
	for _, name := range []string{"Nya_100.wav", "Classic.wav"} {
		b, e := os.ReadFile("../Windows/Sounds/" + name)
		if e != nil {
			t.Fatal(e)
		}
		for _, v := range []int{0, 30, 70, 100} {
			out, e := scaleWAV(b, v)
			if e != nil {
				t.Fatal(name, v, e)
			}
			if len(out) != len(b) {
				t.Fatal("length")
			}
			if v == 100 && !bytes.Equal(out, b) {
				t.Fatal("unity")
			}
			for i := 12; i+8 <= len(b); {
				n := int(binary.LittleEndian.Uint32(b[i+4 : i+8]))
				if string(b[i:i+4]) == "data" {
					for j := i + 8; j < i+8+n; j += 2 {
						a := int(int16(binary.LittleEndian.Uint16(b[j : j+2])))
						c := int(int16(binary.LittleEndian.Uint16(out[j : j+2])))
						if a < 0 {
							a = -a
						}
						if c < 0 {
							c = -c
						}
						if v == 0 && c != 0 || c > a {
							t.Fatal("gain")
						}
					}
				}
				i += 8 + n + n%2
			}
		}
	}
	for _, v := range []int{-1, 101} {
		if _, e := scaleWAV(make([]byte, 44), v); e == nil {
			t.Fatal("invalid volume")
		}
	}
	if _, e := scaleWAV([]byte("invalid"), 70); e == nil {
		t.Fatal("invalid wave")
	}
}
func TestFocusAndPreview(t *testing.T) {
	for f := 0; f < 8; f++ {
		p := packet{42, 2, 70, 0, f}
		if !eligible(p, false) || eligible(p, true) != (f&4 != 0) {
			t.Fatal(f)
		}
	}
	p := packet{42, 14, 30, 1, 5}
	if q, ok := parse(encode(p)); !ok || q != p {
		t.Fatal("preview")
	}
	if _, ok := parse(encode(packet{42, 14, 30, 1, 7})); ok {
		t.Fatal("preview flash")
	}
}
