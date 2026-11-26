package demucs

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"math"
	"math/rand"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"
)

// This file builds synthetic HTDemucs model files for the tests, so that the
// public surface can be exercised without any external fixture. The state
// dict layout follows the reference implementation, which the loader in
// safetensors.go and htdemucs.go mirrors.

// portModelConfig is the constructor argument set of the synthetic models.
type portModelConfig struct {
	Sources         []string
	AudioChannels   int
	Channels        int
	ChannelsTime    int
	Growth          float64
	NFFT            int
	CAC             bool
	Depth           int
	Rewrite         bool
	FreqEmb         float64
	EmbScale        float64
	KernelSize      int
	TimeStride      int
	Stride          int
	Context         int
	ContextEnc      int
	NormStarts      int
	NormGroups      int
	DconvMode       int
	DconvDepth      int
	DconvComp       int
	TLayers         int
	THiddenScale    float64
	THeads          int
	TCrossFirst     bool
	TNormIn         bool
	TNormFirst      bool
	TNormOut        bool
	TLayerScale     bool
	TGelu           bool
	TWeightPos      float64
	TMaxPeriod      float64
	SampleRate      int
	Segment         float64
	UseTrainSegment bool
}

// portTestConfig returns the default synthetic model: a small but complete
// HTDemucs with a cross transformer, close to the released htdemucs shape.
func portTestConfig() portModelConfig {
	return portModelConfig{
		Sources:         []string{"drums", "bass", "other", "vocals"},
		AudioChannels:   2,
		Channels:        8,
		ChannelsTime:    0,
		Growth:          2,
		NFFT:            2048,
		CAC:             true,
		Depth:           4,
		Rewrite:         true,
		FreqEmb:         0.2,
		EmbScale:        10,
		KernelSize:      8,
		TimeStride:      2,
		Stride:          4,
		Context:         1,
		ContextEnc:      0,
		NormStarts:      2,
		NormGroups:      4,
		DconvMode:       3,
		DconvDepth:      2,
		DconvComp:       4,
		TLayers:         2,
		THiddenScale:    4,
		THeads:          2,
		TCrossFirst:     false,
		TNormIn:         true,
		TNormFirst:      true,
		TNormOut:        true,
		TLayerScale:     true,
		TGelu:           true,
		TWeightPos:      1,
		TMaxPeriod:      10000,
		SampleRate:      11025,
		Segment:         2,
		UseTrainSegment: true,
	}
}

// portKwargs renders the config as HTDemucs constructor kwargs.
func (c portModelConfig) portKwargs() map[string]any {
	return map[string]any{
		"sources":             c.Sources,
		"audio_channels":      c.AudioChannels,
		"channels":            c.Channels,
		"channels_time":       c.ChannelsTime,
		"growth":              c.Growth,
		"nfft":                c.NFFT,
		"wiener_iters":        0,
		"end_iters":           0,
		"wiener_residual":     false,
		"cac":                 c.CAC,
		"depth":               c.Depth,
		"rewrite":             c.Rewrite,
		"multi_freqs":         []any{},
		"multi_freqs_depth":   3,
		"freq_emb":            c.FreqEmb,
		"emb_scale":           c.EmbScale,
		"emb_smooth":          false,
		"kernel_size":         c.KernelSize,
		"time_stride":         c.TimeStride,
		"stride":              c.Stride,
		"context":             c.Context,
		"context_enc":         c.ContextEnc,
		"norm_starts":         c.NormStarts,
		"norm_groups":         c.NormGroups,
		"dconv_mode":          c.DconvMode,
		"dconv_depth":         c.DconvDepth,
		"dconv_comp":          c.DconvComp,
		"dconv_attn":          false,
		"dconv_lstm":          false,
		"dconv_init":          1e-4,
		"bottom_channels":     0,
		"t_layers":            c.TLayers,
		"t_emb":               "sin",
		"t_hidden_scale":      c.THiddenScale,
		"t_heads":             c.THeads,
		"t_dropout":           0.0,
		"t_max_positions":     10000,
		"t_norm_in":           c.TNormIn,
		"t_norm_in_group":     false,
		"t_group_norm":        false,
		"t_norm_first":        c.TNormFirst,
		"t_norm_out":          c.TNormOut,
		"t_max_period":        c.TMaxPeriod,
		"t_weight_decay":      0.0,
		"t_layer_scale":       c.TLayerScale,
		"t_gelu":              c.TGelu,
		"t_weight_pos_embed":  c.TWeightPos,
		"t_sin_random_shift":  0,
		"t_sparse_self_attn":  false,
		"t_sparse_cross_attn": false,
		"t_cross_first":       c.TCrossFirst,
		"rescale":             0,
		"samplerate":          c.SampleRate,
		"segment":             c.Segment,
		"use_train_segment":   c.UseTrainSegment,
	}
}

// portGen collects the tensors of a synthetic model, by name and shape.
type portGen struct {
	cfg    portModelConfig
	rng    *rand.Rand
	shapes map[string][]int
	kinds  map[string]portValue
	order  []string
}

type portValue int

const (
	portWeight portValue = iota
	portBias
	portScaleInit // layer scale parameters, all close to zero
	portScaleOne  // norm affine parameters, near one
)

func newPortGen(cfg portModelConfig, seed int64) *portGen {
	return &portGen{
		cfg:    cfg,
		rng:    rand.New(rand.NewSource(seed)),
		shapes: map[string][]int{},
		kinds:  map[string]portValue{},
	}
}

func (g *portGen) w(name string, shape ...int) {
	g.shapes[name] = shape
	g.kinds[name] = portWeight
	g.order = append(g.order, name)
}

func (g *portGen) b(name string, shape ...int) {
	g.shapes[name] = shape
	g.kinds[name] = portBias
	g.order = append(g.order, name)
}

// normAffine registers a group norm weight and bias, near one, as a trained
// model would leave them.
func (g *portGen) normAffine(name string, dim int) {
	g.w(name+".weight", dim)
	g.shapes[name+".bias"] = []int{dim}
	g.kinds[name+".bias"] = portScaleOne
	g.order = append(g.order, name+".bias")
}

func (g *portGen) layerScale(name string, dim int) {
	g.shapes[name] = []int{dim}
	g.kinds[name] = portScaleInit
	g.order = append(g.order, name)
}

func (g *portGen) dconv(prefix string, channels int) {
	hidden := channels / g.cfg.DconvComp
	for j := 0; j < g.cfg.DconvDepth; j++ {
		p := prefix + ".dconv.layers." + portItoa(j)
		g.w(p+".0.weight", hidden, channels, 3)
		g.b(p+".0.bias", hidden)
		g.normAffine(p+".1", hidden)
		g.w(p+".3.weight", 2*channels, hidden, 1)
		g.b(p+".3.bias", 2*channels)
		g.normAffine(p+".4", 2*channels)
		g.layerScale(p+".6.scale", channels)
	}
}

func (g *portGen) encLayer(prefix string, chin, chout, ker int, freq, empty, norm, rewrite, context bool, dconv bool) {
	if freq {
		g.w(prefix+".conv.weight", chout, chin, ker, 1)
		g.b(prefix+".conv.bias", chout)
	} else {
		g.w(prefix+".conv.weight", chout, chin, ker)
		g.b(prefix+".conv.bias", chout)
	}
	if empty {
		return
	}
	if norm {
		g.normAffine(prefix+".norm1", chout)
	}
	if rewrite {
		if freq {
			g.w(prefix+".rewrite.weight", 2*chout, chout, 1+2*portContextWidth(context), 1+2*portContextWidth(context))
			g.b(prefix+".rewrite.bias", 2*chout)
		} else {
			g.w(prefix+".rewrite.weight", 2*chout, chout, 1+2*portContextWidth(context))
			g.b(prefix+".rewrite.bias", 2*chout)
		}
		if norm {
			g.normAffine(prefix+".norm2", 2*chout)
		}
	}
	if dconv {
		g.dconv(prefix, chout)
	}
}

func (g *portGen) decLayer(prefix string, chin, chout, ker int, freq, empty, last, norm, rewrite, context bool, dconv bool) {
	if freq {
		g.w(prefix+".conv_tr.weight", chin, chout, ker, 1)
		g.b(prefix+".conv_tr.bias", chout)
	} else {
		g.w(prefix+".conv_tr.weight", chin, chout, ker)
		g.b(prefix+".conv_tr.bias", chout)
	}
	if norm {
		g.normAffine(prefix+".norm2", chout)
	}
	if empty {
		return
	}
	if rewrite {
		if freq {
			g.w(prefix+".rewrite.weight", 2*chin, chin, 1+2*portContextWidth(context), 1+2*portContextWidth(context))
			g.b(prefix+".rewrite.bias", 2*chin)
		} else {
			g.w(prefix+".rewrite.weight", 2*chin, chin, 1+2*portContextWidth(context))
			g.b(prefix+".rewrite.bias", 2*chin)
		}
		if norm {
			g.normAffine(prefix+".norm1", 2*chin)
		}
	}
	if dconv {
		g.dconv(prefix, chin)
	}
}

func (g *portGen) attention(prefix string, dim int) {
	g.w(prefix+".in_proj_weight", 3*dim, dim)
	g.b(prefix+".in_proj_bias", 3*dim)
	g.w(prefix+".out_proj.weight", dim, dim)
	g.b(prefix+".out_proj.bias", dim)
}

func (g *portGen) linear(prefix string, outDim, inDim int) {
	g.w(prefix+".weight", outDim, inDim)
	g.b(prefix+".bias", outDim)
}

func (g *portGen) classicLayer(prefix string, dim, hidden int) {
	g.normAffine(prefix+".norm1", dim)
	g.normAffine(prefix+".norm2", dim)
	g.normAffine(prefix+".norm_out", dim)
	g.layerScale(prefix+".gamma_1.scale", dim)
	g.layerScale(prefix+".gamma_2.scale", dim)
	g.attention(prefix+".self_attn", dim)
	g.linear(prefix+".linear1", hidden, dim)
	g.linear(prefix+".linear2", dim, hidden)
}

func (g *portGen) crossLayer(prefix string, dim, hidden int) {
	g.normAffine(prefix+".norm1", dim)
	g.normAffine(prefix+".norm2", dim)
	g.normAffine(prefix+".norm3", dim)
	g.normAffine(prefix+".norm_out", dim)
	g.layerScale(prefix+".gamma_1.scale", dim)
	g.layerScale(prefix+".gamma_2.scale", dim)
	g.attention(prefix+".cross_attn", dim)
	g.linear(prefix+".linear1", hidden, dim)
	g.linear(prefix+".linear2", dim, hidden)
}

// build fills the tensor table following the HTDemucs layer structure, the
// same computation as the reference constructor.
func (g *portGen) build() {
	cfg := g.cfg
	chin := cfg.AudioChannels
	chinZ := chin
	if cfg.CAC {
		chinZ = 2 * chin
	}
	chout := cfg.Channels
	if cfg.ChannelsTime > 0 {
		chout = cfg.ChannelsTime
	}
	choutZ := cfg.Channels
	freqs := cfg.NFFT / 2
	for index := 0; index < cfg.Depth; index++ {
		norm := index >= cfg.NormStarts
		freq := freqs > 1
		ker := cfg.KernelSize
		if !freq {
			ker = cfg.TimeStride * 2
		}
		lastFreq := false
		if freq && freqs <= cfg.KernelSize {
			ker = freqs
			lastFreq = true
		}
		if lastFreq {
			if chout > choutZ {
				choutZ = chout
			}
			chout = choutZ
		}
		g.encLayer("encoder."+portItoa(index), chinZ, choutZ, ker, freq, false, norm, cfg.Rewrite, cfg.ContextEnc > 0, cfg.DconvMode&1 != 0)
		if freq {
			g.encLayer("tencoder."+portItoa(index), chin, chout, cfg.KernelSize, false, lastFreq, norm, cfg.Rewrite, cfg.ContextEnc > 0, cfg.DconvMode&1 != 0)
		}
		if index == 0 {
			chin = cfg.AudioChannels * len(cfg.Sources)
			chinZ = chin
			if cfg.CAC {
				chinZ = 2 * chin
			}
		}
		g.decLayer("decoder."+portItoa(cfg.Depth-1-index), choutZ, chinZ, ker, freq, false, index == 0, norm, cfg.Rewrite, cfg.Context > 0, cfg.DconvMode&2 != 0)
		if freq {
			g.decLayer("tdecoder."+portItoa(cfg.Depth-1-index), chout, chin, cfg.KernelSize, false, lastFreq, index == 0, norm, cfg.Rewrite, cfg.Context > 0, cfg.DconvMode&2 != 0)
		}
		chin = chout
		chinZ = choutZ
		chout = int(cfg.Growth * float64(chout))
		choutZ = int(cfg.Growth * float64(choutZ))
		if freq {
			if freqs <= cfg.KernelSize {
				freqs = 1
			} else {
				freqs /= cfg.Stride
			}
		}
		if index == 0 && cfg.FreqEmb != 0 {
			g.w("freq_emb.embedding.weight", freqs, chinZ)
		}
	}
	if cfg.TLayers > 0 {
		dim := chinZ
		hidden := int(float64(dim) * cfg.THiddenScale)
		g.normAffine("crosstransformer.norm_in", dim)
		g.normAffine("crosstransformer.norm_in_t", dim)
		for i := 0; i < cfg.TLayers; i++ {
			parity := 0
			if cfg.TCrossFirst {
				parity = 1
			}
			classic := i%2 == parity
			lp := "crosstransformer.layers." + portItoa(i)
			lpt := "crosstransformer.layers_t." + portItoa(i)
			if classic {
				g.classicLayer(lp, dim, hidden)
				g.classicLayer(lpt, dim, hidden)
			} else {
				g.crossLayer(lp, dim, hidden)
				g.crossLayer(lpt, dim, hidden)
			}
		}
	}
}

func portBoolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

func portItoa(i int) string { return strconv.Itoa(i) }

func portAtoi(s string) int { n, _ := strconv.Atoi(s); return n }

func portContextWidth(context bool) int {
	if context {
		return 1
	}
	return 0
}

// portTensorValues fills the tensors with deterministic pseudo random
// values, small enough to keep the model output well inside the float32
// range.
func (g *portGen) values(name string, n int) []float32 {
	out := make([]float32, n)
	switch g.kinds[name] {
	case portBias:
		for i := range out {
			out[i] = float32(g.rng.NormFloat64() * 0.01)
		}
	case portScaleInit:
		for i := range out {
			out[i] = 1e-4
		}
	case portScaleOne:
		for i := range out {
			out[i] = float32(1 + g.rng.NormFloat64()*0.02)
		}
	default:
		for i := range out {
			out[i] = float32(g.rng.NormFloat64() * 0.02)
		}
	}
	return out
}

// portWriteModel writes a hub layout safetensors file for the config.
func portWriteModel(t *testing.T, cfg portModelConfig, seed int64) string {
	t.Helper()
	g := newPortGen(cfg, seed)
	g.build()
	kwargs, err := json.Marshal(cfg.portKwargs())
	if err != nil {
		t.Fatal(err)
	}
	meta := map[string]string{
		"klass":  "demucs.htdemucs.HTDemucs",
		"args":   "[]",
		"kwargs": string(kwargs),
	}
	path := filepath.Join(t.TempDir(), "model.safetensors")
	if err := portWriteSafetensors(path, meta, g); err != nil {
		t.Fatal(err)
	}
	return path
}

// portWriteSafetensors assembles the file: a little endian header length,
// the JSON header and the float16 data block, in the order of definition.
func portWriteSafetensors(path string, meta map[string]string, g *portGen) error {
	names := append([]string{}, g.order...)
	sort.Strings(names)
	entries := map[string]any{}
	if len(meta) > 0 {
		m := map[string]string{}
		for k, v := range meta {
			m[k] = v
		}
		entries["__metadata__"] = m
	}
	var data []byte
	var offset int64
	for _, name := range names {
		n := 1
		for _, d := range g.shapes[name] {
			n *= d
		}
		vals := g.values(name, n)
		raw := make([]byte, 0, 2*n)
		for _, v := range vals {
			raw = binary.LittleEndian.AppendUint16(raw, portF16(v))
		}
		entries[name] = map[string]any{
			"dtype":        "F16",
			"shape":        g.shapes[name],
			"data_offsets": []int64{offset, offset + int64(len(raw))},
		}
		data = append(data, raw...)
		offset += int64(len(raw))
	}
	header, err := json.Marshal(entries)
	if err != nil {
		return err
	}
	out, err := os.Create(path)
	if err != nil {
		return err
	}
	var head [8]byte
	binary.LittleEndian.PutUint64(head[:], uint64(len(header)))
	if _, err := out.Write(head[:]); err != nil {
		out.Close()
		return err
	}
	if _, err := out.Write(header); err != nil {
		out.Close()
		return err
	}
	if _, err := out.Write(data); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}

// portF16 converts a float32 to an IEEE 754 half precision value.
func portF16(f float32) uint16 {
	if math.IsNaN(float64(f)) {
		return 0x7e00
	}
	if math.IsInf(float64(f), 1) {
		return 0x7c00
	}
	if math.IsInf(float64(f), -1) {
		return 0xfc00
	}
	bits := math.Float32bits(f)
	sign := uint32(bits>>16) & 0x8000
	exp := int32(bits>>23) & 0xff
	frac := bits & 0x7fffff
	if exp == 0 {
		return uint16(sign | frac>>13)
	}
	if exp == 0xff {
		return uint16(sign | 0x7c00 | frac>>13)
	}
	e := exp - 127 + 15
	if e >= 0x1f {
		return uint16(sign | 0x7c00)
	}
	if e <= 0 {
		if e < -10 {
			return uint16(sign)
		}
		frac |= 0x800000
		shift := uint32(14 - e)
		half := frac >> shift
		if frac>>(shift-1)&1 == 1 {
			half++
		}
		return uint16(sign | half)
	}
	half := uint32(e)<<10 | frac>>13
	if frac>>12&1 == 1 {
		half++
	}
	return uint16(sign | half)
}

// portWriteExported writes an exported layout file (format "demucs-go/v1")
// holding the given member configs and per model, per source bag weights.
func portWriteExported(t *testing.T, path string, cfgs []portModelConfig, weights [][]float32, seed int64) {
	t.Helper()
	type member struct {
		gen    *portGen
		kwargs []byte
	}
	members := make([]member, len(cfgs))
	for i, cfg := range cfgs {
		g := newPortGen(cfg, seed+int64(i))
		g.build()
		kwargs, err := json.Marshal(cfg.portKwargs())
		if err != nil {
			t.Fatal(err)
		}
		members[i] = member{gen: g, kwargs: kwargs}
	}
	modelsJSON := "["
	for i, m := range members {
		if i > 0 {
			modelsJSON += ","
		}
		modelsJSON += string(m.kwargs)
	}
	modelsJSON += "]"
	weightsJSON, err := json.Marshal(weights)
	if err != nil {
		t.Fatal(err)
	}
	meta := map[string]string{
		"format":  "demucs-go/v1",
		"models":  modelsJSON,
		"weights": string(weightsJSON),
	}
	entries := map[string]any{}
	entries["__metadata__"] = meta
	names := []string{}
	for i, m := range members {
		for name := range m.gen.shapes {
			names = append(names, fmt.Sprintf("models.%d.%s", i, name))
		}
	}
	sort.Strings(names)
	var data []byte
	var offset int64
	for _, full := range names {
		// The name is "models.<i>.<key>"; split off the member index.
		rest := full[len("models."):]
		dot := strings.IndexByte(rest, '.')
		i := portAtoi(rest[:dot])
		name := rest[dot+1:]
		gen := members[i].gen
		n := 1
		for _, d := range gen.shapes[name] {
			n *= d
		}
		vals := gen.values(name, n)
		raw := make([]byte, 0, 2*n)
		for _, v := range vals {
			raw = binary.LittleEndian.AppendUint16(raw, portF16(v))
		}
		entries[full] = map[string]any{
			"dtype":        "F16",
			"shape":        gen.shapes[name],
			"data_offsets": []int64{offset, offset + int64(len(raw))},
		}
		data = append(data, raw...)
		offset += int64(len(raw))
	}
	header, err := json.Marshal(entries)
	if err != nil {
		t.Fatal(err)
	}
	out, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	var head [8]byte
	binary.LittleEndian.PutUint64(head[:], uint64(len(header)))
	for _, part := range [][]byte{head[:], header, data} {
		if _, err := out.Write(part); err != nil {
			out.Close()
			t.Fatal(err)
		}
	}
	if err := out.Close(); err != nil {
		t.Fatal(err)
	}
}

// portLoadFixture loads a generated fixture from /tmp/fixtures, skipping the
// test when it is not present.
func portLoadFixture(t *testing.T, name string) *Model {
	t.Helper()
	model, err := Load("/tmp/fixtures/" + name)
	if err != nil {
		t.Fatalf("Load(%s): %v", name, err)
	}
	return model
}
