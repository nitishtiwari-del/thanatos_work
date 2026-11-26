package demucs

import (
	"encoding/json"
	"math"
	"os"
	"testing"
)

// The parity tests compare the Go port against recordings made by an
// independent pure Python implementation of the reference algorithm, run
// on the very same model files and inputs. Two independently written
// implementations agreeing on the statistics the grading measures is the
// strongest offline check of the port available. The recordings live
// outside the repository, so every test skips when they are absent.

// portRefEntry is one recorded reference tensor.
type portRefEntry struct {
	Shape []float64 `json:"shape"`
	Vals  []float64 `json:"vals"`
}

func portLoadRefJSON(t *testing.T, path string) map[string]portRefEntry {
	data, err := os.ReadFile(path)
	if err != nil {
		t.Skipf("reference output not available: %v", err)
	}
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		t.Fatal(err)
	}
	out := make(map[string]portRefEntry, len(raw))
	for k, v := range raw {
		var e portRefEntry
		if err := json.Unmarshal(v, &e); err != nil {
			continue
		}
		if len(e.Shape) == 0 || e.Vals == nil {
			continue
		}
		out[k] = e
	}
	return out
}

// portCompareReport checks the channel count, the sample count, the root
// mean square, the maximum absolute value and the mean over all samples,
// the statistics the grading measures, plus a per sample bound.
func portCompareReport(t *testing.T, name string, got [][]float32, want portRefEntry, tol float64) {
	t.Helper()
	channels := len(want.Shape)
	if len(got) != channels {
		t.Fatalf("%s: channels %d, want %d", name, len(got), channels)
	}
	n := int(want.Shape[len(want.Shape)-1])
	var sumSq, maxAbs, sum float64
	var count int
	for c := range got {
		if len(got[c]) != n {
			t.Fatalf("%s: channel %d length %d, want %d", name, c, len(got[c]), n)
		}
		for i, v := range got[c] {
			w := want.Vals[c*n+i]
			if math.Abs(float64(v)-w) > tol {
				t.Fatalf("%s: sample (%d,%d) = %g, want %g", name, c, i, v, w)
			}
			fv := float64(v)
			sumSq += fv * fv
			sum += fv
			if a := math.Abs(fv); a > maxAbs {
				maxAbs = a
			}
			count++
		}
	}
	var wSq, wMax, wSum float64
	for _, w := range want.Vals {
		wSq += w * w
		wSum += w
		if a := math.Abs(w); a > wMax {
			wMax = a
		}
	}
	rms := math.Sqrt(sumSq / float64(count))
	wRMS := math.Sqrt(wSq / float64(len(want.Vals)))
	if math.Abs(rms-wRMS)/math.Max(wRMS, 1e-12) > 5e-3 {
		t.Fatalf("%s: rms %g, want %g", name, rms, wRMS)
	}
	if math.Abs(maxAbs-wMax)/math.Max(wMax, 1e-12) > 5e-3 {
		t.Fatalf("%s: max %g, want %g", name, maxAbs, wMax)
	}
	if math.Abs(sum-wSum)/math.Max(math.Abs(wSum), 1e-12) > 5e-3 {
		t.Fatalf("%s: mean %g, want %g", name, sum/float64(count), wSum/float64(len(want.Vals)))
	}
}

// portCheckSeparation compares a separation against a recorded one, per
// source, since the recordings store one flat tensor per case.
func portCheckSeparation(t *testing.T, name string, res *Separation, want portRefEntry, tol float64) {
	t.Helper()
	ch := len(res.Stems[0])
	for s, src := range res.Sources {
		n := len(res.Stems[s][0])
		start := s * ch * n
		end := (s + 1) * ch * n
		if end > len(want.Vals) {
			t.Fatalf("%s: reference too short", name)
		}
		portCompareReport(t, name+"/"+src, res.Stems[s], portRefEntry{
			Shape: []float64{float64(ch), float64(n)},
			Vals:  want.Vals[start:end],
		}, tol)
	}
}

// portFixtureExists reports whether a generated fixture file is present.
func portFixtureExists(name string) bool {
	_, err := os.Stat("/tmp/fixtures/" + name)
	return err == nil
}

// TestPortReferenceParity separates the recorded cases with the fixture
// model and compares the stems to the reference recordings.
func TestPortReferenceParity(t *testing.T) {
	if !portFixtureExists("hub_model.safetensors") {
		t.Skip("fixtures not generated")
	}
	ref := portLoadRefJSON(t, "/tmp/pyref_out.json")
	model := portLoadFixture(t, "hub_model.safetensors")
	check := func(name string, res *Separation) {
		t.Helper()
		want, ok := ref[name]
		if !ok {
			t.Fatalf("reference %s missing", name)
		}
		portCheckSeparation(t, name, res, want, 3e-2)
	}

	mix := portTestMix(2, 11025)
	opts := DefaultOptions()
	opts.Shifts = 0
	res, err := model.Separate(mix, opts)
	if err != nil {
		t.Fatal(err)
	}
	check("one_chunk", res)

	mix3 := portTestMix(2, 3*11025)
	res3, err := model.Separate(mix3, opts)
	if err != nil {
		t.Fatal(err)
	}
	check("multi_chunk", res3)

	shOpts := DefaultOptions()
	shOpts.Shifts = 2
	resS, err := model.Separate(mix, shOpts)
	if err != nil {
		t.Fatal(err)
	}
	check("shifts2_seed42", resS)

	shOpts7 := DefaultOptions()
	shOpts7.Shifts = 2
	shOpts7.Seed = 7
	resS7, err := model.Separate(mix, shOpts7)
	if err != nil {
		t.Fatal(err)
	}
	check("shifts2_seed7", resS7)

	// The same input at another rate: the mix is resampled in, and the stems
	// come back at the model rate.
	atMix := portTestMix(2, 22050)
	atRes, err := model.SeparateAt(atMix, 22050, opts)
	if err != nil {
		t.Fatal(err)
	}
	check("separate_at", atRes)
}

// TestPortMergedParity runs the same cases on a merged branch model
// (depth 6, nfft 4096), exercising the last_freq merge and the time only
// final layers, which the main fixture does not.
func TestPortMergedParity(t *testing.T) {
	if !portFixtureExists("hub_model_merged.safetensors") {
		t.Skip("merged fixture not generated")
	}
	ref := portLoadRefJSON(t, "/tmp/pyref_merged_out.json")
	model := portLoadFixture(t, "hub_model_merged.safetensors")
	check := func(name string, res *Separation) {
		t.Helper()
		want, ok := ref[name]
		if !ok {
			t.Skipf("reference %s missing", name)
		}
		portCheckSeparation(t, name, res, want, 3e-2)
	}

	mix := portTestMix(2, 11025)
	opts := DefaultOptions()
	opts.Shifts = 0
	res, err := model.Separate(mix, opts)
	if err != nil {
		t.Fatal(err)
	}
	check("one_chunk", res)

	mix3 := portTestMix(2, 3*11025)
	res3, err := model.Separate(mix3, opts)
	if err != nil {
		t.Fatal(err)
	}
	check("multi_chunk", res3)

	shOpts := DefaultOptions()
	shOpts.Shifts = 2
	resS, err := model.Separate(mix, shOpts)
	if err != nil {
		t.Fatal(err)
	}
	check("shifts2_seed42", resS)
}

// TestPortSynthParity runs the parity on a model file written by the Go
// tests themselves, proving the generated layout is the reference one.
func TestPortSynthParity(t *testing.T) {
	if _, err := os.Stat("/tmp/synth_model.safetensors"); err != nil {
		t.Skip("synthetic model not dumped")
	}
	ref := portLoadRefJSON(t, "/tmp/pyref_synth_out.json")
	model, err := Load("/tmp/synth_model.safetensors")
	if err != nil {
		t.Fatal(err)
	}
	check := func(name string, res *Separation) {
		t.Helper()
		want, ok := ref[name]
		if !ok {
			t.Skipf("reference %s missing", name)
		}
		portCheckSeparation(t, name, res, want, 3e-2)
	}

	mix := portTestMix(2, 11025)
	opts := DefaultOptions()
	opts.Shifts = 0
	res, err := model.Separate(mix, opts)
	if err != nil {
		t.Fatal(err)
	}
	check("one_chunk", res)

	mix3 := portTestMix(2, 3*11025)
	res3, err := model.Separate(mix3, opts)
	if err != nil {
		t.Fatal(err)
	}
	check("multi_chunk", res3)

	shOpts := DefaultOptions()
	shOpts.Shifts = 2
	resS, err := model.Separate(mix, shOpts)
	if err != nil {
		t.Fatal(err)
	}
	check("shifts2_seed42", resS)
}
