package main

import (
	"encoding/binary"
	"errors"
	"math"
)

type seen struct {
	pid uint32
	p   packet
}

func eligible(p packet, focused bool) bool { return !focused || p.Flags&4 != 0 }

// PCM16 WAV only. Scale a copy by a linear gain from 0 to 1; never change the game volume.
func scaleWAV(src []byte, volume int) ([]byte, error) {
	if volume < 0 || volume > 100 || len(src) < 12 || len(src) > 32*1024*1024 || string(src[:4]) != "RIFF" || string(src[8:12]) != "WAVE" {
		return nil, errors.New("invalid WAV or volume")
	}
	end := uint64(binary.LittleEndian.Uint32(src[4:8])) + 8
	if end != uint64(len(src)) {
		return nil, errors.New("invalid RIFF size")
	}
	fmtOK := false
	dataStart, dataLen := 0, 0
	block := 0
	for i := 12; i+8 <= len(src); {
		n := uint64(binary.LittleEndian.Uint32(src[i+4 : i+8]))
		start := i + 8
		finish := uint64(start) + n
		if finish > uint64(len(src)) {
			return nil, errors.New("invalid chunk")
		}
		switch string(src[i : i+4]) {
		case "fmt ":
			if fmtOK || n < 16 {
				return nil, errors.New("invalid fmt")
			}
			f := src[start:int(finish)]
			channels := int(binary.LittleEndian.Uint16(f[2:4]))
			rate := binary.LittleEndian.Uint32(f[4:8])
			block = int(binary.LittleEndian.Uint16(f[12:14]))
			if binary.LittleEndian.Uint16(f[:2]) != 1 || channels < 1 || channels > 2 || binary.LittleEndian.Uint16(f[14:16]) != 16 || block != channels*2 || rate < 8000 || rate > 192000 {
				return nil, errors.New("requires PCM 16-bit mono/stereo WAV")
			}
			fmtOK = true
		case "data":
			if dataStart != 0 {
				return nil, errors.New("multiple data chunks")
			}
			dataStart = start
			dataLen = int(n)
		}
		next := finish + n%2
		if next > uint64(len(src)) {
			return nil, errors.New("invalid padding")
		}
		i = int(next)
	}
	if !fmtOK || dataStart == 0 || dataLen == 0 || dataLen%block != 0 {
		return nil, errors.New("missing or malformed audio data")
	}
	b := append([]byte(nil), src...)
	for i := dataStart; i < dataStart+dataLen; i += 2 {
		v := int16(binary.LittleEndian.Uint16(b[i : i+2]))
		s := int16(math.Round(float64(v) * float64(volume) / 100))
		binary.LittleEndian.PutUint16(b[i:i+2], uint16(s))
	}
	return b, nil
}
