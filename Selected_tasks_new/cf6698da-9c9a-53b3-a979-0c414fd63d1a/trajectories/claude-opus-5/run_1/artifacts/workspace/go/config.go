package demucs

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

// rational holds a segment duration in seconds without loss of precision, so
// that the chunk length in samples matches the fractions.Fraction used by
// demucs.htdemucs.
type rational struct {
	num int64
	den int64
}

func (r rational) float() float64 { return float64(r.num) / float64(r.den) }

// samples returns int(segment * samplerate), computed exactly.
func (r rational) samples(sampleRate int) int {
	return int(r.num * int64(sampleRate) / r.den)
}

func gcd64(a, b int64) int64 {
	if a < 0 {
		a = -a
	}
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

func newRational(num, den int64) (rational, error) {
	if den == 0 {
		return rational{}, fmt.Errorf("segment has a zero denominator")
	}
	if den < 0 {
		num, den = -num, -den
	}
	if g := gcd64(num, den); g > 1 {
		num, den = num/g, den/g
	}
	return rational{num: num, den: den}, nil
}

// parseDecimalRational converts a decimal literal such as "7.8" or "1e3" into
// an exact fraction.
func parseDecimalRational(text string) (rational, error) {
	s := strings.TrimSpace(text)
	exponent := 0
	if i := strings.IndexAny(s, "eE"); i >= 0 {
		e, err := strconv.Atoi(s[i+1:])
		if err != nil {
			return rational{}, fmt.Errorf("invalid number %q", text)
		}
		exponent = e
		s = s[:i]
	}
	if i := strings.IndexByte(s, '.'); i >= 0 {
		exponent -= len(s) - i - 1
		s = s[:i] + s[i+1:]
	}
	num, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return rational{}, fmt.Errorf("invalid number %q", text)
	}
	den := int64(1)
	for ; exponent > 0; exponent-- {
		num *= 10
	}
	for ; exponent < 0; exponent++ {
		den *= 10
	}
	return newRational(num, den)
}

// htConfig holds the constructor arguments of demucs.htdemucs.HTDemucs.
type htConfig struct {
	Sources          []string
	AudioChannels    int
	Channels         int
	ChannelsTime     int
	Growth           float64
	NFFT             int
	CaC              bool
	Depth            int
	Rewrite          bool
	MultiFreqs       []int
	FreqEmb          float64
	EmbScale         float64
	KernelSize       int
	TimeStride       int
	Stride           int
	Context          int
	ContextEnc       int
	NormStarts       int
	NormGroups       int
	DConvMode        int
	DConvDepth       int
	DConvComp        float64
	BottomChannels   int
	TLayers          int
	TEmb             string
	THiddenScale     float64
	THeads           int
	TNormIn          bool
	TNormInGroup     int
	TGroupNorm       int
	TNormFirst       bool
	TNormOut         int
	TMaxPeriod       float64
	TLayerScale      bool
	TGelu            bool
	TWeightPosEmbed  float64
	TSinRandomShift  int
	TSparseSelfAttn  bool
	TSparseCrossAttn bool
	TAutoSparsity    bool
	TCrossFirst      bool
	SampleRate       int
	Segment          rational
	UseTrainSegment  bool
}

func defaultConfig() htConfig {
	return htConfig{
		AudioChannels:   2,
		Channels:        48,
		ChannelsTime:    0,
		Growth:          2,
		NFFT:            4096,
		CaC:             true,
		Depth:           4,
		Rewrite:         true,
		FreqEmb:         0.2,
		EmbScale:        10,
		KernelSize:      8,
		TimeStride:      2,
		Stride:          4,
		Context:         1,
		ContextEnc:      0,
		NormStarts:      4,
		NormGroups:      4,
		DConvMode:       1,
		DConvDepth:      2,
		DConvComp:       8,
		BottomChannels:  0,
		TLayers:         5,
		TEmb:            "sin",
		THiddenScale:    4.0,
		THeads:          8,
		TNormIn:         true,
		TNormInGroup:    0,
		TGroupNorm:      0,
		TNormFirst:      true,
		TNormOut:        1,
		TMaxPeriod:      10000.0,
		TLayerScale:     true,
		TGelu:           true,
		TWeightPosEmbed: 1.0,
		TSinRandomShift: 0,
		TCrossFirst:     false,
		SampleRate:      44100,
		Segment:         rational{num: 10, den: 1},
		UseTrainSegment: true,
	}
}

// positionalArgs lists the HTDemucs constructor parameters in declaration
// order, so that a package storing positional arguments can be read back.
var positionalArgs = []string{
	"sources", "audio_channels", "channels", "channels_time", "growth", "nfft",
	"wiener_iters", "end_iters", "wiener_residual", "cac", "depth", "rewrite",
	"multi_freqs", "multi_freqs_depth", "freq_emb", "emb_scale", "emb_smooth",
	"kernel_size", "time_stride", "stride", "context", "context_enc",
	"norm_starts", "norm_groups", "dconv_mode", "dconv_depth", "dconv_comp",
	"dconv_init", "bottom_channels", "t_layers", "t_emb", "t_hidden_scale",
	"t_heads", "t_dropout", "t_max_positions", "t_norm_in", "t_norm_in_group",
	"t_group_norm", "t_norm_first", "t_norm_out", "t_max_period",
	"t_weight_decay", "t_lr", "t_layer_scale", "t_gelu", "t_weight_pos_embed",
	"t_sin_random_shift", "t_cape_mean_normalize", "t_cape_augment",
	"t_cape_glob_loc_scale", "t_sparse_self_attn", "t_sparse_cross_attn",
	"t_mask_type", "t_mask_random_seed", "t_sparse_attn_window",
	"t_global_window", "t_sparsity", "t_auto_sparsity", "t_cross_first",
	"rescale", "samplerate", "segment", "use_train_segment",
}

// argReader decodes the loosely typed keyword arguments of HTDemucs.__init__.
type argReader struct {
	args map[string]json.RawMessage
	err  error
}

func newArgReader(positional []json.RawMessage, keywords map[string]json.RawMessage) (*argReader, error) {
	if len(positional) > len(positionalArgs) {
		return nil, fmt.Errorf("model takes at most %d positional arguments, got %d", len(positionalArgs), len(positional))
	}
	r := &argReader{args: map[string]json.RawMessage{}}
	for i, raw := range positional {
		r.args[positionalArgs[i]] = raw
	}
	for name, raw := range keywords {
		r.args[name] = raw
	}
	return r, nil
}

func (r *argReader) fail(err error) {
	if r.err == nil {
		r.err = err
	}
}

func (r *argReader) raw(name string) (json.RawMessage, bool) {
	raw, ok := r.args[name]
	if !ok || string(raw) == "null" {
		return nil, false
	}
	return raw, true
}

func (r *argReader) number(name string, dst *float64) {
	raw, ok := r.raw(name)
	if !ok {
		return
	}
	var v float64
	if err := json.Unmarshal(raw, &v); err != nil {
		var b bool
		if json.Unmarshal(raw, &b) == nil {
			if b {
				*dst = 1
			} else {
				*dst = 0
			}
			return
		}
		r.fail(fmt.Errorf("argument %q is not a number: %s", name, raw))
		return
	}
	*dst = v
}

func (r *argReader) integer(name string, dst *int) {
	value := float64(*dst)
	r.number(name, &value)
	*dst = int(value)
}

func (r *argReader) boolean(name string, dst *bool) {
	raw, ok := r.raw(name)
	if !ok {
		return
	}
	var b bool
	if err := json.Unmarshal(raw, &b); err == nil {
		*dst = b
		return
	}
	var v float64
	if err := json.Unmarshal(raw, &v); err != nil {
		r.fail(fmt.Errorf("argument %q is not a boolean: %s", name, raw))
		return
	}
	*dst = v != 0
}

func (r *argReader) text(name string, dst *string) {
	raw, ok := r.raw(name)
	if !ok {
		return
	}
	var s string
	if err := json.Unmarshal(raw, &s); err != nil {
		r.fail(fmt.Errorf("argument %q is not a string: %s", name, raw))
		return
	}
	*dst = s
}

func (r *argReader) strings(name string, dst *[]string) {
	raw, ok := r.raw(name)
	if !ok {
		return
	}
	var v []string
	if err := json.Unmarshal(raw, &v); err != nil {
		r.fail(fmt.Errorf("argument %q is not a list of strings: %s", name, raw))
		return
	}
	*dst = v
}

func (r *argReader) integers(name string, dst *[]int) {
	raw, ok := r.raw(name)
	if !ok {
		return
	}
	var v []int
	if err := json.Unmarshal(raw, &v); err != nil {
		r.fail(fmt.Errorf("argument %q is not a list of integers: %s", name, raw))
		return
	}
	*dst = v
}

func (r *argReader) segment(name string, dst *rational) {
	raw, ok := r.raw(name)
	if !ok {
		return
	}
	text := strings.TrimSpace(string(raw))
	if strings.HasPrefix(text, "{") {
		var frac struct {
			Numerator   int64 `json:"numerator"`
			Denominator int64 `json:"denominator"`
		}
		if err := json.Unmarshal(raw, &frac); err != nil {
			r.fail(fmt.Errorf("argument %q is not a fraction: %s", name, raw))
			return
		}
		value, err := newRational(frac.Numerator, frac.Denominator)
		if err != nil {
			r.fail(fmt.Errorf("argument %q: %w", name, err))
			return
		}
		*dst = value
		return
	}
	value, err := parseDecimalRational(text)
	if err != nil {
		r.fail(fmt.Errorf("argument %q: %w", name, err))
		return
	}
	*dst = value
}

func parseConfig(positional []json.RawMessage, keywords map[string]json.RawMessage) (htConfig, error) {
	cfg := defaultConfig()
	r, err := newArgReader(positional, keywords)
	if err != nil {
		return cfg, err
	}
	r.strings("sources", &cfg.Sources)
	r.integer("audio_channels", &cfg.AudioChannels)
	r.integer("channels", &cfg.Channels)
	r.integer("channels_time", &cfg.ChannelsTime)
	r.number("growth", &cfg.Growth)
	r.integer("nfft", &cfg.NFFT)
	r.boolean("cac", &cfg.CaC)
	r.integer("depth", &cfg.Depth)
	r.boolean("rewrite", &cfg.Rewrite)
	r.integers("multi_freqs", &cfg.MultiFreqs)
	r.number("freq_emb", &cfg.FreqEmb)
	r.number("emb_scale", &cfg.EmbScale)
	r.integer("kernel_size", &cfg.KernelSize)
	r.integer("time_stride", &cfg.TimeStride)
	r.integer("stride", &cfg.Stride)
	r.integer("context", &cfg.Context)
	r.integer("context_enc", &cfg.ContextEnc)
	r.integer("norm_starts", &cfg.NormStarts)
	r.integer("norm_groups", &cfg.NormGroups)
	r.integer("dconv_mode", &cfg.DConvMode)
	r.integer("dconv_depth", &cfg.DConvDepth)
	r.number("dconv_comp", &cfg.DConvComp)
	r.integer("bottom_channels", &cfg.BottomChannels)
	r.integer("t_layers", &cfg.TLayers)
	r.text("t_emb", &cfg.TEmb)
	r.number("t_hidden_scale", &cfg.THiddenScale)
	r.integer("t_heads", &cfg.THeads)
	r.boolean("t_norm_in", &cfg.TNormIn)
	r.integer("t_norm_in_group", &cfg.TNormInGroup)
	r.integer("t_group_norm", &cfg.TGroupNorm)
	r.boolean("t_norm_first", &cfg.TNormFirst)
	r.integer("t_norm_out", &cfg.TNormOut)
	r.number("t_max_period", &cfg.TMaxPeriod)
	r.boolean("t_layer_scale", &cfg.TLayerScale)
	r.boolean("t_gelu", &cfg.TGelu)
	r.number("t_weight_pos_embed", &cfg.TWeightPosEmbed)
	r.integer("t_sin_random_shift", &cfg.TSinRandomShift)
	r.boolean("t_sparse_self_attn", &cfg.TSparseSelfAttn)
	r.boolean("t_sparse_cross_attn", &cfg.TSparseCrossAttn)
	r.boolean("t_auto_sparsity", &cfg.TAutoSparsity)
	r.boolean("t_cross_first", &cfg.TCrossFirst)
	r.integer("samplerate", &cfg.SampleRate)
	r.segment("segment", &cfg.Segment)
	r.boolean("use_train_segment", &cfg.UseTrainSegment)
	if r.err != nil {
		return cfg, r.err
	}
	return cfg, cfg.validate()
}

func (c *htConfig) validate() error {
	if len(c.Sources) == 0 {
		return fmt.Errorf("model has no sources")
	}
	if c.AudioChannels <= 0 || c.Channels <= 0 || c.Depth <= 0 {
		return fmt.Errorf("model has invalid channel or depth settings")
	}
	if c.SampleRate <= 0 {
		return fmt.Errorf("model has an invalid sample rate %d", c.SampleRate)
	}
	if c.Segment.num <= 0 {
		return fmt.Errorf("model has an invalid segment %v", c.Segment.float())
	}
	if !c.CaC {
		return fmt.Errorf("models without complex as channels are not supported")
	}
	if len(c.MultiFreqs) > 0 {
		return fmt.Errorf("models with multi_freqs are not supported")
	}
	if c.TLayers > 0 {
		if c.TEmb != "sin" {
			return fmt.Errorf("transformer embedding %q is not supported", c.TEmb)
		}
		if c.TSparseSelfAttn || c.TSparseCrossAttn || c.TAutoSparsity {
			return fmt.Errorf("models with sparse attention are not supported")
		}
		if c.TGroupNorm != 0 {
			return fmt.Errorf("models with t_group_norm are not supported")
		}
		if c.TSinRandomShift != 0 {
			return fmt.Errorf("models with a non zero t_sin_random_shift are not supported")
		}
	}
	if !isPowerOfTwo(c.NFFT) || c.NFFT < 16 {
		return fmt.Errorf("nfft %d must be a power of two of at least 16", c.NFFT)
	}
	return nil
}

// trainingLength is the number of samples the model was trained on.
func (c *htConfig) trainingLength() int { return c.Segment.samples(c.SampleRate) }
