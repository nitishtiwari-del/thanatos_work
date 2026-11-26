package demucs

import (
	"encoding/json"
	"fmt"
	"math/big"
	"strings"
)

// modelConfig holds the constructor arguments of one HTDemucs model, following
// HTDemucs.__init__ from the Python package, including its defaults.
type modelConfig struct {
	Sources        []string
	AudioChannels  int
	Channels       int
	ChannelsTime   int
	Growth         float64
	NFFT           int
	WienerIters    int
	CAC            bool
	Depth          int
	Rewrite        bool
	FreqEmb        float64
	EmbScale       float64
	KernelSize     int
	TimeStride     int
	Stride         int
	Context        int
	ContextEnc     int
	NormStarts     int
	NormGroups     int
	DconvMode      int
	DconvDepth     int
	DconvComp      int
	BottomChannels int

	// Transformer.
	TLayers         int
	TEmb            string
	THiddenScale    float64
	THeads          int
	TNormIn         bool
	TNormInGroup    bool
	TGroupNorm      bool
	TNormFirst      bool
	TNormOut        bool
	TMaxPeriod      float64
	TLayerScale     bool
	TGelu           bool
	TWeightPosEmbed float64
	TSinRandomShift int
	TCrossFirst     bool

	SampleRate      int
	Segment         *big.Rat // exact segment length in seconds
	UseTrainSegment bool
}

func defaultConfig() *modelConfig {
	return &modelConfig{
		AudioChannels:   2,
		Channels:        48,
		ChannelsTime:    0,
		Growth:          2,
		NFFT:            4096,
		WienerIters:     0,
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
		NormStarts:      4,
		NormGroups:      4,
		DconvMode:       1,
		DconvDepth:      2,
		DconvComp:       8,
		BottomChannels:  0,
		TLayers:         5,
		TEmb:            "sin",
		THiddenScale:    4.0,
		THeads:          8,
		TNormIn:         true,
		TNormInGroup:    false,
		TGroupNorm:      false,
		TNormFirst:      true,
		TNormOut:        true,
		TMaxPeriod:      10000.0,
		TLayerScale:     true,
		TGelu:           true,
		TWeightPosEmbed: 1.0,
		TSinRandomShift: 0,
		TCrossFirst:     false,
		SampleRate:      44100,
		Segment:         big.NewRat(10, 1),
		UseTrainSegment: true,
	}
}

// argAppliers maps the HTDemucs.__init__ parameter names to the code applying
// them to a modelConfig. The order of this slice is the order of the
// positional parameters in the Python signature.
var argAppliers = []struct {
	name  string
	apply func(cfg *modelConfig, raw json.RawMessage) error
}{
	{"sources", func(cfg *modelConfig, raw json.RawMessage) error { return decodeSources(&cfg.Sources, raw) }},
	{"audio_channels", func(cfg *modelConfig, raw json.RawMessage) error { return decodeInt(&cfg.AudioChannels, raw) }},
	{"channels", func(cfg *modelConfig, raw json.RawMessage) error { return decodeInt(&cfg.Channels, raw) }},
	{"channels_time", func(cfg *modelConfig, raw json.RawMessage) error { return decodeInt(&cfg.ChannelsTime, raw) }},
	{"growth", func(cfg *modelConfig, raw json.RawMessage) error { return decodeFloat(&cfg.Growth, raw) }},
	{"nfft", func(cfg *modelConfig, raw json.RawMessage) error { return decodeInt(&cfg.NFFT, raw) }},
	{"wiener_iters", func(cfg *modelConfig, raw json.RawMessage) error { return decodeInt(&cfg.WienerIters, raw) }},
	{"end_iters", func(cfg *modelConfig, raw json.RawMessage) error {
		var v int
		if err := decodeInt(&v, raw); err != nil {
			return err
		}
		if v != cfg.WienerIters {
			return fmt.Errorf("end_iters (%d) differs from wiener_iters (%d)", v, cfg.WienerIters)
		}
		return nil
	}},
	{"wiener_residual", func(cfg *modelConfig, raw json.RawMessage) error { var v bool; return decodeBool(&v, raw) }},
	{"cac", func(cfg *modelConfig, raw json.RawMessage) error { return decodeBool(&cfg.CAC, raw) }},
	{"depth", func(cfg *modelConfig, raw json.RawMessage) error { return decodeInt(&cfg.Depth, raw) }},
	{"rewrite", func(cfg *modelConfig, raw json.RawMessage) error { return decodeBool(&cfg.Rewrite, raw) }},
	{"multi_freqs", func(cfg *modelConfig, raw json.RawMessage) error {
		var v []float64
		if err := json.Unmarshal(raw, &v); err != nil {
			return fmt.Errorf("multi_freqs is not supported by this port")
		}
		if len(v) > 0 {
			return fmt.Errorf("multi_freqs is not supported by this port")
		}
		return nil
	}},
	{"multi_freqs_depth", func(cfg *modelConfig, raw json.RawMessage) error { var v int; return decodeInt(&v, raw) }},
	{"freq_emb", func(cfg *modelConfig, raw json.RawMessage) error { return decodeFloat(&cfg.FreqEmb, raw) }},
	{"emb_scale", func(cfg *modelConfig, raw json.RawMessage) error { return decodeFloat(&cfg.EmbScale, raw) }},
	{"emb_smooth", func(cfg *modelConfig, raw json.RawMessage) error { var v bool; return decodeBool(&v, raw) }},
	{"kernel_size", func(cfg *modelConfig, raw json.RawMessage) error { return decodeInt(&cfg.KernelSize, raw) }},
	{"time_stride", func(cfg *modelConfig, raw json.RawMessage) error { return decodeInt(&cfg.TimeStride, raw) }},
	{"stride", func(cfg *modelConfig, raw json.RawMessage) error { return decodeInt(&cfg.Stride, raw) }},
	{"context", func(cfg *modelConfig, raw json.RawMessage) error { return decodeInt(&cfg.Context, raw) }},
	{"context_enc", func(cfg *modelConfig, raw json.RawMessage) error { return decodeInt(&cfg.ContextEnc, raw) }},
	{"norm_starts", func(cfg *modelConfig, raw json.RawMessage) error { return decodeInt(&cfg.NormStarts, raw) }},
	{"norm_groups", func(cfg *modelConfig, raw json.RawMessage) error { return decodeInt(&cfg.NormGroups, raw) }},
	{"dconv_mode", func(cfg *modelConfig, raw json.RawMessage) error { return decodeInt(&cfg.DconvMode, raw) }},
	{"dconv_depth", func(cfg *modelConfig, raw json.RawMessage) error { return decodeInt(&cfg.DconvDepth, raw) }},
	{"dconv_comp", func(cfg *modelConfig, raw json.RawMessage) error { return decodeInt(&cfg.DconvComp, raw) }},
	{"dconv_attn", func(cfg *modelConfig, raw json.RawMessage) error {
		var v bool
		if err := decodeBool(&v, raw); err != nil {
			return err
		}
		if v {
			return fmt.Errorf("dconv_attn is not supported by this port")
		}
		return nil
	}},
	{"dconv_lstm", func(cfg *modelConfig, raw json.RawMessage) error {
		var v bool
		if err := decodeBool(&v, raw); err != nil {
			return err
		}
		if v {
			return fmt.Errorf("dconv_lstm is not supported by this port")
		}
		return nil
	}},
	{"dconv_init", func(cfg *modelConfig, raw json.RawMessage) error { var v float64; return decodeFloat(&v, raw) }},
	{"bottom_channels", func(cfg *modelConfig, raw json.RawMessage) error { return decodeInt(&cfg.BottomChannels, raw) }},
	{"t_layers", func(cfg *modelConfig, raw json.RawMessage) error { return decodeInt(&cfg.TLayers, raw) }},
	{"t_emb", func(cfg *modelConfig, raw json.RawMessage) error { return decodeString(&cfg.TEmb, raw) }},
	{"t_hidden_scale", func(cfg *modelConfig, raw json.RawMessage) error { return decodeFloat(&cfg.THiddenScale, raw) }},
	{"t_heads", func(cfg *modelConfig, raw json.RawMessage) error { return decodeInt(&cfg.THeads, raw) }},
	{"t_dropout", func(cfg *modelConfig, raw json.RawMessage) error { var v float64; return decodeFloat(&v, raw) }},
	{"t_max_positions", func(cfg *modelConfig, raw json.RawMessage) error { var v int; return decodeInt(&v, raw) }},
	{"t_norm_in", func(cfg *modelConfig, raw json.RawMessage) error { return decodeBool(&cfg.TNormIn, raw) }},
	{"t_norm_in_group", func(cfg *modelConfig, raw json.RawMessage) error { return decodeBool(&cfg.TNormInGroup, raw) }},
	{"t_group_norm", func(cfg *modelConfig, raw json.RawMessage) error { return decodeBool(&cfg.TGroupNorm, raw) }},
	{"t_norm_first", func(cfg *modelConfig, raw json.RawMessage) error { return decodeBool(&cfg.TNormFirst, raw) }},
	{"t_norm_out", func(cfg *modelConfig, raw json.RawMessage) error { return decodeBool(&cfg.TNormOut, raw) }},
	{"t_max_period", func(cfg *modelConfig, raw json.RawMessage) error { return decodeFloat(&cfg.TMaxPeriod, raw) }},
	{"t_weight_decay", func(cfg *modelConfig, raw json.RawMessage) error { var v float64; return decodeFloat(&v, raw) }},
	{"t_lr", func(cfg *modelConfig, raw json.RawMessage) error { var v float64; return decodeFloat(&v, raw) }},
	{"t_layer_scale", func(cfg *modelConfig, raw json.RawMessage) error { return decodeBool(&cfg.TLayerScale, raw) }},
	{"t_gelu", func(cfg *modelConfig, raw json.RawMessage) error { return decodeBool(&cfg.TGelu, raw) }},
	{"t_weight_pos_embed", func(cfg *modelConfig, raw json.RawMessage) error { return decodeFloat(&cfg.TWeightPosEmbed, raw) }},
	{"t_sin_random_shift", func(cfg *modelConfig, raw json.RawMessage) error { return decodeInt(&cfg.TSinRandomShift, raw) }},
	{"t_cape_mean_normalize", func(cfg *modelConfig, raw json.RawMessage) error { var v bool; return decodeBool(&v, raw) }},
	{"t_cape_augment", func(cfg *modelConfig, raw json.RawMessage) error { var v bool; return decodeBool(&v, raw) }},
	{"t_cape_glob_loc_scale", func(cfg *modelConfig, raw json.RawMessage) error { var v []float64; return json.Unmarshal(raw, &v) }},
	{"t_sparse_self_attn", func(cfg *modelConfig, raw json.RawMessage) error {
		var v bool
		if err := decodeBool(&v, raw); err != nil {
			return err
		}
		if v {
			return fmt.Errorf("sparse self attention (t_sparse_self_attn) is not supported by this port")
		}
		return nil
	}},
	{"t_sparse_cross_attn", func(cfg *modelConfig, raw json.RawMessage) error {
		var v bool
		if err := decodeBool(&v, raw); err != nil {
			return err
		}
		if v {
			return fmt.Errorf("sparse cross attention (t_sparse_cross_attn) is not supported by this port")
		}
		return nil
	}},
	{"t_mask_type", func(cfg *modelConfig, raw json.RawMessage) error { var v string; return decodeString(&v, raw) }},
	{"t_mask_random_seed", func(cfg *modelConfig, raw json.RawMessage) error { var v int; return decodeInt(&v, raw) }},
	{"t_sparse_attn_window", func(cfg *modelConfig, raw json.RawMessage) error { var v int; return decodeInt(&v, raw) }},
	{"t_global_window", func(cfg *modelConfig, raw json.RawMessage) error { var v int; return decodeInt(&v, raw) }},
	{"t_sparsity", func(cfg *modelConfig, raw json.RawMessage) error { var v float64; return decodeFloat(&v, raw) }},
	{"t_auto_sparsity", func(cfg *modelConfig, raw json.RawMessage) error { var v bool; return decodeBool(&v, raw) }},
	{"t_cross_first", func(cfg *modelConfig, raw json.RawMessage) error { return decodeBool(&cfg.TCrossFirst, raw) }},
	{"rescale", func(cfg *modelConfig, raw json.RawMessage) error { var v float64; return decodeFloat(&v, raw) }},
	{"samplerate", func(cfg *modelConfig, raw json.RawMessage) error { return decodeInt(&cfg.SampleRate, raw) }},
	{"segment", func(cfg *modelConfig, raw json.RawMessage) error {
		r, err := decodeRat(raw)
		if err != nil {
			return fmt.Errorf("segment: %w", err)
		}
		cfg.Segment = r
		return nil
	}},
	{"use_train_segment", func(cfg *modelConfig, raw json.RawMessage) error { return decodeBool(&cfg.UseTrainSegment, raw) }},
}

var argIndex = func() map[string]int {
	m := map[string]int{}
	for i, a := range argAppliers {
		m[a.name] = i
	}
	return m
}()

// parseConstructorArgs merges positional args and kwargs for HTDemucs.__init__
// into a modelConfig.
func parseConstructorArgs(args []json.RawMessage, kwargs map[string]json.RawMessage) (*modelConfig, error) {
	cfg := defaultConfig()
	if len(args) > len(argAppliers) {
		return nil, fmt.Errorf("too many positional arguments (%d), HTDemucs.__init__ takes at most %d",
			len(args), len(argAppliers))
	}
	seen := map[string]bool{}
	for i, raw := range args {
		a := argAppliers[i]
		if err := a.apply(cfg, raw); err != nil {
			return nil, fmt.Errorf("argument %d (%s): %w", i, a.name, err)
		}
		seen[a.name] = true
	}
	for name, raw := range kwargs {
		idx, ok := argIndex[name]
		if !ok {
			// demucs itself drops unknown parameters when loading a model
			// package; do the same rather than failing.
			continue
		}
		if seen[name] {
			return nil, fmt.Errorf("argument %q given twice", name)
		}
		if err := argAppliers[idx].apply(cfg, raw); err != nil {
			return nil, fmt.Errorf("argument %q: %w", name, err)
		}
		seen[name] = true
	}
	if len(cfg.Sources) == 0 {
		return nil, fmt.Errorf("missing model argument: sources")
	}
	if err := cfg.validate(); err != nil {
		return nil, err
	}
	return cfg, nil
}

func (c *modelConfig) validate() error {
	if !c.CAC {
		return fmt.Errorf("this port only supports cac=true models")
	}
	if c.NFFT < 16 || c.NFFT&(c.NFFT-1) != 0 {
		return fmt.Errorf("nfft %d is not a power of two of at least 16", c.NFFT)
	}
	if c.TEmb != "sin" {
		return fmt.Errorf("transformer embedding %q is not supported by this port (only %q)",
			c.TEmb, "sin")
	}
	if c.TGroupNorm {
		return fmt.Errorf("t_group_norm is not supported by this port")
	}
	if c.TSinRandomShift != 0 {
		return fmt.Errorf("t_sin_random_shift %d is not supported by this port", c.TSinRandomShift)
	}
	if c.Depth < 1 {
		return fmt.Errorf("depth must be at least 1")
	}
	if c.SampleRate <= 0 {
		return fmt.Errorf("samplerate must be positive")
	}
	if c.Segment == nil || c.Segment.Sign() <= 0 {
		return fmt.Errorf("segment must be positive")
	}
	return nil
}

// segmentSamples is the chunk length in samples, i.e. segment * samplerate,
// computed exactly as the Python implementation does with rational arithmetic.
func (c *modelConfig) segmentSamples() int {
	num := new(big.Int).Mul(c.Segment.Num(), big.NewInt(int64(c.SampleRate)))
	return int(new(big.Int).Quo(num, c.Segment.Denom()).Int64())
}

func (c *modelConfig) segmentSecondsFloat() float64 {
	f, _ := c.Segment.Float64()
	return f
}

func decodeSources(dst *[]string, raw json.RawMessage) error {
	var v []string
	if err := json.Unmarshal(raw, &v); err != nil {
		return err
	}
	if len(v) == 0 {
		return fmt.Errorf("sources must not be empty")
	}
	for i, s := range v {
		if s == "" {
			return fmt.Errorf("source %d has an empty name", i)
		}
	}
	*dst = v
	return nil
}

func decodeInt(dst *int, raw json.RawMessage) error {
	var v int
	if err := json.Unmarshal(raw, &v); err != nil {
		var f float64
		if err2 := json.Unmarshal(raw, &f); err2 == nil {
			*dst = int(f)
			return nil
		}
		return err
	}
	*dst = v
	return nil
}

func decodeFloat(dst *float64, raw json.RawMessage) error {
	var v float64
	if err := json.Unmarshal(raw, &v); err != nil {
		return err
	}
	*dst = v
	return nil
}

func decodeBool(dst *bool, raw json.RawMessage) error {
	var v bool
	if err := json.Unmarshal(raw, &v); err != nil {
		// Some JSON encoders write 0/1 for booleans.
		var i int
		if err2 := json.Unmarshal(raw, &i); err2 == nil {
			*dst = i != 0
			return nil
		}
		return err
	}
	*dst = v
	return nil
}

func decodeString(dst *string, raw json.RawMessage) error {
	var v string
	if err := json.Unmarshal(raw, &v); err != nil {
		return err
	}
	*dst = v
	return nil
}

// decodeRat reads a number or a {numerator, denominator} fraction object, as
// serialized for fractions.Fraction values.
func decodeRat(raw json.RawMessage) (*big.Rat, error) {
	var obj map[string]json.RawMessage
	if err := json.Unmarshal(raw, &obj); err == nil {
		numRaw, okNum := obj["numerator"]
		denRaw, okDen := obj["denominator"]
		if !okNum || !okDen {
			return nil, fmt.Errorf("fraction object requires numerator and denominator")
		}
		var num, den int64
		if err := json.Unmarshal(numRaw, &num); err != nil {
			return nil, err
		}
		if err := json.Unmarshal(denRaw, &den); err != nil {
			return nil, err
		}
		if den == 0 {
			return nil, fmt.Errorf("fraction with zero denominator")
		}
		return big.NewRat(num, den), nil
	}
	var i int64
	if err := json.Unmarshal(raw, &i); err == nil {
		return new(big.Rat).SetInt64(i), nil
	}
	var f float64
	if err := json.Unmarshal(raw, &f); err != nil {
		return nil, fmt.Errorf("invalid number value")
	}
	return new(big.Rat).SetFloat64(f), nil
}

// parseModelPackage reads the constructor arguments of one model from a JSON
// value: either a flat object of keyword arguments, or an object with "args"
// and "kwargs" entries as stored by demucs.states.serialize_model.
func parseModelPackage(raw json.RawMessage) ([]json.RawMessage, map[string]json.RawMessage, error) {
	var obj map[string]json.RawMessage
	if err := json.Unmarshal(raw, &obj); err != nil {
		return nil, nil, fmt.Errorf("model arguments must be a JSON object: %w", err)
	}
	argsRaw, hasArgs := obj["args"]
	kwargsRaw, hasKwargs := obj["kwargs"]
	if hasArgs || hasKwargs {
		var args []json.RawMessage
		if hasArgs {
			if err := json.Unmarshal(argsRaw, &args); err != nil {
				return nil, nil, fmt.Errorf("invalid args: %w", err)
			}
		}
		var kwargs map[string]json.RawMessage
		if hasKwargs {
			if err := json.Unmarshal(kwargsRaw, &kwargs); err != nil {
				return nil, nil, fmt.Errorf("invalid kwargs: %w", err)
			}
		}
		return args, kwargs, nil
	}
	kwargs := map[string]json.RawMessage{}
	for k, v := range obj {
		kwargs[k] = v
	}
	return nil, kwargs, nil
}

// isHTDemucsClass checks the dotted class path reported by a model package.
func isHTDemucsClass(klass string) bool {
	return strings.HasSuffix(klass, ".HTDemucs")
}
