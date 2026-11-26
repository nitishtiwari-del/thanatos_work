package demucs

import "fmt"

// This file ports demucs/htdemucs.py: the HTDemucs model with its spectrogram
// branch, its time branch, the frequency embedding, the optional bottom
// channel rescalers and the cross transformer.

// htModel is a single HTDemucs network with its weights loaded.
type htModel struct {
	cfg            *modelConfig
	sources        []string
	hopLength      int
	trainingLength int
	segmentSamples int

	freqEmb    []float32 // (freqs, dim) raw embedding weight
	freqEmbDim int

	encoder  []*encLayer
	tencoder []*encLayer
	decoder  []*decLayer
	tdecoder []*decLayer

	chanUp         convWeight // bottom_channels rescalers
	chanDown       convWeight
	chanUpT        convWeight
	chanDownT      convWeight
	bottomDim      int
	transformerDim int

	cross *crossTransformer
}

// buildHTModel constructs an HTDemucs from its configuration and loads the
// weights under the given prefix (empty for hub layout files, "models.<i>."
// for exported bag files).
func buildHTModel(cfg *modelConfig, file *safeFile, prefix string) (*htModel, error) {
	if cfg.Channels <= 0 {
		return nil, fmt.Errorf("channels must be positive")
	}
	l := newStateLoader(file, prefix)
	m := &htModel{
		cfg:            cfg,
		sources:        cfg.Sources,
		hopLength:      cfg.NFFT / 4,
		trainingLength: cfg.segmentSamples(),
		segmentSamples: cfg.segmentSamples(),
	}

	chin := cfg.AudioChannels
	chinZ := chin
	if cfg.CAC {
		chinZ *= 2
	}
	chout := cfg.ChannelsTime
	if chout == 0 {
		chout = cfg.Channels
	}
	choutZ := cfg.Channels
	freqs := cfg.NFFT / 2

	var err error
	for index := 0; index < cfg.Depth; index++ {
		norm := index >= cfg.NormStarts
		freq := freqs > 1
		stri := cfg.Stride
		ker := cfg.KernelSize
		if !freq {
			ker = cfg.TimeStride * 2
			stri = cfg.TimeStride
		}
		pad := true
		lastFreq := false
		if freq && freqs <= cfg.KernelSize {
			ker = freqs
			pad = false
			lastFreq = true
		}
		padVal := 0
		if pad {
			padVal = ker / 4
		}
		if lastFreq {
			if choutZ < chout {
				choutZ = chout
			}
			chout = choutZ
		}
		timePad := cfg.KernelSize / 4

		enc, err := loadEncLayer(l, fmt.Sprintf("encoder.%d", index), freq, false,
			chinZ, choutZ, ker, stri, padVal, norm, cfg.NormGroups, cfg.Rewrite, cfg.ContextEnc,
			cfg.DconvMode, cfg.DconvDepth, cfg.DconvComp)
		if err != nil {
			return nil, err
		}
		m.encoder = append(m.encoder, enc)

		if freq {
			tenc, err := loadEncLayer(l, fmt.Sprintf("tencoder.%d", index), false, lastFreq,
				chin, chout, cfg.KernelSize, cfg.Stride, timePad, norm, cfg.NormGroups, cfg.Rewrite,
				cfg.ContextEnc, cfg.DconvMode, cfg.DconvDepth, cfg.DconvComp)
			if err != nil {
				return nil, err
			}
			m.tencoder = append(m.tencoder, tenc)
		}

		if index == 0 {
			chin = cfg.AudioChannels * len(cfg.Sources)
			chinZ = chin
			if cfg.CAC {
				chinZ *= 2
			}
		}

		dec, err := loadDecLayer(l, fmt.Sprintf("decoder.%d", cfg.Depth-1-index), freq, false, index == 0,
			choutZ, chinZ, ker, stri, padVal, norm, cfg.NormGroups, cfg.Rewrite, cfg.Context,
			cfg.DconvMode, cfg.DconvDepth, cfg.DconvComp)
		if err != nil {
			return nil, err
		}
		// Decoders are applied in reverse construction order.
		m.decoder = append([]*decLayer{dec}, m.decoder...)

		if freq {
			tdec, err := loadDecLayer(l, fmt.Sprintf("tdecoder.%d", cfg.Depth-1-index), false, lastFreq, index == 0,
				chout, chin, cfg.KernelSize, cfg.Stride, timePad, norm, cfg.NormGroups, cfg.Rewrite,
				cfg.Context, cfg.DconvMode, cfg.DconvDepth, cfg.DconvComp)
			if err != nil {
				return nil, err
			}
			m.tdecoder = append([]*decLayer{tdec}, m.tdecoder...)
		}

		chin = chout
		chinZ = choutZ
		chout = int(cfg.Growth * float64(chout))
		choutZ = int(cfg.Growth * float64(choutZ))
		if freq {
			if freqs <= cfg.KernelSize {
				freqs = 1
			} else {
				freqs /= cfg.Stride
			}
		}
		if index == 0 && cfg.FreqEmb > 0 {
			// The embedding is created with the frequency count and the
			// channel count of the first layer output.
			m.freqEmbDim = chinZ
			if m.freqEmb, err = l.tensor("freq_emb.embedding.weight", freqs, chinZ); err != nil {
				return nil, err
			}
		}
	}

	m.transformerDim = chinZ
	if cfg.BottomChannels > 0 {
		m.bottomDim = cfg.BottomChannels
		if m.chanUp.weight, err = l.tensor("channel_upsampler.weight", cfg.BottomChannels, m.transformerDim, 1); err != nil {
			return nil, err
		}
		if m.chanUp.bias, err = l.tensor("channel_upsampler.bias", cfg.BottomChannels); err != nil {
			return nil, err
		}
		if m.chanDown.weight, err = l.tensor("channel_downsampler.weight", m.transformerDim, cfg.BottomChannels, 1); err != nil {
			return nil, err
		}
		if m.chanDown.bias, err = l.tensor("channel_downsampler.bias", m.transformerDim); err != nil {
			return nil, err
		}
		if m.chanUpT.weight, err = l.tensor("channel_upsampler_t.weight", cfg.BottomChannels, m.transformerDim, 1); err != nil {
			return nil, err
		}
		if m.chanUpT.bias, err = l.tensor("channel_upsampler_t.bias", cfg.BottomChannels); err != nil {
			return nil, err
		}
		if m.chanDownT.weight, err = l.tensor("channel_downsampler_t.weight", m.transformerDim, cfg.BottomChannels, 1); err != nil {
			return nil, err
		}
		if m.chanDownT.bias, err = l.tensor("channel_downsampler_t.bias", m.transformerDim); err != nil {
			return nil, err
		}
	}

	if cfg.TLayers > 0 {
		if m.cross, err = loadCrossTransformer(l, "crosstransformer", cfg, m.transformerDim); err != nil {
			return nil, err
		}
		// The transformer keeps the frequency branch 4D, so the frequency
		// axis must not be exhausted before the last encoder layer.
		for i := 0; i+1 < len(m.encoder); i++ {
			if !m.encoder[i].freq {
				return nil, fmt.Errorf("unsupported model: the frequency axis is exhausted before the last layer while a transformer is present")
			}
		}
	}
	return m, nil
}

// conv1x1 applies a 1x1 Conv1d to a (channels, length) signal.
func conv1x1(x []float32, w convWeight, in, out, length int) []float32 {
	y := make([]float32, out*length)
	for o := 0; o < out; o++ {
		for i := 0; i < in; i++ {
			wv := w.weight[o*in+i]
			for t := 0; t < length; t++ {
				y[o*length+t] += x[i*length+t] * wv
			}
		}
		if w.bias != nil {
			bv := w.bias[o]
			for t := 0; t < length; t++ {
				y[o*length+t] += bv
			}
		}
	}
	return y
}

// spec computes the STFT of the mix (channels, length) as HTDemucs._spec does
// and returns the magnitude with complex channels interleaved: the output
// has shape (2*channels, freqs, le).
func (m *htModel) spec(mix []float32, channels, length int) *hTensor {
	hl := m.hopLength
	le := (length + hl - 1) / hl
	pad := hl / 2 * 3
	freqs := m.cfg.NFFT / 2
	mag := &hTensor{data: make([]float32, channels*2*freqs*le), channels: channels * 2, freq: freqs, time: le}
	for c := 0; c < channels; c++ {
		x := mix[c*length : (c+1)*length]
		xp := pad1d(x, pad, pad+le*hl-length, true)
		re, im, fr := spectro(xp, len(xp), m.cfg.NFFT, hl)
		if fr != le+4 {
			panic("spectro frame count mismatch")
		}
		// Drop the last frequency bin and keep frames [2 : 2+le).
		for k := 0; k < freqs; k++ {
			copy(mag.data[((2*c)*freqs+k)*le:((2*c)*freqs+k+1)*le], re[k*fr+2:k*fr+2+le])
			copy(mag.data[((2*c+1)*freqs+k)*le:((2*c+1)*freqs+k+1)*le], im[k*fr+2:k*fr+2+le])
		}
	}
	return mag
}

// ispec reconstructs the waveforms from the predicted spectrogram
// x (sources*channels*2, freqs, time) as HTDemucs._ispec does, returning
// (sources, channels, length).
func (m *htModel) ispec(x *hTensor, length int) []float32 {
	hl := m.hopLength
	pad := hl / 2 * 3
	freqs := m.cfg.NFFT/2 + 1
	sources := len(m.sources)
	channels := m.cfg.AudioChannels
	frames := x.time + 4
	le := hl*((length+hl-1)/hl) + 2*pad
	out := make([]float32, sources*channels*length)
	for s := 0; s < sources; s++ {
		for c := 0; c < channels; c++ {
			// Pad the frequency axis with a zero bin and the time axis with
			// two zero frames, as F.pad does in _ispec.
			re := make([]float32, freqs*frames)
			im := make([]float32, freqs*frames)
			for k := 0; k < freqs-1; k++ {
				for t := 0; t < x.time; t++ {
					re[k*frames+t+2] = x.data[((s*channels*2+2*c)*x.freq+k)*x.time+t]
					im[k*frames+t+2] = x.data[((s*channels*2+2*c+1)*x.freq+k)*x.time+t]
				}
			}
			wave := ispectro(re, im, freqs, frames, hl, le)
			copy(out[(s*channels+c)*length:(s*channels+c+1)*length], wave[pad:pad+length])
		}
	}
	return out
}

// validLength mirrors HTDemucs.valid_length.
func (m *htModel) validLength(length int) (int, error) {
	if !m.cfg.UseTrainSegment {
		return length, nil
	}
	if m.trainingLength < length {
		return 0, fmt.Errorf("given length %d is longer than the training length %d", length, m.trainingLength)
	}
	return m.trainingLength, nil
}

// forward runs the network on a mix of shape (audioChannels, length) and
// returns the stems of shape (sources, audioChannels, length).
func (m *htModel) forward(mix []float32, channels, length int) ([]float32, error) {
	if channels != m.cfg.AudioChannels {
		return nil, fmt.Errorf("model expects %d channels, got %d", m.cfg.AudioChannels, channels)
	}
	signal := mix
	work := length
	if m.cfg.UseTrainSegment && length < m.trainingLength {
		padded := make([]float32, channels*m.trainingLength)
		for c := 0; c < channels; c++ {
			copy(padded[c*m.trainingLength:(c+1)*m.trainingLength], mix[c*length:(c+1)*length])
		}
		signal = padded
		work = m.trainingLength
	}

	mag := m.spec(signal, channels, work)

	// Normalize the magnitude over all its elements with the unbiased std,
	// exactly as HTDemucs.forward does (x.std()).
	mean, std := meanStdUnbiased(mag.data)
	inv := 1 / (1e-5 + std)
	for i := range mag.data {
		mag.data[i] = float32((float64(mag.data[i]) - mean) * inv)
	}
	// Time branch input, normalized the same way.
	xt := make([]float32, len(signal))
	copy(xt, signal)
	meanT, stdT := meanStdUnbiased(signal)
	invT := 1 / (1e-5 + stdT)
	for i := range xt {
		xt[i] = float32((float64(xt[i]) - meanT) * invT)
	}
	xtLen := work

	x := mag
	var saved []*hTensor
	var savedT [][]float32
	var savedTLen []int
	var lengths []int

	for idx, enc := range m.encoder {
		lengths = append(lengths, x.time)
		var inject []float32
		if idx < len(m.tencoder) {
			savedTLen = append(savedTLen, xtLen)
			tenc := m.tencoder[idx]
			xt = tenc.forwardTime(xt, xtLen)
			xtLen = len(xt) / tenc.chout
			if tenc.empty {
				inject = xt
			} else {
				savedT = append(savedT, xt)
			}
		}
		if enc.freq {
			x = enc.forwardFreq(x.data, x.freq, x.time, inject)
		} else {
			// Merged time layer: the frequency axis has size 1.
			if x.freq != 1 {
				return nil, fmt.Errorf("invalid model: time encoder layer on a multi frequency tensor")
			}
			out := enc.forwardTime(x.data, x.time)
			x = &hTensor{data: out, channels: enc.chout, freq: 1, time: len(out) / enc.chout}
		}
		if idx == 0 && m.freqEmb != nil {
			// x += freq_emb_scale * (embedding row * emb_scale).
			scale := float32(m.cfg.FreqEmb * m.cfg.EmbScale)
			for c := 0; c < x.channels; c++ {
				for f := 0; f < x.freq; f++ {
					w := scale * m.freqEmb[f*m.freqEmbDim+c]
					for t := 0; t < x.time; t++ {
						x.data[(c*x.freq+f)*x.time+t] += w
					}
				}
			}
		}
		saved = append(saved, x)
	}

	if m.cross != nil {
		if x.channels != m.transformerDim || len(xt) != m.transformerDim*xtLen {
			return nil, fmt.Errorf("invalid model: transformer input has %d and %d channels, expected %d",
				x.channels, len(xt)/maxInt(xtLen, 1), m.transformerDim)
		}
		if m.bottomDim > 0 {
			up := conv1x1(x.data, m.chanUp, m.transformerDim, m.bottomDim, x.freq*x.time)
			x = &hTensor{data: up, channels: m.bottomDim, freq: x.freq, time: x.time}
			xt = conv1x1(xt, m.chanUpT, m.transformerDim, m.bottomDim, xtLen)
		}
		x, xt = m.cross.forward(x, xt, xtLen)
		if m.bottomDim > 0 {
			down := conv1x1(x.data, m.chanDown, m.bottomDim, m.transformerDim, x.freq*x.time)
			x = &hTensor{data: down, channels: m.transformerDim, freq: x.freq, time: x.time}
			xt = conv1x1(xt, m.chanDownT, m.bottomDim, m.transformerDim, xtLen)
		}
	}

	offset := len(m.decoder) - len(m.tdecoder)
	if offset < 0 {
		return nil, fmt.Errorf("invalid model: more time decoders than encoder layers")
	}
	for idx, dec := range m.decoder {
		if len(saved) == 0 {
			return nil, fmt.Errorf("invalid model: missing skip connection")
		}
		if len(lengths) == 0 {
			return nil, fmt.Errorf("invalid model: missing recorded length")
		}
		// Every decoder pops one recorded length, as the Python loop does,
		// even if the frequency layers ignore the value.
		recorded := lengths[len(lengths)-1]
		lengths = lengths[:len(lengths)-1]
		skip := saved[len(saved)-1]
		saved = saved[:len(saved)-1]
		var pre []float32
		inFreq := x.freq
		if dec.freq {
			x, pre = dec.forwardFreq(x.data, skip.data, x.freq, x.time)
		} else {
			out := dec.forwardTime(x.data, skip.data, x.time, recorded)
			x = &hTensor{data: out, channels: dec.chout, freq: 1, time: len(out) / dec.chout}
		}
		if idx >= offset {
			if len(savedTLen) == 0 {
				return nil, fmt.Errorf("invalid model: missing recorded time length")
			}
			tdec := m.tdecoder[idx-offset]
			lengthT := savedTLen[len(savedTLen)-1]
			savedTLen = savedTLen[:len(savedTLen)-1]
			if tdec.empty {
				// The pre-conv_tr output of the frequency decoder has a
				// single frequency bin; squeeze it as Python does.
				if inFreq != 1 {
					return nil, fmt.Errorf("invalid model: merged decoder with several frequency bins")
				}
				xt = tdec.forwardTime(pre, nil, x.time, lengthT)
			} else {
				if len(savedT) == 0 {
					return nil, fmt.Errorf("invalid model: missing time skip connection")
				}
				skipT := savedT[len(savedT)-1]
				savedT = savedT[:len(savedT)-1]
				xt = tdec.forwardTime(xt, skipT, xtLen, lengthT)
			}
			xtLen = lengthT
		}
	}

	sources := len(m.sources)
	channelsOut := m.cfg.AudioChannels
	if x.channels != sources*channelsOut*2 {
		return nil, fmt.Errorf("invalid model: decoder output has %d channels, expected %d",
			x.channels, sources*channelsOut*2)
	}
	// Undo the magnitude normalization on the predicted spectrogram.
	for i := range x.data {
		x.data[i] = float32(float64(x.data[i])*std + mean)
	}
	waveF := m.ispec(x, work)

	// Time branch output: (sources, channels, work) rescaled.
	if len(xt) != sources*channelsOut*xtLen || xtLen != work {
		return nil, fmt.Errorf("invalid model: time decoder output is %d values at %d samples, expected %d at %d",
			len(xt), xtLen, sources*channelsOut*work, work)
	}
	for i := range xt {
		xt[i] = float32(float64(xt[i])*stdT + meanT)
	}

	out := make([]float32, sources*channelsOut*length)
	for s := 0; s < sources; s++ {
		for c := 0; c < channelsOut; c++ {
			for t := 0; t < length; t++ {
				out[(s*channelsOut+c)*length+t] = xt[(s*channelsOut+c)*work+t] + waveF[(s*channelsOut+c)*work+t]
			}
		}
	}
	return out, nil
}

// maxInt returns the larger of a and b.
func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
