# Repository notes

## Layout

- `demucs/`, `conf/`, `tools/`, `docs/`: the original Python implementation of Demucs
  (training and inference). It is the reference for the algorithm and must be left alone.
- `go/`: a Go port of **Hybrid Transformer Demucs (v4) inference only**, usable as a library
  and through `go/cmd/demucs`. It is a separate Go module
  (`github.com/kurz-infrastructure/demucs/go`, Go 1.27) and uses the standard library only:
  no `require` in `go/go.mod`, no `go.sum`, no vendored code, and it never runs Python.

## Go port

Build and test offline with `cd go && go build ./... && go test ./...` (`GOPROXY=off` works,
there is nothing to download).

Where each piece of the Python code lives in the port:

| Python | Go |
| --- | --- |
| `demucs/htdemucs.py` (`HTDemucs`) | `model.go` |
| `demucs/hdemucs.py` (`HEncLayer`, `HDecLayer`, `pad1d`) | `layers.go`, `ops.go` |
| `demucs/demucs.py` (`DConv`) | `layers.go` |
| `demucs/transformer.py` (`CrossTransformerEncoder`) | `transformer.go` |
| `demucs/spec.py` (`spectro`, `ispectro`) | `stft.go`, `fft.go` |
| `demucs/apply.py` (`apply_model`, `TensorChunk`, `BagOfModels`) | `apply.go` |
| `demucs/api.py` (`Separator`) | `api.go`, `apply.go` |
| `julius.resample_frac` used by `demucs/audio.py` | `resample.go` |

Things that are easy to get wrong and were checked against the Python source:

- The spectrogram keeps `nfft/2` bins (the last bin is dropped) and frames `2:2+le`; the
  inverse pads one bin and two frames on each side. `torch.stft(normalized=True)` divides by
  `sqrt(nfft)` and the inverse multiplies by it.
- Standard deviations follow torch and are unbiased (`n - 1`), both in the model and in the
  mix normalization of `demucs.api.Separator`.
- Complex as channels stores the real part of channel `c` at index `2*c` and the imaginary
  part at `2*c+1`; sources are the outer axis of the decoder output.
- Models are read from safetensors, in the exported layout (`format: demucs-go/v1`, tensors
  prefixed `models.<i>.`) or the hub layout (`klass`/`args`/`kwargs`). Fixtures store float16.
- Options that the released models never use (`cac=false`, `multi_freqs`, non `sin`
  embeddings, sparse attention, `t_group_norm`, `t_sin_random_shift`, a bad `nfft`) are
  rejected instead of approximated.

## Conventions

- Keep the Python package untouched: this is a partial port.
- The Go library exports only the surface documented in `go/README.md`; everything else is
  unexported.
- No debug printing in the library; the command line tool writes progress to stderr only.
