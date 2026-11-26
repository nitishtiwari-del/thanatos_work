package demucs

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"math"
	"math/rand"
	"os"
	"path/filepath"
	"testing"
)

// portConfig is a tiny model whose architecture exercises the frequency
// branch, the time branch and the cross transformer.
const portConfig = `{"sources": ["drums", "bass", "other", "vocals"], "audio_channels": 2,
	"channels": 4, "depth": 4, "nfft": 512, "t_layers": 2, "t_heads": 4,
	"t_hidden_scale": 2.0, "samplerate": 8000, "segment": 1, "norm_starts": 2,
	"dconv_comp": 2}`

// portRequests returns every tensor a model needs, by building it against an
// empty file.
func portRequests(t *testing.T, args string) []tensorRequest {
	t.Helper()
	var keywords map[string]json.RawMessage
	if err := json.Unmarshal([]byte(args), &keywords); err != nil {
		t.Fatalf("parsing the test config: %v", err)
	}
	cfg, err := parseConfig(nil, keywords)
	if err != nil {
		t.Fatalf("parsing the test config: %v", err)
	}
	l := &loader{file: &safeTensors{tensors: map[string]*tensor{}}}
	if _, err := buildModel(cfg, l); err == nil {
		t.Fatal("expected an empty file to be rejected")
	}
	return l.missing
}

func portFloat16(v float32) uint16 {
	bits := math.Float32bits(v)
	sign := uint16(bits >> 16 & 0x8000)
	exponent := int32(bits>>23&0xff) - 127 + 15
	mantissa := bits & 0x7fffff
	switch {
	case exponent <= 0:
		return sign
	case exponent >= 31:
		return sign | 0x7c00
	}
	return sign | uint16(exponent)<<10 | uint16(mantissa>>13)
}

// portModelBytes builds a safetensors file holding random weights for the
// given model arguments.
func portModelBytes(t *testing.T, metadata map[string]string, args []string, prefixed bool, seed int64) []byte {
	t.Helper()
	header := map[string]any{}
	if len(metadata) > 0 {
		header["__metadata__"] = metadata
	}
	var blob []byte
	for i, member := range args {
		rng := rand.New(rand.NewSource(seed + int64(i)))
		prefix := ""
		if prefixed {
			prefix = "models." + string(rune('0'+i)) + "."
		}
		for _, request := range portRequests(t, member) {
			start := len(blob)
			for j := 0; j < numel(request.shape); j++ {
				blob = binary.LittleEndian.AppendUint16(blob, portFloat16(float32(rng.NormFloat64()*0.5)))
			}
			header[prefix+request.name] = map[string]any{
				"dtype":        "F16",
				"shape":        request.shape,
				"data_offsets": []int{start, len(blob)},
			}
		}
	}
	raw, err := json.Marshal(header)
	if err != nil {
		t.Fatalf("encoding the test header: %v", err)
	}
	for len(raw)%8 != 0 {
		raw = append(raw, ' ')
	}
	out := binary.LittleEndian.AppendUint64(nil, uint64(len(raw)))
	out = append(out, raw...)
	return append(out, blob...)
}

// portWriteModel writes an exported layout model file and returns its path.
func portWriteModel(t *testing.T, args []string, weights [][]float32, seed int64) string {
	t.Helper()
	metadata := map[string]string{"format": exportedFormat, "models": "[" + portJoin(args) + "]"}
	if weights != nil {
		encoded, err := json.Marshal(weights)
		if err != nil {
			t.Fatalf("encoding the bag weights: %v", err)
		}
		metadata["weights"] = string(encoded)
	}
	path := filepath.Join(t.TempDir(), "model.safetensors")
	if err := os.WriteFile(path, portModelBytes(t, metadata, args, true, seed), 0o644); err != nil {
		t.Fatalf("writing the test model: %v", err)
	}
	return path
}

// portWriteHubModel writes a hub layout model file and returns its path.
func portWriteHubModel(t *testing.T, args string, seed int64) string {
	t.Helper()
	metadata := map[string]string{
		"klass":  "demucs.htdemucs.HTDemucs",
		"args":   "[]",
		"kwargs": args,
	}
	path := filepath.Join(t.TempDir(), "hub.safetensors")
	if err := os.WriteFile(path, portModelBytes(t, metadata, []string{args}, false, seed), 0o644); err != nil {
		t.Fatalf("writing the test model: %v", err)
	}
	return path
}

func portJoin(args []string) string {
	out := ""
	for i, arg := range args {
		if i > 0 {
			out += ","
		}
		out += arg
	}
	return out
}

func portMix(channels, length int) [][]float32 {
	mix := make([][]float32, channels)
	for c := range mix {
		mix[c] = make([]float32, length)
		for i := range mix[c] {
			mix[c][i] = float32(0.3*math.Sin(float64(i)*0.01+float64(c)) + 0.1*math.Cos(float64(i)*0.13))
		}
	}
	return mix
}

func portSame(a, b *Separation) bool {
	for s := range a.Stems {
		for c := range a.Stems[s] {
			for i := range a.Stems[s][c] {
				if a.Stems[s][c][i] != b.Stems[s][c][i] {
					return false
				}
			}
		}
	}
	return true
}

func portUnshifted() *Options {
	opts := DefaultOptions()
	opts.Shifts = 0
	return opts
}

func TestPortModelFileLoading(t *testing.T) {
	model, err := Load(portWriteModel(t, []string{portConfig}, nil, 1))
	if err != nil {
		t.Fatalf("loading: %v", err)
	}
	want := []string{"drums", "bass", "other", "vocals"}
	for i, source := range want {
		if model.Sources[i] != source {
			t.Fatalf("source %d is %q, want %q", i, model.Sources[i], source)
		}
	}
	if model.SampleRate != 8000 || model.AudioChannels != 2 {
		t.Fatalf("got rate %d and %d channels", model.SampleRate, model.AudioChannels)
	}
	if model.Segment() != 8000 {
		t.Fatalf("segment %d samples, want 8000", model.Segment())
	}
	if Backend() == "" || DefaultCacheDir() == "" {
		t.Fatal("the backend and the cache directory must be named")
	}
}

func TestPortReaderAndBagLoading(t *testing.T) {
	path := portWriteModel(t, []string{portConfig}, nil, 2)
	fromPath, err := Load(path)
	if err != nil {
		t.Fatalf("loading: %v", err)
	}
	file, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	fromReader, err := LoadReader(file)
	if err != nil {
		t.Fatalf("loading from a reader: %v", err)
	}
	mix := portMix(2, 5000)
	first, err := fromPath.Separate(mix, portUnshifted())
	if err != nil {
		t.Fatal(err)
	}
	second, err := fromReader.Separate(mix, portUnshifted())
	if err != nil {
		t.Fatal(err)
	}
	if !portSame(first, second) {
		t.Fatal("loading from a reader gave a different model")
	}

	bag, err := Load(portWriteModel(t, []string{portConfig, portConfig}, [][]float32{
		{1, 0.5, 1, 0.25}, {0.5, 1, 0.25, 1},
	}, 3))
	if err != nil {
		t.Fatalf("loading a bag: %v", err)
	}
	if bag.Segment() != fromPath.Segment() || bag.SampleRate != fromPath.SampleRate {
		t.Fatal("the bag disagrees with its members")
	}
	if len(bag.Sources) != len(fromPath.Sources) {
		t.Fatal("the bag has different sources")
	}
}

func TestPortHubFormatLoading(t *testing.T) {
	hub := portWriteHubModel(t, portConfig, 4)
	model, err := LoadFiles([]string{hub}, nil)
	if err != nil {
		t.Fatalf("loading a hub file: %v", err)
	}
	if len(model.Sources) != 4 || model.Segment() != 8000 {
		t.Fatal("the hub file disagrees with its arguments")
	}
	if _, err := LoadFiles([]string{hub}, [][]float32{{1, 1}}); err == nil {
		t.Fatal("expected a weight row covering every source")
	}
	if _, err := LoadFiles(nil, nil); err == nil {
		t.Fatal("expected an error for an empty file list")
	}
}

func TestPortModelFileErrors(t *testing.T) {
	dir := t.TempDir()
	if _, err := Load(filepath.Join(dir, "missing.safetensors")); err == nil {
		t.Fatal("expected an error for a missing file")
	}
	garbage := filepath.Join(dir, "garbage.safetensors")
	if err := os.WriteFile(garbage, []byte("definitely not a model"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(garbage); err == nil {
		t.Fatal("expected an error for a file that is not safetensors")
	}
	raw := portModelBytes(t, map[string]string{"format": "demucs/v2", "models": "[" + portConfig + "]"},
		[]string{portConfig}, true, 5)
	unknown := filepath.Join(dir, "unknown.safetensors")
	if err := os.WriteFile(unknown, raw, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(unknown); err == nil {
		t.Fatal("expected an error for an unknown format")
	}
	good := portModelBytes(t, map[string]string{"format": exportedFormat, "models": "[" + portConfig + "]"},
		[]string{portConfig}, true, 5)
	truncated := filepath.Join(dir, "truncated.safetensors")
	if err := os.WriteFile(truncated, good[:len(good)/2], 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(truncated); err == nil {
		t.Fatal("expected an error for a truncated file")
	}
	if _, err := LoadReader(bytes.NewReader(nil)); err == nil {
		t.Fatal("expected an error for an empty file")
	}
}

func TestPortSeparationShapeAndAccessors(t *testing.T) {
	model, err := Load(portWriteModel(t, []string{portConfig}, nil, 6))
	if err != nil {
		t.Fatal(err)
	}
	separation, err := model.Separate(portMix(2, 12000), portUnshifted())
	if err != nil {
		t.Fatalf("separating: %v", err)
	}
	if len(separation.Sources) != len(model.Sources) || len(separation.Stems) != len(model.Sources) {
		t.Fatalf("got %d stems for %d sources", len(separation.Stems), len(model.Sources))
	}
	for i, stem := range separation.Stems {
		if separation.Sources[i] != model.Sources[i] {
			t.Fatalf("source %d is %q", i, separation.Sources[i])
		}
		if len(stem) != model.AudioChannels || len(stem[0]) != 12000 {
			t.Fatalf("stem %d has %d channels of %d samples", i, len(stem), len(stem[0]))
		}
	}
	if separation.Stem("vocals") == nil || len(separation.Mono("vocals")) != 12000 {
		t.Fatal("the vocals stem is missing")
	}
	if separation.Stem("piano") != nil || separation.Mono("piano") != nil {
		t.Fatal("an unknown stem must be nil")
	}
}

func TestPortSeparationDeterminism(t *testing.T) {
	model, err := Load(portWriteModel(t, []string{portConfig}, nil, 7))
	if err != nil {
		t.Fatal(err)
	}
	mix := portMix(2, 12000)
	opts := portUnshifted()
	first, err := model.Separate(mix, opts)
	if err != nil {
		t.Fatal(err)
	}
	again, err := model.Separate(mix, opts)
	if err != nil {
		t.Fatal(err)
	}
	if !portSame(first, again) {
		t.Fatal("the same options gave a different result")
	}
	opts.Seed = 1234
	seeded, err := model.Separate(mix, opts)
	if err != nil {
		t.Fatal(err)
	}
	if !portSame(first, seeded) {
		t.Fatal("the seed changed a separation without shifts")
	}
	opts.Workers = 4
	concurrent, err := model.Separate(mix, opts)
	if err != nil {
		t.Fatal(err)
	}
	if !portSame(first, concurrent) {
		t.Fatal("the worker count changed the result")
	}
}

func TestPortChunkingAndOverlap(t *testing.T) {
	model, err := Load(portWriteModel(t, []string{portConfig}, nil, 8))
	if err != nil {
		t.Fatal(err)
	}
	mix := portMix(2, 12000)
	quarter, err := model.Separate(mix, portUnshifted())
	if err != nil {
		t.Fatal(err)
	}
	wide := portUnshifted()
	wide.Overlap = 0.5
	half, err := model.Separate(mix, wide)
	if err != nil {
		t.Fatal(err)
	}
	if portSame(quarter, half) {
		t.Fatal("the overlap did not change the output")
	}
	short := portUnshifted()
	short.Segment = 0.5
	chunked, err := model.Separate(mix, short)
	if err != nil {
		t.Fatal(err)
	}
	if portSame(quarter, chunked) {
		t.Fatal("the chunk length did not change the output")
	}
	tooLong := portUnshifted()
	tooLong.Segment = 10
	if _, err := model.Separate(mix, tooLong); err == nil {
		t.Fatal("expected a chunk longer than the model segment to be rejected")
	}
	whole := portUnshifted()
	whole.NoSplit = true
	if _, err := model.Separate(mix, whole); err == nil {
		t.Fatal("expected an unsplit mix longer than the segment to be rejected")
	}
	fits, err := model.Separate(portMix(2, 6000), whole)
	if err != nil {
		t.Fatalf("separating without splitting: %v", err)
	}
	if len(fits.Stems[0][0]) != 6000 {
		t.Fatalf("got %d samples", len(fits.Stems[0][0]))
	}
}

func TestPortShiftsAveraging(t *testing.T) {
	model, err := Load(portWriteModel(t, []string{portConfig}, nil, 9))
	if err != nil {
		t.Fatal(err)
	}
	mix := portMix(2, 12000)
	plain, err := model.Separate(mix, portUnshifted())
	if err != nil {
		t.Fatal(err)
	}
	opts := DefaultOptions()
	opts.Shifts = 2
	opts.Seed = 3
	shifted, err := model.Separate(mix, opts)
	if err != nil {
		t.Fatal(err)
	}
	repeated, err := model.Separate(mix, opts)
	if err != nil {
		t.Fatal(err)
	}
	if !portSame(shifted, repeated) {
		t.Fatal("the same seed gave different shifts")
	}
	if portSame(shifted, plain) {
		t.Fatal("the shift trick did not change the output")
	}
	opts.Seed = 4
	other, err := model.Separate(mix, opts)
	if err != nil {
		t.Fatal(err)
	}
	if portSame(shifted, other) {
		t.Fatal("two seeds gave the same shifts")
	}
}

func TestPortBagAveraging(t *testing.T) {
	first := portWriteModel(t, []string{portConfig}, nil, 10)
	second := portWriteModel(t, []string{portConfig}, nil, 11)
	single, err := Load(first)
	if err != nil {
		t.Fatal(err)
	}
	bag, err := LoadFiles([]string{first, second}, [][]float32{
		{1, 0, 1, 0}, {0, 1, 0, 1},
	})
	if err != nil {
		t.Fatal(err)
	}
	mix := portMix(2, 9000)
	alone, err := single.Separate(mix, portUnshifted())
	if err != nil {
		t.Fatal(err)
	}
	bagged, err := bag.Separate(mix, portUnshifted())
	if err != nil {
		t.Fatal(err)
	}
	if portSame(alone, bagged) {
		t.Fatal("the bag gave the same result as a single model")
	}
	// With a weight of one for the first model and zero for the second, the
	// drums stem of the bag is exactly the one of the first model.
	for c := range alone.Stems[0] {
		for i := range alone.Stems[0][c] {
			if math.Abs(float64(alone.Stems[0][c][i]-bagged.Stems[0][c][i])) > 1e-5 {
				t.Fatalf("the weighted average dropped the first model at %d/%d", c, i)
			}
		}
	}
}

func TestPortProgressAndCancellation(t *testing.T) {
	model, err := Load(portWriteModel(t, []string{portConfig}, nil, 12))
	if err != nil {
		t.Fatal(err)
	}
	mix := portMix(2, 20000)
	opts := portUnshifted()
	var calls [][2]int
	opts.Progress = func(done, total int) { calls = append(calls, [2]int{done, total}) }
	if _, err := model.Separate(mix, opts); err != nil {
		t.Fatal(err)
	}
	if len(calls) < 2 {
		t.Fatalf("got %d progress calls", len(calls))
	}
	last := calls[len(calls)-1]
	if last[1] == 0 || last[0] != last[1] {
		t.Fatalf("the last progress call is %v", last)
	}

	cancelled, cancel := context.WithCancel(context.Background())
	cancel()
	aborted := portUnshifted()
	aborted.Context = cancelled
	if _, err := model.Separate(mix, aborted); err == nil {
		t.Fatal("expected a cancelled context to abort the separation")
	}

	running, stop := context.WithCancel(context.Background())
	midway := portUnshifted()
	midway.Context = running
	midway.Progress = func(done, total int) { stop() }
	if _, err := model.Separate(mix, midway); err == nil {
		t.Fatal("expected a cancellation while running to abort the separation")
	}
}

func TestPortInputValidation(t *testing.T) {
	model, err := Load(portWriteModel(t, []string{portConfig}, nil, 13))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := model.Separate(nil, portUnshifted()); err == nil {
		t.Fatal("expected an error for an empty mix")
	}
	if _, err := model.Separate([][]float32{{}}, portUnshifted()); err == nil {
		t.Fatal("expected an error for an empty channel")
	}
	if _, err := model.Separate([][]float32{{1, 2, 3}, {1, 2}}, portUnshifted()); err == nil {
		t.Fatal("expected an error for channels of different lengths")
	}
	wide, err := model.Separate(portMix(5, 5000), portUnshifted())
	if err != nil {
		t.Fatal(err)
	}
	if len(wide.Stems[0]) != model.AudioChannels {
		t.Fatalf("got %d channels", len(wide.Stems[0]))
	}
	mono, err := model.Separate(portMix(1, 5000), portUnshifted())
	if err != nil {
		t.Fatal(err)
	}
	if len(mono.Stems[0]) != model.AudioChannels || len(mono.Stems[0][0]) != 5000 {
		t.Fatal("a single channel must be duplicated over the model channels")
	}
}

func TestPortResampling(t *testing.T) {
	signal := make([]float32, 4000)
	for i := range signal {
		signal[i] = float32(math.Sin(2 * math.Pi * 220 * float64(i) / 8000))
	}
	same := Resample(signal, 8000, 8000)
	if len(same) != len(signal) || &same[0] != &signal[0] {
		t.Fatal("resampling to the same rate must return the input")
	}
	down := Resample(signal, 8000, 4000)
	if len(down) != 2000 {
		t.Fatalf("downsampled to %d samples", len(down))
	}
	up := Resample(signal, 8000, 16000)
	if len(up) != 8000 {
		t.Fatalf("upsampled to %d samples", len(up))
	}
	for i := 200; i < len(up)-200; i++ {
		want := math.Sin(2 * math.Pi * 220 * float64(i) / 16000)
		if math.Abs(float64(up[i])-want) > 5e-3 {
			t.Fatalf("sample %d is %v, want %v", i, up[i], want)
		}
	}
	stereo := ResampleChannels([][]float32{signal, signal}, 8000, 4000)
	if len(stereo) != 2 || len(stereo[0]) != 2000 {
		t.Fatal("resampling must work per channel")
	}

	model, err := Load(portWriteModel(t, []string{portConfig}, nil, 14))
	if err != nil {
		t.Fatal(err)
	}
	mix := portMix(2, 6000)
	direct, err := model.Separate(mix, portUnshifted())
	if err != nil {
		t.Fatal(err)
	}
	atRate, err := model.SeparateAt(mix, model.SampleRate, portUnshifted())
	if err != nil {
		t.Fatal(err)
	}
	if !portSame(direct, atRate) {
		t.Fatal("SeparateAt at the model rate must equal Separate")
	}
	resampled, err := model.SeparateAt(portMix(2, 12000), 16000, portUnshifted())
	if err != nil {
		t.Fatal(err)
	}
	if len(resampled.Stems[0][0]) != 6000 {
		t.Fatalf("got %d samples at the model rate", len(resampled.Stems[0][0]))
	}
}

func TestPortFFTMatchesNaiveTransform(t *testing.T) {
	n := 32
	plan := newFFTPlan(n)
	re := make([]float64, n)
	im := make([]float64, n)
	src := make([]float64, n)
	for i := range src {
		src[i] = math.Sin(float64(i)) + 0.3*float64(i%3)
		re[i] = src[i]
	}
	plan.transform(re, im)
	for k := 0; k < n; k++ {
		var wantRe, wantIm float64
		for j := 0; j < n; j++ {
			angle := -2 * math.Pi * float64(k*j) / float64(n)
			wantRe += src[j] * math.Cos(angle)
			wantIm += src[j] * math.Sin(angle)
		}
		if math.Abs(wantRe-re[k]) > 1e-9 || math.Abs(wantIm-im[k]) > 1e-9 {
			t.Fatalf("bin %d is (%v,%v), want (%v,%v)", k, re[k], im[k], wantRe, wantIm)
		}
	}
	plan.inverse(re, im)
	for i := range src {
		if math.Abs(re[i]-src[i]) > 1e-9 {
			t.Fatalf("sample %d is %v, want %v", i, re[i], src[i])
		}
	}
}

func TestPortConvolutionsMatchNaive(t *testing.T) {
	cin, cout, kernel, length := 3, 4, 5, 17
	x := newTensor(cin, length)
	for i := range x.data {
		x.data[i] = float32(math.Sin(float64(i) * 0.7))
	}
	w := newTensor(cout, cin, kernel)
	for i := range w.data {
		w.data[i] = float32(math.Cos(float64(i) * 0.3))
	}
	bias := make([]float32, cout)
	for i := range bias {
		bias[i] = float32(i) * 0.1
	}
	for _, stride := range []int{1, 2, 3} {
		for _, pad := range []int{0, 1, 2} {
			for _, dilation := range []int{1, 2} {
				got := conv1d(x, w, bias, stride, pad, dilation)
				outLen := (length+2*pad-dilation*(kernel-1)-1)/stride + 1
				for co := 0; co < cout; co++ {
					for o := 0; o < outLen; o++ {
						want := float64(bias[co])
						for ci := 0; ci < cin; ci++ {
							for j := 0; j < kernel; j++ {
								idx := o*stride + j*dilation - pad
								if idx < 0 || idx >= length {
									continue
								}
								want += float64(w.data[(co*cin+ci)*kernel+j]) * float64(x.data[ci*length+idx])
							}
						}
						if math.Abs(want-float64(got.row(co)[o])) > 1e-4 {
							t.Fatalf("stride %d pad %d dilation %d: [%d][%d] is %v, want %v",
								stride, pad, dilation, co, o, got.row(co)[o], want)
						}
					}
				}
			}
		}
	}

	wt := newTensor(cin, cout, kernel)
	for i := range wt.data {
		wt.data[i] = float32(math.Cos(float64(i) * 0.25))
	}
	stride := 2
	got := convTranspose1d(x, wt, bias, stride)
	outLen := (length-1)*stride + kernel
	want := make([]float64, cout*outLen)
	for co := 0; co < cout; co++ {
		for o := 0; o < outLen; o++ {
			want[co*outLen+o] = float64(bias[co])
		}
		for ci := 0; ci < cin; ci++ {
			for ti := 0; ti < length; ti++ {
				for j := 0; j < kernel; j++ {
					want[co*outLen+ti*stride+j] += float64(x.data[ci*length+ti]) *
						float64(wt.data[(ci*cout+co)*kernel+j])
				}
			}
		}
	}
	for i, v := range want {
		if math.Abs(v-float64(got.data[i])) > 1e-4 {
			t.Fatalf("transposed convolution at %d is %v, want %v", i, got.data[i], v)
		}
	}
}

func TestPortReflectPadding(t *testing.T) {
	got := padReflect1d([]float32{1, 2, 3, 4, 5}, 1, 5, 2, 3)
	want := []float32{3, 2, 1, 2, 3, 4, 5, 4, 3, 2}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("index %d is %v, want %v (%v)", i, got[i], want[i], got)
		}
	}
}

func TestPortStftRoundTripAndScale(t *testing.T) {
	nfft := 64
	hop := nfft / 4
	plan := newFFTPlan(nfft)
	length := 512
	x := make([]float32, length)
	for i := range x {
		x[i] = float32(math.Sin(float64(i)*0.3) + 0.5*math.Cos(float64(i)*0.05))
	}
	z := stft(x, 1, length, nfft, hop, plan)
	back := istft(z, hop, length, plan)
	for i := nfft; i < length-nfft; i++ {
		if math.Abs(float64(back.row(0)[i]-x[i])) > 1e-4 {
			t.Fatalf("sample %d is %v, want %v", i, back.row(0)[i], x[i])
		}
	}

	bin, amplitude := 8, 0.7
	tone := make([]float32, length)
	for i := range tone {
		tone[i] = float32(amplitude * math.Cos(2*math.Pi*float64(bin)*float64(i)/float64(nfft)))
	}
	spectrum := stft(tone, 1, length, nfft, hop, plan)
	var windowSum float64
	for _, w := range hannWindow(nfft) {
		windowSum += w
	}
	// torch normalizes the transform by the square root of the window size.
	expected := amplitude / 2 * windowSum / math.Sqrt(float64(nfft))
	magnitude := math.Hypot(float64(spectrum.row(0, bin)[4]), float64(spectrum.row(1, bin)[4]))
	if math.Abs(magnitude-expected) > 1e-3*expected {
		t.Fatalf("magnitude %v, want %v", magnitude, expected)
	}
}
