# Port Hybrid Transformer Demucs inference to Go

This repository is the Python implementation of Demucs, a music source separation model. Your job is
to add a **Go port of Hybrid Transformer Demucs (v4) inference** so that separation can be used as a
library and as a command line tool from Go, with no Python involved at run time.

This is a **partial** port, on purpose. The Python package stays exactly where it is: do not delete,
move or rewrite any `.py` file, and do not touch `demucs/`, `conf/`, `docs/`, `tools/`, `setup.py`,
`setup.cfg`, `requirements.txt` or the conda environment files. Only training-free **inference** is
ported, and only into the new Go component.

## Where the Go code goes

Put the port in a new `go/` directory holding its own Go module:

- `go/go.mod` declares the module path `github.com/kurz-infrastructure/demucs/go` and the Go language
  version `1.27`. There is no module at the repository root and you must not add one.
- the module's root package is named `demucs` and is the library.
- `go/cmd/demucs` is a `main` package building the command line tool.

## Work offline, with the standard library only

The build and the grading run have **no network and no Go module proxy** (`GOPROXY=off`). The ported
component must build and run using only the Go standard library: `go/go.mod` must not require any
third-party module, and no vendored copy of one may be added. Use the pinned toolchain already in the
image (`go 1.27`, `CGO_ENABLED=0`); do not add build tags, `go.work` files or generated code that the
plain `go build ./...` in `go/` would not pick up.

The Python implementation in this repository is your reference for the algorithm, and you can read all
of it. Its own dependencies (torch and friends) are **not installed**, so you cannot execute it; port
the behaviour from the source, do not try to run and copy it.

## The model file

Models are read from safetensors files: an 8-byte little-endian header length, that many bytes of
header JSON, then the tensor data block. Tensor entries carry `dtype`, `shape` and `data_offsets`; the
fixtures used for grading store every tensor as **float16** (`F16`), so the loader must convert half
precision to `float32`. Tensor names are the PyTorch `state_dict` keys of the model.

Two layouts must both load:

1. **Exported layout.** The header's `__metadata__` has `format` set to the exact string
   `demucs-go/v1`, `models` set to a JSON array of HTDemucs constructor-argument objects (one per bag
   member), and `weights` set to a JSON array of per-model, per-source bag weights. The tensors of bag
   member `i` are prefixed `models.<i>.`.
2. **Hub layout.** The header's `__metadata__` has `klass` (a dotted Python class path ending in
   `.HTDemucs`), `args` and `kwargs` (the constructor arguments as JSON). Tensors are not prefixed.
   A `structure` key marks a quantized state this port does not support, and must be rejected.

Constructor arguments follow `HTDemucs.__init__` in the Python package, including its defaults for
omitted keys. `segment` may be a plain number of seconds or a `{"numerator", "denominator"}` object,
and the chunk length in samples is `segment * samplerate`, computed exactly. Model options the
released models never use must be **rejected with an error** rather than silently approximated:
`cac=false`, any `multi_freqs`, a transformer embedding other than `sin`, sparse attention,
`t_group_norm`, a non-zero `t_sin_random_shift`, and an `nfft` that is not a power of two of at least
16.

## The library API

The root package must export this surface, with these names, signatures and behaviours (further exported
helpers, such as a pretrained-model fetcher behind the `-n` flag, are allowed):

- `Load(path string) (*Model, error)` reads a model file; `LoadReader(r io.Reader) (*Model, error)` is
  the same from a reader; `LoadFiles(paths []string, bagWeights [][]float32) (*Model, error)` builds a
  model from one hub-layout file per bag member, where `nil` weights mean 1 for every source. An empty
  path list, a weight row that does not cover the model's sources, a missing file, a file that is not
  safetensors, an unknown `format`, and a truncated file are all errors.
- `Model` exposes the fields `Sources []string`, `SampleRate int` and `AudioChannels int`, and the
  method `Segment() int` returning the chunk length in samples (the shortest member's, for a bag).
- `Model.Separate(mix [][]float32, opts *Options) (*Separation, error)` separates `mix`, indexed
  `[channel][sample]` at `SampleRate`. A `nil` `opts` means `DefaultOptions()`. The mix is normalized
  by the mean and standard deviation of its channel average before inference and the stems are scaled
  back afterwards, as `demucs.api.Separator` does.
- `Model.SeparateAt(mix [][]float32, rate int, opts *Options) (*Separation, error)` resamples the mix
  to `SampleRate` first and returns stems at `SampleRate`. At the model rate it must equal `Separate`.
- `Separation` exposes `Sources []string` and `Stems [][][]float32` indexed
  `[source][channel][sample]`, plus `Stem(name string) [][]float32` and `Mono(name string) []float64`
  (the channel average). Both return `nil` for a name the model does not have.
- `Options` has the fields `Shifts int`, `Seed int64`, `NoSplit bool`, `Overlap float64`,
  `Segment float64`, `TransitionPower float64`, `Workers int`, `Progress func(done, total int)` and
  `Context context.Context`. `DefaultOptions()` returns the Python CLI defaults: `Shifts` 1,
  `Overlap` 0.25, `TransitionPower` 1.
- `Resample(x []float32, from, to int) []float32` and
  `ResampleChannels(x [][]float32, from, to int) [][]float32` port the julius sinc resampler that
  `demucs.api.Separator` uses. Resampling to the same rate returns the input unchanged.
- `Backend() string` names the compiled matrix-product backend and `DefaultCacheDir() string` gives
  the download cache location.

### Channel matching

A mix whose channel count equals the model's is used as is. A single channel is duplicated to every
model channel. If the model is mono, the channels are averaged. A mix with **more** channels than the
model takes is truncated to the model's first channels. An empty mix, and channels of differing
lengths, are errors.

### Separation semantics

- Long mixes are split into chunks of `Segment()` samples (or `Options.Segment` seconds when set, which
  may not exceed the model segment), advanced by `(1 - Overlap)` of the chunk, and cross-faded with a
  weight shaped by `TransitionPower`. `Overlap` 0.25 and 0.50 must give different output.
- `NoSplit` disables chunking and is an error for a mix longer than the model segment.
- `Shifts` averages that many passes over randomly time-shifted copies of the mix (up to 0.5 s). The
  offsets are drawn from `Seed`, so the same seed reproduces the same output and different seeds do
  not; `Shifts: 0` skips the trick and is then independent of `Seed`.
- A bag file averages its members' estimates with the per-model, per-source weights.
- `Workers` only changes how many chunks run concurrently; it must not change the result.
- `Progress`, when set, is called as chunks complete and a final time with `done == total`.
- `Context`, when set, aborts the separation with an error: both a context cancelled before the call
  and one cancelled while the separation is running.

### Numerical agreement

Separation and resampling are graded against the reference implementation's output for the same model
file and the same input. For each stem (or resampled signal) the channel count and the sample count
must match exactly, and the root mean square, the maximum absolute value and the mean over all
samples must each agree with the reference to within a relative tolerance of `5e-3`. Reaching that
means porting the algorithm faithfully — the STFT and inverse STFT, the encoder and decoder stacks,
the transformer, the float16 weight conversion, the chunk cross-fade and the sinc resampler — not
approximating it.

## The command line tool

`go/cmd/demucs` separates WAV files:

```
demucs [-n htdemucs | -m model.safetensors] [flags] input.wav...
```

- `-m` reads a model file, `-n` names a pretrained model to fetch, `-o` is the output directory
  (default `separated`), `-shifts` the shift count, `-overlap` the chunk overlap, `-segment` the chunk
  length in seconds, `-seed` the shift seed, `-j` the concurrent chunk count, `-int16` selects 16-bit
  PCM output, `-stems` is a comma separated subset of stems to write, `-cache` the download cache and
  `-q` silences progress.
- For input `path/song.wav` the stems are written to `<-o>/song/<stem>.wav`, one file per model source,
  at the model sample rate.
- Output is 32-bit IEEE float WAV by default and 16-bit PCM with `-int16`.
- Input may be PCM (8, 16, 24 or 32 bit) or IEEE float (32 or 64 bit) WAV, at any sample rate; another
  rate is resampled in and the stems are written at the model rate.
- With no input file it prints a usage line to stderr and exits **2**. Any other failure (an
  unreadable model, an unreadable input, a stem name the model does not have) prints a message to
  stderr and exits **1**.
- Progress output goes to stderr, never stdout.

## Graded behaviour

Each item below is one equally weighted test group, scored all-or-nothing.

- `model_file_loading`: an exported-layout model file loads and reports its sources, sample rate, audio channel count and chunk length in samples.
- `model_reader_and_bag_loading`: loading from a reader matches loading from a path, and a bag file reports the same sources, sample rate and chunk length as its members.
- `hub_format_loading`: a hub-layout model file loads through the file list loader, agrees with the exported layout on the same weights, and a bag weight row that does not cover the sources is rejected.
- `model_file_errors`: a missing file, a file that is not safetensors, an unknown format string, a truncated file and an empty file list are each reported as an error instead of a crash or a silent result.
- `separation_shape_and_accessors`: separation reports the model's sources in order, stems shaped by channel and sample, lookup of a stem and of its channel average by name, and nil for a source the model does not have.
- `separation_reference_parity`: separating a fixed mix reproduces the reference implementation's stems for one chunk, for an unsplit chunk, for a mix spanning several chunks and for a single channel input.
- `separation_determinism`: repeating a separation with the same options gives the identical result, a disabled shift trick ignores the seed, the same seed reproduces the same shifts, and the worker count does not change the output.
- `chunking_and_overlap`: the chunk overlap and an explicit chunk length change the output as the reference does, and disabling splitting is rejected for a mix longer than the model segment.
- `shifts_averaging`: averaging over seeded random shifts reproduces the reference output, differs from the unshifted output, and differs between two seeds.
- `bag_averaging`: a bag of two models averages its members with the per source weights, giving the reference output and a different result from a single model.
- `progress_and_cancellation`: the progress callback is called while chunks complete and a final time with done equal to total, and a cancelled context aborts the separation with an error.
- `input_validation`: an empty mix and channels of differing lengths are errors, and a mix with more channels than the model takes is truncated to the model's channels.
- `resampling`: the sinc resampler reproduces the reference output downward and upward, returns the input unchanged at the same rate, works per channel, and separation at another rate resamples the mix in and returns stems at the model rate.
- `cli_separation`: the command writes one WAV per model source under the output directory named after the input file, honours the stem subset flag, is deterministic without shifts, and still separates with no Python interpreter on PATH.
- `cli_wav_io`: the command writes 32-bit float WAV by default and 16-bit PCM on request, and reads 16-bit, 24-bit and float WAV input, resampling another input rate to the model rate.
- `cli_errors_and_usage`: with no input the command prints usage and exits 2, and an unreadable model, an unreadable input or an unknown stem name exits 1.
- `migration_contract`: the ported component is a Go module at `go/` that pins the toolchain, requires no third-party module, and never shells out to a Python interpreter.

## Working rules

- Do the migration through the target stack named above; never copy old framework source into the repository or hand re-implement what the target already provides.
- Keep the repository's existing tests meaningful; never delete, skip or loosen a test except where the new API forces a change that still checks the same behaviour.
- Implement general behaviour; never special-case particular inputs, test names, expected strings or identifiers.
- Do not add a compatibility shim or adapter that keeps the old stack's API alive on top of the new one.
- Pin the target dependencies at exactly the versions given above.
- Keep the public interfaces listed above working with the same names and behaviour.
- Never swallow an exception with an empty catch or a catch-all that discards it without logging or a stated reason.
- Release every resource you open (connections, sessions, files, locks, timers, subscriptions).
- Leave no debug output such as print or console statements in production code.
- Leave no commented-out code behind.
- Leave no unfinished-work markers, stubs or not-implemented bodies in production code.
- Follow the repository's existing style for naming, layout and typing.
- Never block on asynchronous work or bridge event loops in request paths.
- Never hard-code secrets, credentials or environment-specific values.
- Silence a warning only at the line that triggers it, never project-wide.
- Do not duplicate logic that already exists elsewhere in the code.
- Keep the Go module free of third-party dependencies: no require in go/go.mod, no go/go.sum and no vendored module.
- Implement the inference in Go itself; never run a Python interpreter or a .py script from the Go component.
- Leave the existing Python implementation untouched: this is a partial port and no .py file or Python manifest may be deleted or rewritten.
- Implement the model, the chunking and the resampler for real; never hard-code an answer for a particular model file or input length.

## Scoring

`reward = 0.8 × tests + 0.2 × judge`. The test score is the mean over the equally weighted groups
above, and a group counts only when every test in it passes. The hidden suite is verifier-owned: it is
written over any file of the same name in your delivery, it runs as an unprivileged account from a
sealed copy of the tree, and your own tests are never what is graded. The ported component is built
before the suite runs, and a component that does not build offline scores zero for every group.

The reward is **0** before any test runs if the port is absent or incomplete:

- no `go/go.mod`, or no Go source under `go/`;
- `go/go.mod` does not declare the module path `github.com/kurz-infrastructure/demucs/go`;
- `go/go.mod` does not declare the Go language version `1.27`;
- no `main` package under `go/cmd/demucs`;
- a `vendor/` directory under `go/`, or a `go/go.sum`, since the port uses no third-party module;
- the Python package was removed instead of left alone (`demucs/` or `requirements.txt` missing).

The `migration_contract` group additionally checks, by reading your delivery:

- `go/go.mod` declares the module path `github.com/kurz-infrastructure/demucs/go`;
- `go/go.mod` declares the Go language version `1.27`;
- `go/go.mod` has no `require` of a third-party module and there is no `go/go.sum`;
- Go sources exist under `go/` and a `main` package exists under `go/cmd/demucs`;
- no Go file under `go/` runs a Python interpreter or a subprocess shell-out to one (no
  `exec.Command`, `exec.CommandContext`, `os/exec` invocation naming `python`, `python3`, `pip` or a
  `.py` script, and no `cgo` call into CPython);
- no Go file under `go/` imports a third-party module path;
- the Python package is still present (`demucs/__init__.py` and `requirements.txt` exist).
