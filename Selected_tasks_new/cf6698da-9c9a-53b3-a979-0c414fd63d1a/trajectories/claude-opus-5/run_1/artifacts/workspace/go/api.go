// Package demucs runs Hybrid Transformer Demucs (Demucs v4) music source
// separation. It is a port of the inference half of the `demucs` package in
// the root of this repository and depends on the Go standard library only.
package demucs

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// exportedFormat is the format string of model files written for this port.
const exportedFormat = "demucs-go/v1"

// Model is a Hybrid Transformer Demucs model, possibly a bag of models whose
// estimates are averaged.
type Model struct {
	// Sources are the names of the stems the model separates, in order.
	Sources []string
	// SampleRate is the sample rate the model works at.
	SampleRate int
	// AudioChannels is the number of channels the model expects.
	AudioChannels int

	members []*htdemucs
	weights [][]float32
}

// Options controls a separation. The zero value runs a single pass without the
// shift trick; use DefaultOptions for the defaults of demucs.separate.
type Options struct {
	// Shifts averages the estimates over that many randomly shifted copies
	// of the mix.
	Shifts int
	// Seed seeds the random shifts.
	Seed int64
	// NoSplit disables chunking, which requires a mix that is not longer
	// than the model segment.
	NoSplit bool
	// Overlap is the fraction of a chunk shared with the next one.
	Overlap float64
	// Segment overrides the chunk length, in seconds. It may not exceed the
	// segment the model was trained for.
	Segment float64
	// TransitionPower shapes the cross fade between chunks.
	TransitionPower float64
	// Workers is the number of chunks separated concurrently.
	Workers int
	// Progress, when set, is called every time a chunk completes.
	Progress func(done, total int)
	// Context, when set, aborts the separation when it is cancelled.
	Context context.Context
}

// DefaultOptions returns the defaults of the demucs.separate command line.
func DefaultOptions() *Options {
	return &Options{Shifts: 1, Overlap: 0.25, TransitionPower: 1}
}

// Separation holds the stems estimated for a mix.
type Separation struct {
	// Sources are the stem names, in the order of the model.
	Sources []string
	// Stems are the separated signals, indexed by source, channel and
	// sample.
	Stems [][][]float32
}

// Stem returns the separated signal of the named source, or nil when the model
// does not have it.
func (s *Separation) Stem(name string) [][]float32 {
	for i, source := range s.Sources {
		if source == name {
			return s.Stems[i]
		}
	}
	return nil
}

// Mono returns the channel average of the named source, or nil when the model
// does not have it.
func (s *Separation) Mono(name string) []float64 {
	stem := s.Stem(name)
	if stem == nil {
		return nil
	}
	length := len(stem[0])
	out := make([]float64, length)
	for _, channel := range stem {
		for i, v := range channel {
			out[i] += float64(v)
		}
	}
	scale := 1 / float64(len(stem))
	for i := range out {
		out[i] *= scale
	}
	return out
}

// Load reads a model from a safetensors file.
func Load(path string) (*Model, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	model, err := LoadReader(file)
	if err != nil {
		return nil, fmt.Errorf("loading %s: %w", path, err)
	}
	return model, nil
}

// LoadReader reads a model from a safetensors stream.
func LoadReader(r io.Reader) (*Model, error) {
	file, err := readSafeTensors(r)
	if err != nil {
		return nil, err
	}
	return modelFromFile(file)
}

// LoadFiles builds a model from one file per bag member. A nil bagWeights
// weighs every source of every member with one.
func LoadFiles(paths []string, bagWeights [][]float32) (*Model, error) {
	if len(paths) == 0 {
		return nil, fmt.Errorf("demucs: no model file given")
	}
	if bagWeights != nil && len(bagWeights) != len(paths) {
		return nil, fmt.Errorf("demucs: got %d weight rows for %d models", len(bagWeights), len(paths))
	}
	model := &Model{}
	for i, path := range paths {
		member, err := Load(path)
		if err != nil {
			return nil, err
		}
		if len(member.members) != 1 {
			return nil, fmt.Errorf("demucs: %s holds a bag of models, which cannot be bagged again", path)
		}
		if err := model.add(member.members[0]); err != nil {
			return nil, fmt.Errorf("demucs: %s: %w", path, err)
		}
		var weights []float32
		if bagWeights == nil {
			weights = onesWeights(len(model.Sources))
		} else {
			weights = bagWeights[i]
		}
		model.weights = append(model.weights, weights)
	}
	if err := model.checkWeights(); err != nil {
		return nil, err
	}
	return model, nil
}

func onesWeights(n int) []float32 {
	w := make([]float32, n)
	for i := range w {
		w[i] = 1
	}
	return w
}

func (m *Model) add(member *htdemucs) error {
	if len(m.members) == 0 {
		m.Sources = member.cfg.Sources
		m.SampleRate = member.cfg.SampleRate
		m.AudioChannels = member.cfg.AudioChannels
	} else {
		if !slices.Equal(member.cfg.Sources, m.Sources) {
			return fmt.Errorf("model has sources %v, expected %v", member.cfg.Sources, m.Sources)
		}
		if member.cfg.SampleRate != m.SampleRate {
			return fmt.Errorf("model has sample rate %d, expected %d", member.cfg.SampleRate, m.SampleRate)
		}
		if member.cfg.AudioChannels != m.AudioChannels {
			return fmt.Errorf("model has %d channels, expected %d", member.cfg.AudioChannels, m.AudioChannels)
		}
	}
	m.members = append(m.members, member)
	return nil
}

func (m *Model) checkWeights() error {
	if len(m.weights) != len(m.members) {
		return fmt.Errorf("demucs: got %d weight rows for %d models", len(m.weights), len(m.members))
	}
	for i, row := range m.weights {
		if len(row) != len(m.Sources) {
			return fmt.Errorf("demucs: weight row %d has %d entries for %d sources", i, len(row), len(m.Sources))
		}
	}
	return nil
}

// Segment returns the chunk length in samples, the shortest one for a bag.
func (m *Model) Segment() int {
	segment := 0
	for _, member := range m.members {
		length := member.cfg.trainingLength()
		if segment == 0 || length < segment {
			segment = length
		}
	}
	return segment
}

// segmentSeconds returns the chunk length in seconds, the shortest one for a
// bag.
func (m *Model) segmentSeconds() float64 {
	segment := 0.0
	for _, member := range m.members {
		seconds := member.cfg.Segment.float()
		if segment == 0 || seconds < segment {
			segment = seconds
		}
	}
	return segment
}

// modelFromFile builds a model from a parsed safetensors file, accepting both
// the layout exported for this port and the layout of a converted hub package.
func modelFromFile(file *safeTensors) (*Model, error) {
	if _, ok := file.metadata["structure"]; ok {
		return nil, fmt.Errorf("demucs: quantized models are not supported")
	}
	model := &Model{}
	if format, ok := file.metadata["format"]; ok {
		if format != exportedFormat {
			return nil, fmt.Errorf("demucs: unknown model format %q", format)
		}
		var configs []json.RawMessage
		if err := json.Unmarshal([]byte(file.metadata["models"]), &configs); err != nil {
			return nil, fmt.Errorf("demucs: parsing the model list: %w", err)
		}
		if len(configs) == 0 {
			return nil, fmt.Errorf("demucs: the model file holds no model")
		}
		var weights [][]float32
		if raw, ok := file.metadata["weights"]; ok && raw != "" {
			if err := json.Unmarshal([]byte(raw), &weights); err != nil {
				return nil, fmt.Errorf("demucs: parsing the bag weights: %w", err)
			}
		}
		for i, raw := range configs {
			var keywords map[string]json.RawMessage
			if err := json.Unmarshal(raw, &keywords); err != nil {
				return nil, fmt.Errorf("demucs: parsing the arguments of model %d: %w", i, err)
			}
			member, err := buildMember(file, fmt.Sprintf("models.%d.", i), nil, keywords)
			if err != nil {
				return nil, err
			}
			if err := model.add(member); err != nil {
				return nil, err
			}
			if weights == nil {
				model.weights = append(model.weights, onesWeights(len(model.Sources)))
			} else if i < len(weights) {
				model.weights = append(model.weights, weights[i])
			}
		}
		if err := model.checkWeights(); err != nil {
			return nil, err
		}
		return model, nil
	}

	klass, ok := file.metadata["klass"]
	if !ok {
		return nil, fmt.Errorf("demucs: the model file has no format or class metadata")
	}
	if !strings.HasSuffix(klass, ".HTDemucs") && klass != "HTDemucs" {
		return nil, fmt.Errorf("demucs: unsupported model class %q", klass)
	}
	var positional []json.RawMessage
	if raw, ok := file.metadata["args"]; ok && raw != "" {
		if err := json.Unmarshal([]byte(raw), &positional); err != nil {
			return nil, fmt.Errorf("demucs: parsing the model arguments: %w", err)
		}
	}
	var keywords map[string]json.RawMessage
	if raw, ok := file.metadata["kwargs"]; ok && raw != "" {
		if err := json.Unmarshal([]byte(raw), &keywords); err != nil {
			return nil, fmt.Errorf("demucs: parsing the model keyword arguments: %w", err)
		}
	}
	member, err := buildMember(file, "", positional, keywords)
	if err != nil {
		return nil, err
	}
	if err := model.add(member); err != nil {
		return nil, err
	}
	model.weights = append(model.weights, onesWeights(len(model.Sources)))
	return model, nil
}

func buildMember(file *safeTensors, prefix string, positional []json.RawMessage, keywords map[string]json.RawMessage) (*htdemucs, error) {
	cfg, err := parseConfig(positional, keywords)
	if err != nil {
		return nil, fmt.Errorf("demucs: %w", err)
	}
	return buildModel(cfg, &loader{file: file, prefix: prefix})
}

// Backend returns the name of the compiled matrix product backend.
func Backend() string { return "go" }

// DefaultCacheDir returns the directory pretrained models are downloaded to.
func DefaultCacheDir() string {
	dir, err := os.UserCacheDir()
	if err != nil {
		return filepath.Join(".", ".demucs")
	}
	return filepath.Join(dir, "demucs-go")
}
