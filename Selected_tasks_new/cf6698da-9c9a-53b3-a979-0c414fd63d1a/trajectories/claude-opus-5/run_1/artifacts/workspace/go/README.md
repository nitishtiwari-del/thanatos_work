# demucs (Go)

A Go port of Hybrid Transformer Demucs (Demucs v4) **inference**, ported from the Python
package in the root of this repository. It depends on the Go standard library only and never
runs Python.

## Command line

```
demucs [-n htdemucs | -m model.safetensors] [flags] input.wav...
```

| flag | meaning |
| --- | --- |
| `-m` | path to a model file |
| `-n` | pretrained model name, downloaded into the cache |
| `-o` | output directory (default `separated`) |
| `-shifts` | number of random shifts averaged (default 1) |
| `-overlap` | overlap between chunks (default 0.25) |
| `-segment` | chunk length in seconds |
| `-seed` | seed of the random shifts |
| `-j` | number of chunks separated concurrently |
| `-int16` | write 16 bit PCM instead of 32 bit float |
| `-stems` | comma separated subset of stems to write |
| `-cache` | model download cache |
| `-q` | silence progress output |

The stems of `path/song.wav` are written to `<-o>/song/<stem>.wav`, one file per source, at
the sample rate of the model. Input WAV files may be PCM (8, 16, 24 or 32 bit) or IEEE float
(32 or 64 bit) at any sample rate.

## Library

```go
model, err := demucs.Load("htdemucs.safetensors")
if err != nil {
	return err
}
opts := demucs.DefaultOptions()
opts.Shifts = 2
separation, err := model.SeparateAt(mix, 48000, opts)
if err != nil {
	return err
}
vocals := separation.Stem("vocals") // [channel][sample] at model.SampleRate
```

The package exports `Load`, `LoadReader`, `LoadFiles`, `Model` (`Sources`, `SampleRate`,
`AudioChannels`, `Segment`, `Separate`, `SeparateAt`), `Separation` (`Sources`, `Stems`,
`Stem`, `Mono`), `Options`, `DefaultOptions`, `Resample`, `ResampleChannels`, `Backend` and
`DefaultCacheDir`.

## Model files

Models are safetensors files whose tensor names are the PyTorch `state_dict` keys of
`demucs.htdemucs.HTDemucs`. Two layouts are read:

- the exported layout, whose metadata has `format` set to `demucs-go/v1`, `models` set to the
  constructor arguments of each bag member and `weights` set to the per source bag weights;
  the tensors of member `i` are prefixed `models.<i>.`;
- the hub layout of a converted package, whose metadata has `klass`, `args` and `kwargs` and
  whose tensors are not prefixed.
