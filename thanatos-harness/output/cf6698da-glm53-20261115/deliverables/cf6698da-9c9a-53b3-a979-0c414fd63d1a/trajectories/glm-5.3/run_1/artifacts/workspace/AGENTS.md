# Repository notes

## Layout

- `demucs/` — the reference Python implementation of Demucs (Meta). Read-only
  for the Go port: no `.py` file may be deleted or rewritten, and
  `requirements.txt`, `setup.py`, `conf/`, `docs/`, `tools/` stay untouched.
  Torch is NOT installed here, so the Python package cannot be run; port
  behaviour from the source.
- `go/` — the Go port of Hybrid Transformer Demucs inference (training-free),
  module `github.com/kurz-infrastructure/demucs/go`, Go 1.27, standard library
  only, no `go.sum`, no vendoring, builds offline (`GOPROXY=off`).
  - root package `demucs` is the library (Load/LoadReader/LoadFiles, Separate,
    SeparateAt, Resample/ResampleChannels, Options, Backend, DefaultCacheDir),
  - `go/cmd/demucs` is the WAV command line tool.

## Go port map (Python -> Go)

| Python | Go |
| --- | --- |
| `demucs/htdemucs.py` HTDemucs | `htdemucs.go` |
| `demucs/hdemucs.py` HEncLayer/HDecLayer/DConv | `layers.go` |
| `demucs/transformer.py` | `transformer.go` |
| `demucs/spec.py` + `utils.py` spectro/center_trim | `stft.go`, `apply.go` |
| `demucs/apply.py` apply_model/TensorChunk | `apply.go` |
| `demucs/api.py` Separator (normalize, resample, channels) | `demucs.go` |
| `demucs/audio.py` convert_audio_channels, i16_pcm | `demucs.go`, `wav.go` |
| `demucs/pretrained.py` + `repo.py` + `remote/*.yaml` | `pretrained.go` |
| safetensors state_dict | `safetensors.go`, `tensor.go` |
| CPython `random.Random` (shift trick) | `pyrandom.go` |
| julius `resample_frac` | `resample.go` |

## Numerical conventions that must not drift

- FFT: unitary 1/sqrt(n) in BOTH directions (torch.fft with norm default is
  forward unnormalized; the reference uses `torch.fft.rfft`/`irfft` with
  `norm="ortho"`, see `demucs/spec.py`).
- Normalizations: torch `std` is the unbiased estimate (n-1), everywhere
  (model input, spectrogram stats, `demucs.api` mix reference).
- Shift trick: draws `random.randint(0, max_shift)` per shift and, inside every
  model forward, `random.randrange(sin_random_shift + 1)` (here always 0) from
  the same generator, interleaved as: offset, then one draw per chunk forward.
  Bag members each draw their own shifts (reference calls apply_model per
  member).
- Chunk cross fade: triangle weight normalized by its max, raised to
  transition_power, `out /= sum_weight`.
- `Segment()` of a bag is the shortest member segment; the bag weight divide
  is per source (`estimates[:, k] /= totals[k]`).
- Float16 weights: safetensors F16 -> float32 conversion must be
  round-to-nearest-even.
- Model options the released models never use are REJECTED (cac=false,
  multi_freqs, non-sin embeddings, sparse attention, t_group_norm,
  t_sin_random_shift != 0, nfft not a power of two >= 16, structure metadata
  for quantized states).

## Tests

`go test ./...` from `go/`. The suite is self contained: `portmodel_test.go`
writes synthetic HTDemucs safetensors (hub and exported layouts) and the API
tests run on those; `portparity_test.go` additionally compares against
recordings of an independent pure-Python reference (kept outside the repo,
the tests skip when absent). Helpers are port-prefixed so a verifier-owned
test file in the same package cannot collide with them.

## Gotchas

- The shell in this environment mangles literal tabs in heredocs; write Go
  files via small Python scripts (line lists with indent levels) and keep
  patch scripts free of tab characters.
- `gofmt -l .` must come back empty before delivery.
- The `-q` flag must silence ALL progress, including the "Separating track"
  line; progress goes to stderr only, never stdout.
- CLI exit codes: 2 usage (no input), 1 any other failure.
- Pretrained `-n` fetcher: check the cache first (`<cache>/<sig>.safetensors`,
  `<cache>/<name>.safetensors`, `.th` variants, `checkpoints/` subdir, and
  `<sig>-*` globs); only download when nothing is cached. The grading
  environment is offline.
