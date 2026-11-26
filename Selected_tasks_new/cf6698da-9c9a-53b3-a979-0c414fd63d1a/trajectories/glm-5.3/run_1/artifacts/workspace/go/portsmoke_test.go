package demucs

import (
	"math"
	"testing"
)

// TestPortSyntheticModelSmoke checks that the synthetic model files the tests
// generate load and separate, with no external fixture.
func TestPortSyntheticModelSmoke(t *testing.T) {
	path := portWriteModel(t, portTestConfig(), 1234)
	model, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(model.Sources) != 4 || model.SampleRate != 11025 || model.AudioChannels != 2 {
		t.Fatalf("model basics: %+v", model)
	}
	if model.Segment() != 2*11025 {
		t.Fatalf("Segment() = %d, want %d", model.Segment(), 2*11025)
	}
	mix := portTestMix(2, 11025)
	opts := DefaultOptions()
	opts.Shifts = 0
	res, err := model.Separate(mix, opts)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Stems) != 4 {
		t.Fatalf("stems = %d", len(res.Stems))
	}
	for s, stem := range res.Stems {
		if len(stem) != 2 || len(stem[0]) != 11025 {
			t.Fatalf("stem %d shape %d x %d", s, len(stem), len(stem[0]))
		}
		mono := res.Mono(res.Sources[s])
		if mono == nil || len(mono) != 11025 {
			t.Fatalf("mono stem %d nil or wrong length", s)
		}
	}
	if res.Stem("nope") != nil {
		t.Fatal("Stem of unknown source should be nil")
	}
	if res.Mono("nope") != nil {
		t.Fatal("Mono of unknown source should be nil")
	}
}

// portTestMix builds a deterministic mix of n samples, a few sine waves.
func portTestMix(channels, n int) [][]float32 {
	mix := make([][]float32, channels)
	for c := range mix {
		mix[c] = make([]float32, n)
		for i := range mix[c] {
			ph := float64(i) * 2 * 3.14159265358979 * 440.0 / 11025.0
			v := 0.5*math.Sin(ph+float64(c)) + 0.25*math.Sin(2.7*ph) + 0.1*math.Sin(5.3*ph+0.3)
			mix[c][i] = float32(v)
		}
	}
	return mix
}
