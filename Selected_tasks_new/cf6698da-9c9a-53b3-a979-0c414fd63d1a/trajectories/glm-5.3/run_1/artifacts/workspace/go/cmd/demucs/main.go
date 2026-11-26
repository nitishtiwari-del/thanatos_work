// Command demucs separates WAV files into stems with Hybrid Transformer
// Demucs, without any Python involved.
//
// Usage:
//
//	demucs [-n htdemucs | -m model.safetensors] [flags] input.wav...
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	demucs "github.com/kurz-infrastructure/demucs/go"
)

const usage = `usage: demucs [-n model | -m model.safetensors] [flags] input.wav...

Separate audio sources with Hybrid Transformer Demucs.

Flags:
  -n name        name of a pretrained model to fetch (default "htdemucs")
  -m file        model file to use, in safetensors format
  -o dir         output directory (default "separated")
  -shifts n      number of random shifts for equivariant stabilization (default 1)
  -overlap f     chunk overlap, in [0, 1) (default 0.25)
  -segment f     chunk length in seconds (default: the model segment)
  -seed n        seed of the random shifts (default 42)
  -j n           number of concurrent chunks
  -int16         write 16 bit PCM output instead of 32 bit float
  -stems list    comma separated subset of stems to write (default: all)
  -cache dir     download cache for pretrained models
  -q             silence progress output
`

// stderrWriter writes progress lines to stderr with carriage returns.
type stderrWriter struct {
	last string
}

func (w *stderrWriter) print(s string) {
	if s == w.last {
		return
	}
	w.last = s
	fmt.Fprint(os.Stderr, s)
}

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(args []string) int {
	flags := flag.NewFlagSet("demucs", flag.ContinueOnError)
	flags.SetOutput(io.Discard)

	name := flags.String("n", "htdemucs", "pretrained model name")
	modelPath := flags.String("m", "", "model file")
	outDir := flags.String("o", "separated", "output directory")
	shifts := flags.Int("shifts", 1, "number of random shifts")
	overlap := flags.Float64("overlap", 0.25, "chunk overlap")
	segment := flags.Float64("segment", 0, "chunk length in seconds")
	seed := flags.Int64("seed", 42, "seed of the random shifts")
	jobs := flags.Int("j", 0, "concurrent chunks")
	int16 := flags.Bool("int16", false, "write 16 bit PCM output")
	stemsFlag := flags.String("stems", "", "comma separated subset of stems")
	cacheDir := flags.String("cache", "", "download cache directory")
	quiet := flags.Bool("q", false, "silence progress")

	if err := flags.Parse(args); err != nil {
		fmt.Fprint(os.Stderr, usage)
		return 2
	}
	inputs := flags.Args()
	if len(inputs) == 0 {
		fmt.Fprint(os.Stderr, usage)
		return 2
	}

	model, err := loadModel(*modelPath, *name, *cacheDir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "demucs: %v\n", err)
		return 1
	}

	var wanted []string
	if *stemsFlag != "" {
		for _, stem := range strings.Split(*stemsFlag, ",") {
			stem = strings.TrimSpace(stem)
			if stem == "" {
				continue
			}
			wanted = append(wanted, stem)
		}
		for _, stem := range wanted {
			if findString(model.Sources, stem) < 0 {
				fmt.Fprintf(os.Stderr, "demucs: stem %q is not in the model sources %v\n",
					stem, model.Sources)
				return 1
			}
		}
	}

	opts := &demucs.Options{
		Shifts:          *shifts,
		Seed:            *seed,
		Overlap:         *overlap,
		Segment:         *segment,
		TransitionPower: 1,
		Workers:         *jobs,
	}
	writer := &stderrWriter{}
	if !*quiet {
		opts.Progress = func(done, total int) {
			if total > 0 {
				writer.print(fmt.Sprintf("\rSeparated %d/%d chunks", done, total))
			}
		}
	}
	cancelCtx, cancel := context.WithCancel(context.Background())
	defer cancel()
	opts.Context = cancelCtx

	for _, input := range inputs {
		if err := separateFile(model, opts, input, *outDir, wanted, *int16, *quiet); err != nil {
			fmt.Fprintf(os.Stderr, "demucs: %v\n", err)
			return 1
		}
		if !*quiet {
			fmt.Fprint(os.Stderr, "\n")
			writer.last = ""
		}
	}
	return 0
}

func separateFile(model *demucs.Model, opts *demucs.Options, input, outDir string, wanted []string, int16, quiet bool) error {
	file, err := os.Open(input)
	if err != nil {
		return fmt.Errorf("cannot read input %s: %w", input, err)
	}
	defer file.Close()
	audio, err := demucs.ReadWAV(file)
	if err != nil {
		return fmt.Errorf("%s: %w", input, err)
	}
	if !quiet {
		fmt.Fprintf(os.Stderr, "Separating track %s\n", input)
	}
	res, err := model.SeparateAt(audio.Channels, audio.SampleRate, opts)
	if err != nil {
		return err
	}
	base := filepath.Base(input)
	if dot := strings.LastIndex(base, "."); dot > 0 {
		base = base[:dot]
	}
	trackDir := filepath.Join(outDir, base)
	if err := os.MkdirAll(trackDir, 0o755); err != nil {
		return fmt.Errorf("cannot create output directory %s: %w", trackDir, err)
	}
	channels := model.AudioChannels
	for i, source := range res.Sources {
		if wanted != nil && findString(wanted, source) < 0 {
			continue
		}
		path := filepath.Join(trackDir, source+".wav")
		out, err := os.Create(path)
		if err != nil {
			return fmt.Errorf("cannot write %s: %w", path, err)
		}
		var writeErr error
		if int16 {
			writeErr = demucs.WriteWAVInt16(out, channels, model.SampleRate, res.Stems[i])
		} else {
			writeErr = demucs.WriteWAVFloat32(out, channels, model.SampleRate, res.Stems[i])
		}
		if closeErr := out.Close(); writeErr == nil {
			writeErr = closeErr
		}
		if writeErr != nil {
			return fmt.Errorf("cannot write %s: %w", path, writeErr)
		}
	}
	return nil
}

// loadModel loads the model from -m, or fetches the named pretrained model.
func loadModel(path, name, cacheDir string) (*demucs.Model, error) {
	if path != "" {
		return demucs.Load(path)
	}
	if name == "" {
		return nil, errors.New("no model given: use -m or -n")
	}
	if cacheDir == "" {
		cacheDir = demucs.DefaultCacheDir()
	}
	return demucs.FetchPretrained(name, cacheDir)
}

func findString(list []string, s string) int {
	for i, v := range list {
		if v == s {
			return i
		}
	}
	return -1
}
