package demucs

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// Model is a loaded Hybrid Transformer Demucs model, or a bag of models,
// ready to separate audio. Build one with Load, LoadReader or LoadFiles.
type Model struct {
	// Sources lists the source names, in the model's order.
	Sources []string
	// SampleRate is the sample rate the model works at.
	SampleRate int
	// AudioChannels is the number of channels the model takes.
	AudioChannels int

	members []*htModel
	weights [][]float32
}

// Segment returns the chunk length in samples the model was trained with;
// for a bag of models, the shortest of its members.
func (m *Model) Segment() int {
	segment := 0
	for i, member := range m.members {
		if i == 0 || member.segmentSamples < segment {
			segment = member.segmentSamples
		}
	}
	return segment
}

// Separation is the result of Model.Separate.
type Separation struct {
	// Sources lists the source names, in the model's order.
	Sources []string
	// Stems holds one entry per source, indexed [source][channel][sample].
	Stems [][][]float32
}

// Stem returns the channels of the named source, or nil if the model has no
// such source.
func (s *Separation) Stem(name string) [][]float32 {
	for i, src := range s.Sources {
		if src == name {
			return s.Stems[i]
		}
	}
	return nil
}

// Mono returns the channel average of the named source, or nil if the model
// has no such source.
func (s *Separation) Mono(name string) []float64 {
	stem := s.Stem(name)
	if stem == nil {
		return nil
	}
	out := make([]float64, len(stem[0]))
	for _, ch := range stem {
		for i, v := range ch {
			out[i] += float64(v)
		}
	}
	for i := range out {
		out[i] /= float64(len(stem))
	}
	return out
}

// Options controls a separation.
type Options struct {
	// Shifts averages that many passes over randomly time shifted copies of
	// the mix, up to half a second. Zero disables the trick.
	Shifts int
	// Seed drives the random shift offsets.
	Seed int64
	// NoSplit disables chunking: the whole mix is processed at once.
	NoSplit bool
	// Overlap is the overlap between chunks, in [0, 1).
	Overlap float64
	// Segment overrides the chunk length in seconds. Zero uses the model
	// segment. It may not exceed the model segment.
	Segment float64
	// TransitionPower shapes the cross-fade weight between chunks.
	TransitionPower float64
	// Workers is the number of chunks processed concurrently. It does not
	// change the result.
	Workers int
	// Progress, when set, is called as chunks complete, and once more at the
	// end with done equal to total.
	Progress func(done, total int)
	// Context, when set, aborts the separation when it is canceled.
	Context context.Context
}

// DefaultOptions returns the command line defaults of the reference
// implementation.
func DefaultOptions() *Options {
	return &Options{
		Shifts:          1,
		Overlap:         0.25,
		TransitionPower: 1,
		Seed:            42,
	}
}

// Separate separates mix, indexed [channel][sample] at the model sample rate,
// and returns the stems at the model sample rate. A nil opts means
// DefaultOptions().
func (m *Model) Separate(mix [][]float32, opts *Options) (*Separation, error) {
	return m.separate(mix, m.SampleRate, opts)
}

// SeparateAt separates mix recorded at the given sample rate, resampling the
// mix to the model sample rate first. The stems are at the model sample rate.
// At the model rate it equals Separate.
func (m *Model) SeparateAt(mix [][]float32, rate int, opts *Options) (*Separation, error) {
	return m.separate(mix, rate, opts)
}

func (m *Model) separate(mix [][]float32, rate int, opts *Options) (*Separation, error) {
	if opts == nil {
		opts = DefaultOptions()
	}
	if len(mix) == 0 {
		return nil, errors.New("the mix has no channels")
	}
	length := len(mix[0])
	for i, ch := range mix {
		if len(ch) != length {
			return nil, fmt.Errorf("channel %d has %d samples but channel 0 has %d",
				i, len(ch), length)
		}
	}
	if length == 0 {
		return nil, errors.New("the mix is empty")
	}
	if rate <= 0 {
		return nil, fmt.Errorf("invalid sample rate %d", rate)
	}
	if err := opts.validate(m); err != nil {
		return nil, err
	}
	// Channel matching, as demucs.audio.convert_audio_channels does.
	matched, err := matchChannels(mix, m.AudioChannels)
	if err != nil {
		return nil, err
	}
	mix = matched
	length = len(mix[0])
	if rate != m.SampleRate {
		mix = ResampleChannels(mix, rate, m.SampleRate)
		length = len(mix[0])
	}
	channels := len(mix)

	// Normalize by the mean and standard deviation of the channel average,
	// as demucs.api.Separator.separate_tensor does.
	ref := make([]float64, length)
	for _, ch := range mix {
		for i, v := range ch {
			ref[i] += float64(v)
		}
	}
	for i := range ref {
		ref[i] /= float64(channels)
	}
	refMean, refStd := meanStdUnbiasedF64(ref)
	gain := refStd + 1e-8
	norm := make([]float32, channels*length)
	for c, ch := range mix {
		for i, v := range ch {
			norm[c*length+i] = float32((float64(v) - refMean) / gain)
		}
	}

	st := &applyState{opts: opts, ctx: opts.Context}
	rng := newPyRandom(opts.Seed)
	plan, err := m.planSeparation(length, opts, rng)
	if err != nil {
		return nil, err
	}
	st.plan = plan
	if err := st.canceled(); err != nil {
		return nil, err
	}
	estimates, err := m.applyBag(norm, channels, length, st)
	if err != nil {
		return nil, err
	}
	st.finishProgress()

	sources := len(m.Sources)
	stems := make([][][]float32, sources)
	for s := 0; s < sources; s++ {
		stem := make([][]float32, channels)
		for c := 0; c < channels; c++ {
			ch := make([]float32, length)
			base := (s*channels + c) * length
			for i := range ch {
				ch[i] = float32(float64(estimates[base+i])*gain + refMean)
			}
			stem[c] = ch
		}
		stems[s] = stem
	}
	return &Separation{Sources: append([]string{}, m.Sources...), Stems: stems}, nil
}

func (o *Options) validate(m *Model) error {
	if o.Shifts < 0 {
		return fmt.Errorf("shifts must not be negative, got %d", o.Shifts)
	}
	if o.Overlap < 0 || o.Overlap >= 1 {
		return fmt.Errorf("overlap must be in [0, 1), got %g", o.Overlap)
	}
	if o.TransitionPower < 1 {
		return fmt.Errorf("transition power must be at least 1, got %g", o.TransitionPower)
	}
	if o.Segment < 0 {
		return fmt.Errorf("segment must not be negative, got %g", o.Segment)
	}
	if o.Segment > 0 {
		max := float64(m.Segment()) / float64(m.SampleRate)
		if o.Segment > max+1e-9 {
			return fmt.Errorf("segment of %g seconds exceeds the model segment of %g seconds",
				o.Segment, max)
		}
	}
	return nil
}

// matchChannels mirrors demucs.audio.convert_audio_channels: equal counts
// pass through, a mono model gets the channel average, a single channel is
// duplicated over the model channels, and extra channels are truncated.
func matchChannels(mix [][]float32, channels int) ([][]float32, error) {
	switch {
	case len(mix) == channels:
		return mix, nil
	case channels == 1:
		out := make([][]float32, 1)
		out[0] = make([]float32, len(mix[0]))
		for _, ch := range mix {
			for i, v := range ch {
				out[0][i] += v
			}
		}
		for i := range out[0] {
			out[0][i] /= float32(len(mix))
		}
		return out, nil
	case len(mix) == 1:
		out := make([][]float32, channels)
		for c := range out {
			out[c] = append([]float32{}, mix[0]...)
		}
		return out, nil
	case len(mix) > channels:
		return append([][]float32{}, mix[:channels]...), nil
	}
	return nil, fmt.Errorf("the mix has %d channels but the model takes %d, and the mix is not mono",
		len(mix), channels)
}

// Load reads a model file from the given path. Both the exported layout
// (metadata format "demucs-go/v1") and the hub layout (klass, args and
// kwargs) are supported.
func Load(path string) (*Model, error) {
	if path == "" {
		return nil, errors.New("empty model path")
	}
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("cannot read model file %s: %w", path, err)
	}
	defer file.Close()
	return LoadReader(file)
}

// LoadReader reads a model file from r, exactly as Load does from a path.
func LoadReader(r io.Reader) (*Model, error) {
	raw, err := io.ReadAll(r)
	if err != nil {
		return nil, fmt.Errorf("cannot read model file: %w", err)
	}
	parsed, err := parseSafetensors(raw)
	if err != nil {
		return nil, err
	}
	format, hasFormat := parsed.metadata["format"]
	if hasFormat {
		if format != "demucs-go/v1" {
			return nil, fmt.Errorf("unsupported model file format %q", format)
		}
		return loadExported(parsed)
	}
	if _, hasKlass := parsed.metadata["klass"]; hasKlass {
		return loadHubFile(parsed)
	}
	return nil, errors.New("unsupported model file: missing format or klass metadata")
}

// LoadFiles builds a bag of models, one hub layout file per member, with the
// given per model, per source bag weights. Nil weights mean a weight of one
// for every source.
func LoadFiles(paths []string, bagWeights [][]float32) (*Model, error) {
	if len(paths) == 0 {
		return nil, errors.New("the model file list is empty")
	}
	model := &Model{}
	for i, path := range paths {
		parsed, err := readModelFile(path)
		if err != nil {
			return nil, err
		}
		member, err := loadHubFile(parsed)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", path, err)
		}
		if i == 0 {
			model.Sources = member.Sources
			model.SampleRate = member.SampleRate
			model.AudioChannels = member.AudioChannels
		} else if err := checkBagMember(model, member, path); err != nil {
			return nil, err
		}
		model.members = append(model.members, member.members...)
	}
	if bagWeights == nil {
		model.weights = make([][]float32, len(paths))
		for i := range model.weights {
			w := make([]float32, len(model.Sources))
			for j := range w {
				w[j] = 1
			}
			model.weights[i] = w
		}
	} else {
		if len(bagWeights) != len(paths) {
			return nil, fmt.Errorf("got %d weight rows for %d models", len(bagWeights), len(paths))
		}
		for i, row := range bagWeights {
			if len(row) != len(model.Sources) {
				return nil, fmt.Errorf("bag weights for model %d cover %d sources, but the model has %d",
					i, len(row), len(model.Sources))
			}
			model.weights = append(model.weights, append([]float32{}, row...))
		}
	}
	return model, nil
}

func checkBagMember(model *Model, member *Model, path string) error {
	if strings.Join(member.Sources, "\x00") != strings.Join(model.Sources, "\x00") {
		return fmt.Errorf("%s: sources %v differ from %v", path, member.Sources, model.Sources)
	}
	if member.SampleRate != model.SampleRate {
		return fmt.Errorf("%s: sample rate %d differs from %d", path, member.SampleRate, model.SampleRate)
	}
	if member.AudioChannels != model.AudioChannels {
		return fmt.Errorf("%s: audio channels %d differ from %d", path, member.AudioChannels, model.AudioChannels)
	}
	return nil
}

func readModelFile(path string) (*safeFile, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("cannot read model file %s: %w", path, err)
	}
	parsed, err := parseSafetensors(raw)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return parsed, nil
}

// loadExported reads the exported layout: a demucs-go/v1 file holding a bag
// of models with per model tensor prefixes and per source bag weights.
func loadExported(parsed *safeFile) (*Model, error) {
	modelsRaw, ok := parsed.metadata["models"]
	if !ok {
		return nil, errors.New("model file has no models metadata")
	}
	var modelArgs []json.RawMessage
	if err := json.Unmarshal([]byte(modelsRaw), &modelArgs); err != nil {
		return nil, fmt.Errorf("invalid models metadata: %w", err)
	}
	if len(modelArgs) == 0 {
		return nil, errors.New("model file lists no models")
	}
	weights := make([][]float32, len(modelArgs))
	if weightsRaw, ok := parsed.metadata["weights"]; ok {
		var parsedWeights [][]float32
		if err := json.Unmarshal([]byte(weightsRaw), &parsedWeights); err != nil {
			return nil, fmt.Errorf("invalid weights metadata: %w", err)
		}
		if len(parsedWeights) != len(modelArgs) {
			return nil, fmt.Errorf("got %d weight rows for %d models", len(parsedWeights), len(modelArgs))
		}
		weights = parsedWeights
	}
	model := &Model{}
	for i, argsRaw := range modelArgs {
		args, kwargs, err := parseModelPackage(argsRaw)
		if err != nil {
			return nil, fmt.Errorf("model %d: %w", i, err)
		}
		cfg, err := parseConstructorArgs(args, kwargs)
		if err != nil {
			return nil, fmt.Errorf("model %d: %w", i, err)
		}
		member, err := buildHTModel(cfg, parsed, fmt.Sprintf("models.%d.", i))
		if err != nil {
			return nil, fmt.Errorf("model %d: %w", i, err)
		}
		if i == 0 {
			model.Sources = append([]string{}, cfg.Sources...)
			model.SampleRate = cfg.SampleRate
			model.AudioChannels = cfg.AudioChannels
		} else {
			if strings.Join(cfg.Sources, "\x00") != strings.Join(model.Sources, "\x00") {
				return nil, fmt.Errorf("model %d: sources %v differ from %v", i, cfg.Sources, model.Sources)
			}
			if cfg.SampleRate != model.SampleRate {
				return nil, fmt.Errorf("model %d: sample rate %d differs from %d", i, cfg.SampleRate, model.SampleRate)
			}
			if cfg.AudioChannels != model.AudioChannels {
				return nil, fmt.Errorf("model %d: audio channels %d differ from %d", i, cfg.AudioChannels, model.AudioChannels)
			}
		}
		model.members = append(model.members, member)
		if weights[i] == nil {
			w := make([]float32, len(model.Sources))
			for j := range w {
				w[j] = 1
			}
			weights[i] = w
		} else if len(weights[i]) != len(model.Sources) {
			return nil, fmt.Errorf("bag weights for model %d cover %d sources, but the model has %d",
				i, len(weights[i]), len(model.Sources))
		}
	}
	model.weights = weights
	return model, nil
}

// loadHubFile reads a hub layout file: a single model with klass, args and
// kwargs metadata and unprefixed tensors.
func loadHubFile(parsed *safeFile) (*Model, error) {
	if _, quantized := parsed.metadata["structure"]; quantized {
		return nil, errors.New("quantized model states (metadata key \"structure\") are not supported by this port")
	}
	klass, ok := parsed.metadata["klass"]
	if !ok {
		return nil, errors.New("model file has no klass metadata")
	}
	if !isHTDemucsClass(klass) {
		return nil, fmt.Errorf("unsupported model class %q", klass)
	}
	argsRaw, hasArgs := parsed.metadata["args"]
	kwargsRaw, hasKwargs := parsed.metadata["kwargs"]
	var args []json.RawMessage
	var kwargs map[string]json.RawMessage
	if hasArgs {
		if err := json.Unmarshal([]byte(argsRaw), &args); err != nil {
			return nil, fmt.Errorf("invalid args metadata: %w", err)
		}
	}
	if hasKwargs {
		if err := json.Unmarshal([]byte(kwargsRaw), &kwargs); err != nil {
			return nil, fmt.Errorf("invalid kwargs metadata: %w", err)
		}
	}
	cfg, err := parseConstructorArgs(args, kwargs)
	if err != nil {
		return nil, err
	}
	member, err := buildHTModel(cfg, parsed, "")
	if err != nil {
		return nil, err
	}
	model := &Model{
		Sources:       append([]string{}, cfg.Sources...),
		SampleRate:    cfg.SampleRate,
		AudioChannels: cfg.AudioChannels,
		members:       []*htModel{member},
	}
	w := make([]float32, len(model.Sources))
	for i := range w {
		w[i] = 1
	}
	model.weights = [][]float32{w}
	return model, nil
}

// Backend names the compiled matrix-product backend.
func Backend() string {
	return "go-float64"
}

// DefaultCacheDir returns the download cache directory used for pretrained
// models, following the torch.hub convention.
func DefaultCacheDir() string {
	if home := os.Getenv("TORCH_HOME"); home != "" {
		return filepath.Join(home, "hub")
	}
	if base := os.Getenv("XDG_CACHE_HOME"); base != "" {
		return filepath.Join(base, "torch", "hub")
	}
	home, err := os.UserHomeDir()
	if err == nil && home != "" {
		return filepath.Join(home, ".cache", "torch", "hub")
	}
	return filepath.Join(".cache", "torch", "hub")
}
