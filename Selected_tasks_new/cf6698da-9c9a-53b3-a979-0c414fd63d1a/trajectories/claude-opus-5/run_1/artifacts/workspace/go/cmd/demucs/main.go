// Command demucs separates the sources of WAV files with Hybrid Transformer
// Demucs.
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	demucs "github.com/kurz-infrastructure/demucs/go"
)

const usage = "usage: demucs [-n htdemucs | -m model.safetensors] [flags] input.wav..."

type config struct {
	name     string
	model    string
	out      string
	shifts   int
	overlap  float64
	segment  float64
	seed     int64
	jobs     int
	int16PCM bool
	stems    string
	cache    string
	quiet    bool
}

func main() {
	os.Exit(run(os.Args[1:], os.Stderr))
}

func run(args []string, stderr *os.File) int {
	cfg := &config{}
	flags := flag.NewFlagSet("demucs", flag.ContinueOnError)
	flags.SetOutput(stderr)
	flags.Usage = func() {
		fmt.Fprintln(stderr, usage)
		flags.PrintDefaults()
	}
	flags.StringVar(&cfg.name, "n", "htdemucs", "pretrained model name to fetch")
	flags.StringVar(&cfg.model, "m", "", "path to a model file")
	flags.StringVar(&cfg.out, "o", "separated", "output directory")
	flags.IntVar(&cfg.shifts, "shifts", 1, "number of random shifts")
	flags.Float64Var(&cfg.overlap, "overlap", 0.25, "overlap between chunks")
	flags.Float64Var(&cfg.segment, "segment", 0, "chunk length in seconds")
	flags.Int64Var(&cfg.seed, "seed", 0, "seed of the random shifts")
	flags.IntVar(&cfg.jobs, "j", 1, "number of chunks separated concurrently")
	flags.BoolVar(&cfg.int16PCM, "int16", false, "write 16 bit PCM instead of 32 bit float")
	flags.StringVar(&cfg.stems, "stems", "", "comma separated subset of stems to write")
	flags.StringVar(&cfg.cache, "cache", demucs.DefaultCacheDir(), "model download cache")
	flags.BoolVar(&cfg.quiet, "q", false, "silence progress output")
	if err := flags.Parse(args); err != nil {
		return 2
	}
	tracks := flags.Args()
	if len(tracks) == 0 {
		fmt.Fprintln(stderr, usage)
		return 2
	}
	if err := separateTracks(cfg, tracks, stderr); err != nil {
		fmt.Fprintln(stderr, "demucs:", err)
		return 1
	}
	return 0
}

func separateTracks(cfg *config, tracks []string, stderr *os.File) error {
	path := cfg.model
	if path == "" {
		fetched, err := fetchModel(cfg.name, cfg.cache)
		if err != nil {
			return err
		}
		path = fetched
	}
	model, err := demucs.Load(path)
	if err != nil {
		return err
	}
	wanted, err := selectedStems(model.Sources, cfg.stems)
	if err != nil {
		return err
	}

	for _, track := range tracks {
		input, err := readWAV(track)
		if err != nil {
			return err
		}
		opts := demucs.DefaultOptions()
		opts.Shifts = cfg.shifts
		opts.Overlap = cfg.overlap
		opts.Segment = cfg.segment
		opts.Seed = cfg.seed
		opts.Workers = cfg.jobs
		if !cfg.quiet {
			name := filepath.Base(track)
			opts.Progress = func(done, total int) {
				fmt.Fprintf(stderr, "\r%s: %d/%d chunks", name, done, total)
			}
		}
		separation, err := model.SeparateAt(input.channels, input.rate, opts)
		if err != nil {
			return err
		}
		if !cfg.quiet {
			fmt.Fprintln(stderr)
		}
		base := strings.TrimSuffix(filepath.Base(track), filepath.Ext(track))
		dir := filepath.Join(cfg.out, base)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
		for i, source := range separation.Sources {
			if !wanted[source] {
				continue
			}
			target := filepath.Join(dir, source+".wav")
			if err := writeWAV(target, separation.Stems[i], model.SampleRate, cfg.int16PCM); err != nil {
				return err
			}
		}
	}
	return nil
}

// selectedStems resolves the comma separated stem subset, defaulting to every
// source of the model.
func selectedStems(sources []string, list string) (map[string]bool, error) {
	wanted := map[string]bool{}
	if strings.TrimSpace(list) == "" {
		for _, source := range sources {
			wanted[source] = true
		}
		return wanted, nil
	}
	known := map[string]bool{}
	for _, source := range sources {
		known[source] = true
	}
	for _, name := range strings.Split(list, ",") {
		name = strings.TrimSpace(name)
		if name == "" {
			continue
		}
		if !known[name] {
			return nil, fmt.Errorf("the model has no stem named %q", name)
		}
		wanted[name] = true
	}
	if len(wanted) == 0 {
		return nil, fmt.Errorf("no stem selected")
	}
	return wanted, nil
}
