package main

import (
	"math"
	"os"
	"path/filepath"
	"testing"
)

func portTempWAV(t *testing.T, name string, channels [][]float32, rate int, int16PCM bool) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := writeWAV(path, channels, rate, int16PCM); err != nil {
		t.Fatalf("writing %s: %v", name, err)
	}
	return path
}

func portTone(channels, length int) [][]float32 {
	out := make([][]float32, channels)
	for c := range out {
		out[c] = make([]float32, length)
		for i := range out[c] {
			out[c][i] = float32(0.5 * math.Sin(float64(i)*0.05+float64(c)))
		}
	}
	return out
}

func TestPortCLIUsageAndErrors(t *testing.T) {
	devNull, err := os.OpenFile(os.DevNull, os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer devNull.Close()

	if code := run(nil, devNull); code != 2 {
		t.Fatalf("without any input the command exited with %d, want 2", code)
	}
	track := portTempWAV(t, "song.wav", portTone(2, 100), 8000, true)
	missing := filepath.Join(t.TempDir(), "missing.safetensors")
	if code := run([]string{"-m", missing, track}, devNull); code != 1 {
		t.Fatalf("with an unreadable model the command exited with %d, want 1", code)
	}
	model := filepath.Join(t.TempDir(), "model.safetensors")
	if err := os.WriteFile(model, []byte("not a model"), 0o644); err != nil {
		t.Fatal(err)
	}
	if code := run([]string{"-m", model, filepath.Join(t.TempDir(), "missing.wav")}, devNull); code != 1 {
		t.Fatalf("with an unreadable input the command exited with %d, want 1", code)
	}
}

func TestPortCLIWavRoundTrip(t *testing.T) {
	signal := portTone(2, 500)
	for _, int16PCM := range []bool{false, true} {
		path := portTempWAV(t, "signal.wav", signal, 44100, int16PCM)
		decoded, err := readWAV(path)
		if err != nil {
			t.Fatalf("reading back: %v", err)
		}
		if decoded.rate != 44100 || len(decoded.channels) != 2 || len(decoded.channels[0]) != 500 {
			t.Fatalf("got %d channels of %d samples at %d Hz",
				len(decoded.channels), len(decoded.channels[0]), decoded.rate)
		}
		tolerance := 1e-6
		if int16PCM {
			tolerance = 1e-4
		}
		for c := range signal {
			for i := range signal[c] {
				if math.Abs(float64(signal[c][i]-decoded.channels[c][i])) > tolerance {
					t.Fatalf("sample %d of channel %d is %v, want %v",
						i, c, decoded.channels[c][i], signal[c][i])
				}
			}
		}
	}
}

func TestPortCLIStemSelection(t *testing.T) {
	sources := []string{"drums", "bass", "other", "vocals"}
	all, err := selectedStems(sources, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(all) != len(sources) {
		t.Fatalf("got %d stems by default", len(all))
	}
	subset, err := selectedStems(sources, "vocals, drums")
	if err != nil {
		t.Fatal(err)
	}
	if len(subset) != 2 || !subset["vocals"] || !subset["drums"] {
		t.Fatalf("got %v", subset)
	}
	if _, err := selectedStems(sources, "piano"); err == nil {
		t.Fatal("expected an unknown stem to be rejected")
	}
}
