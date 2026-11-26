package demucs

import (
	"fmt"
	"math"
)

// htdemucs is a loaded Hybrid Transformer Demucs model.
type htdemucs struct {
	cfg          htConfig
	encoder      []*encLayer
	tencoder     []*encLayer
	decoder      []*decLayer
	tdecoder     []*decLayer
	freqEmb      *tensor
	freqEmbScale float64
	embScale     float64
	transformer  *crossTransformer

	channelUpsampler    *convParams
	channelDownsampler  *convParams
	channelUpsamplerT   *convParams
	channelDownsamplerT *convParams

	hopLength int
	plan      *fftPlan
}

func ceilDiv(a, b int) int { return (a + b - 1) / b }

// countFreqLayers returns how many encoder layers act on the frequency axis,
// which is also the number of layers in the time branch.
func countFreqLayers(cfg htConfig) int {
	freqs := cfg.NFFT / 2
	count := 0
	for index := 0; index < cfg.Depth; index++ {
		if freqs <= 1 {
			continue
		}
		count++
		if freqs <= cfg.KernelSize {
			freqs = 1
		} else {
			freqs /= cfg.Stride
		}
	}
	return count
}

// buildModel mirrors HTDemucs.__init__, loading the weights of every module it
// creates.
func buildModel(cfg htConfig, l *loader) (*htdemucs, error) {
	m := &htdemucs{
		cfg:          cfg,
		freqEmbScale: cfg.FreqEmb,
		embScale:     cfg.EmbScale,
		hopLength:    cfg.NFFT / 4,
		plan:         newFFTPlan(cfg.NFFT),
	}

	chin := cfg.AudioChannels
	chinZ := chin * 2
	chout := cfg.Channels
	if cfg.ChannelsTime > 0 {
		chout = cfg.ChannelsTime
	}
	choutZ := cfg.Channels
	freqs := cfg.NFFT / 2
	freqLayers := countFreqLayers(cfg)

	for index := 0; index < cfg.Depth; index++ {
		norm := index >= cfg.NormStarts
		freq := freqs > 1
		stride := cfg.Stride
		kernel := cfg.KernelSize
		if !freq {
			kernel = cfg.TimeStride * 2
			stride = cfg.TimeStride
		}
		pad := true
		lastFreq := false
		if freq && freqs <= cfg.KernelSize {
			kernel = freqs
			pad = false
			lastFreq = true
		}
		if lastFreq {
			if chout > choutZ {
				choutZ = chout
			}
			chout = choutZ
		}

		enc := loadEncLayer(l, fmt.Sprintf("encoder.%d", index), encSpec{
			chin: chinZ, chout: choutZ, kernel: kernel, stride: stride,
			freq: freq, pad: pad, norm: norm, rewrite: cfg.Rewrite,
			dconv: cfg.DConvMode&1 != 0, context: cfg.ContextEnc, cfg: cfg,
		})
		m.encoder = append(m.encoder, enc)
		if freq {
			tenc := loadEncLayer(l, fmt.Sprintf("tencoder.%d", len(m.tencoder)), encSpec{
				chin: chin, chout: chout, kernel: cfg.KernelSize, stride: cfg.Stride,
				freq: false, pad: true, norm: norm, rewrite: cfg.Rewrite,
				dconv: cfg.DConvMode&1 != 0, context: cfg.ContextEnc, empty: lastFreq, cfg: cfg,
			})
			m.tencoder = append(m.tencoder, tenc)
		}
		if index == 0 {
			chin = cfg.AudioChannels * len(cfg.Sources)
			chinZ = chin * 2
		}
		dec := loadDecLayer(l, fmt.Sprintf("decoder.%d", cfg.Depth-1-index), decSpec{
			chin: choutZ, chout: chinZ, kernel: kernel, stride: stride,
			freq: freq, pad: pad, norm: norm, rewrite: cfg.Rewrite,
			dconv: cfg.DConvMode&2 != 0, context: cfg.Context, last: index == 0, cfg: cfg,
		})
		m.decoder = append([]*decLayer{dec}, m.decoder...)
		if freq {
			tdecIndex := freqLayers - len(m.tdecoder) - 1
			tdec := loadDecLayer(l, fmt.Sprintf("tdecoder.%d", tdecIndex), decSpec{
				chin: chout, chout: chin, kernel: cfg.KernelSize, stride: cfg.Stride,
				freq: false, pad: true, norm: norm, rewrite: cfg.Rewrite,
				dconv: cfg.DConvMode&2 != 0, context: cfg.Context, empty: lastFreq,
				last: index == 0, cfg: cfg,
			})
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
		if index == 0 && cfg.FreqEmb != 0 {
			m.freqEmb = l.get("freq_emb.embedding.weight", freqs, chinZ)
		}
	}

	transformerChannels := int(math.Round(float64(cfg.Channels) * math.Pow(cfg.Growth, float64(cfg.Depth-1))))
	if cfg.BottomChannels > 0 {
		m.channelUpsampler = loadConv(l, "channel_upsampler", cfg.BottomChannels, transformerChannels, 1)
		m.channelDownsampler = loadConv(l, "channel_downsampler", transformerChannels, cfg.BottomChannels, 1)
		m.channelUpsamplerT = loadConv(l, "channel_upsampler_t", cfg.BottomChannels, transformerChannels, 1)
		m.channelDownsamplerT = loadConv(l, "channel_downsampler_t", transformerChannels, cfg.BottomChannels, 1)
		transformerChannels = cfg.BottomChannels
	}
	if cfg.TLayers > 0 {
		m.transformer = loadTransformer(l, "crosstransformer", transformerChannels, cfg)
	}
	if l.err != nil {
		if len(l.missing) > 1 {
			return nil, fmt.Errorf("%w (and %d more tensors are missing)", l.err, len(l.missing)-1)
		}
		return nil, l.err
	}
	return m, nil
}

type encSpec struct {
	chin, chout, kernel, stride int
	freq, pad, norm, rewrite    bool
	dconv, empty                bool
	context                     int
	cfg                         htConfig
}

func loadConv(l *loader, prefix string, chout, chin, kernel int, extra ...int) *convParams {
	shape := append([]int{chout, chin, kernel}, extra...)
	return &convParams{w: l.get(prefix+".weight", shape...), b: l.vector(prefix+".bias", chout)}
}

func loadConvTranspose(l *loader, prefix string, chin, chout, kernel int, extra ...int) *convParams {
	shape := append([]int{chin, chout, kernel}, extra...)
	return &convParams{w: l.get(prefix+".weight", shape...), b: l.vector(prefix+".bias", chout)}
}

func loadGroupNorm(l *loader, prefix string, groups, channels int, enabled bool) *groupNormParams {
	if !enabled {
		return nil
	}
	return &groupNormParams{
		groups: groups,
		weight: l.vector(prefix+".weight", channels),
		bias:   l.vector(prefix+".bias", channels),
	}
}

func loadDConv(l *loader, prefix string, channels int, cfg htConfig) *dconvBlock {
	hidden := int(float64(channels) / cfg.DConvComp)
	block := &dconvBlock{}
	for d := 0; d < cfg.DConvDepth; d++ {
		dilation := 1 << uint(d)
		base := fmt.Sprintf("%s.layers.%d", prefix, d)
		layer := &dconvLayer{
			dilation: dilation,
			padding:  dilation,
			conv1:    *loadConv(l, base+".0", hidden, channels, 3),
			norm1:    loadGroupNorm(l, base+".1", 1, hidden, true),
			conv2:    *loadConv(l, base+".3", 2*channels, hidden, 1),
			norm2:    loadGroupNorm(l, base+".4", 1, 2*channels, true),
			scale:    l.vector(base+".6.scale", channels),
		}
		block.layers = append(block.layers, layer)
	}
	return block
}

func loadEncLayer(l *loader, prefix string, s encSpec) *encLayer {
	pad := 0
	if s.pad {
		pad = s.kernel / 4
	}
	layer := &encLayer{freq: s.freq, empty: s.empty, stride: s.stride, pad: pad, context: s.context}
	if s.freq {
		layer.conv = *loadConv(l, prefix+".conv", s.chout, s.chin, s.kernel, 1)
	} else {
		layer.conv = *loadConv(l, prefix+".conv", s.chout, s.chin, s.kernel)
	}
	if s.empty {
		return layer
	}
	layer.norm1 = loadGroupNorm(l, prefix+".norm1", s.cfg.NormGroups, s.chout, s.norm)
	if s.rewrite {
		if s.freq {
			layer.rewrite = loadConv(l, prefix+".rewrite", 2*s.chout, s.chout, 1+2*s.context, 1)
		} else {
			layer.rewrite = loadConv(l, prefix+".rewrite", 2*s.chout, s.chout, 1+2*s.context)
		}
		layer.norm2 = loadGroupNorm(l, prefix+".norm2", s.cfg.NormGroups, 2*s.chout, s.norm)
	}
	if s.dconv {
		layer.dconv = loadDConv(l, prefix+".dconv", s.chout, s.cfg)
	}
	return layer
}

type decSpec struct {
	chin, chout, kernel, stride int
	freq, pad, norm, rewrite    bool
	dconv, empty, last          bool
	context                     int
	cfg                         htConfig
}

func loadDecLayer(l *loader, prefix string, s decSpec) *decLayer {
	pad := 0
	if s.pad {
		pad = s.kernel / 4
	}
	layer := &decLayer{
		freq: s.freq, empty: s.empty, last: s.last, chin: s.chin,
		stride: s.stride, pad: pad, context: s.context,
	}
	if s.freq {
		layer.convTr = *loadConvTranspose(l, prefix+".conv_tr", s.chin, s.chout, s.kernel, 1)
	} else {
		layer.convTr = *loadConvTranspose(l, prefix+".conv_tr", s.chin, s.chout, s.kernel)
	}
	layer.norm2 = loadGroupNorm(l, prefix+".norm2", s.cfg.NormGroups, s.chout, s.norm)
	if s.empty {
		return layer
	}
	if s.rewrite {
		if s.freq {
			layer.rewrite = loadConv(l, prefix+".rewrite", 2*s.chin, s.chin, 1+2*s.context, 1)
		} else {
			layer.rewrite = loadConv(l, prefix+".rewrite", 2*s.chin, s.chin, 1+2*s.context)
		}
		layer.norm1 = loadGroupNorm(l, prefix+".norm1", s.cfg.NormGroups, 2*s.chin, s.norm)
	}
	if s.dconv {
		layer.dconv = loadDConv(l, prefix+".dconv", s.chin, s.cfg)
	}
	return layer
}

func loadTransformerLayer(l *loader, prefix string, cross bool, dim int, cfg htConfig) *transformerLayer {
	hidden := int(float64(dim) * cfg.THiddenScale)
	attnPrefix := prefix + ".self_attn"
	if cross {
		attnPrefix = prefix + ".cross_attn"
	}
	layer := &transformerLayer{
		cross:     cross,
		normFirst: cfg.TNormFirst,
		dim:       dim,
		attn: &attention{
			heads:    cfg.THeads,
			dim:      dim,
			inProjW:  l.get(attnPrefix+".in_proj_weight", 3*dim, dim),
			inProjB:  l.vector(attnPrefix+".in_proj_bias", 3*dim),
			outProjW: l.get(attnPrefix+".out_proj.weight", dim, dim),
			outProjB: l.vector(attnPrefix+".out_proj.bias", dim),
		},
		ff: &feedForward{
			linear1: *loadLinear(l, prefix+".linear1", hidden, dim),
			linear2: *loadLinear(l, prefix+".linear2", dim, hidden),
			gelu:    cfg.TGelu,
		},
	}
	layer.norm1 = loadLayerNorm(l, prefix+".norm1", dim)
	layer.norm2 = loadLayerNorm(l, prefix+".norm2", dim)
	if cross {
		layer.norm3 = loadLayerNorm(l, prefix+".norm3", dim)
	}
	if cfg.TNormFirst && cfg.TNormOut != 0 {
		layer.normOut = &tokenGroupNormParams{
			groups: cfg.TNormOut,
			weight: l.vector(prefix+".norm_out.weight", dim),
			bias:   l.vector(prefix+".norm_out.bias", dim),
		}
	}
	if cfg.TLayerScale {
		layer.gamma1 = l.vector(prefix+".gamma_1.scale", dim)
		layer.gamma2 = l.vector(prefix+".gamma_2.scale", dim)
	}
	return layer
}

func loadLinear(l *loader, prefix string, out, in int) *convParams {
	return &convParams{w: l.get(prefix+".weight", out, in), b: l.vector(prefix+".bias", out)}
}

func loadLayerNorm(l *loader, prefix string, dim int) *layerNormParams {
	return &layerNormParams{
		weight: l.vector(prefix+".weight", dim),
		bias:   l.vector(prefix+".bias", dim),
	}
}

func loadTransformer(l *loader, prefix string, dim int, cfg htConfig) *crossTransformer {
	if cfg.THeads <= 0 || dim%cfg.THeads != 0 {
		l.fail(fmt.Errorf("the transformer has %d channels, which %d heads cannot split", dim, cfg.THeads))
		return nil
	}
	t := &crossTransformer{
		dim:            dim,
		numLayers:      cfg.TLayers,
		maxPeriod:      cfg.TMaxPeriod,
		weightPosEmbed: cfg.TWeightPosEmbed,
	}
	if cfg.TCrossFirst {
		t.classicParity = 1
	}
	switch {
	case cfg.TNormIn:
		t.normIn = loadLayerNorm(l, prefix+".norm_in", dim)
		t.normInT = loadLayerNorm(l, prefix+".norm_in_t", dim)
	case cfg.TNormInGroup != 0:
		t.normInGroup = &tokenGroupNormParams{
			groups: cfg.TNormInGroup,
			weight: l.vector(prefix+".norm_in.weight", dim),
			bias:   l.vector(prefix+".norm_in.bias", dim),
		}
		t.normInGroupT = &tokenGroupNormParams{
			groups: cfg.TNormInGroup,
			weight: l.vector(prefix+".norm_in_t.weight", dim),
			bias:   l.vector(prefix+".norm_in_t.bias", dim),
		}
	}
	for idx := 0; idx < cfg.TLayers; idx++ {
		cross := idx%2 != t.classicParity
		t.layers = append(t.layers, loadTransformerLayer(l, fmt.Sprintf("%s.layers.%d", prefix, idx), cross, dim, cfg))
		t.layersT = append(t.layersT, loadTransformerLayer(l, fmt.Sprintf("%s.layers_t.%d", prefix, idx), cross, dim, cfg))
	}
	return t
}

// spec ports HTDemucs._spec. The returned tensor holds the real part of
// channel c at index 2*c and its imaginary part at index 2*c+1, which is the
// complex as channels magnitude used by the model.
func (m *htdemucs) spec(x *tensor) *tensor {
	hop := m.hopLength
	nfft := m.cfg.NFFT
	channels, length := x.shape[0], x.shape[1]
	frames := ceilDiv(length, hop)
	pad := hop / 2 * 3
	padded := padReflect1d(x.data, channels, length, pad, pad+frames*hop-length)
	full := stft(padded, channels, 2*pad+frames*hop, nfft, hop, m.plan)

	out := newTensor(2*channels, nfft/2, frames)
	for c := 0; c < 2*channels; c++ {
		for f := 0; f < nfft/2; f++ {
			copy(out.row(c, f), full.row(c, f)[2:2+frames])
		}
	}
	return out
}

// ispec ports HTDemucs._ispec.
func (m *htdemucs) ispec(z *tensor, length int) *tensor {
	hop := m.hopLength
	channels := z.shape[0]
	bins := z.shape[1]
	frames := z.shape[2]
	padded := newTensor(channels, bins+1, frames+4)
	for c := 0; c < channels; c++ {
		for f := 0; f < bins; f++ {
			copy(padded.row(c, f)[2:], z.row(c, f))
		}
	}
	pad := hop / 2 * 3
	total := hop*ceilDiv(length, hop) + 2*pad
	wave := istft(padded, hop, total, m.plan)
	return trimTime(wave, pad, length)
}

// meanStd returns the mean and the unbiased standard deviation of the data.
func meanStd(data []float32) (float64, float64) {
	var sum float64
	for _, v := range data {
		sum += float64(v)
	}
	n := float64(len(data))
	mean := sum / n
	var variance float64
	for _, v := range data {
		d := float64(v) - mean
		variance += d * d
	}
	if n > 1 {
		variance /= n - 1
	}
	return mean, math.Sqrt(variance)
}

// forward runs the model over a (channels, length) mix and returns the
// estimated sources as a (sources, channels, length) tensor.
func (m *htdemucs) forward(mix *tensor) (*tensor, error) {
	cfg := m.cfg
	channels := mix.shape[0]
	length := mix.shape[1]
	trainingLength := length
	lengthPrePad := 0
	if cfg.UseTrainSegment {
		trainingLength = cfg.trainingLength()
		if length > trainingLength {
			return nil, fmt.Errorf("given length %d is longer than training length %d", length, trainingLength)
		}
		if length < trainingLength {
			lengthPrePad = length
			mix = &tensor{
				shape: []int{channels, trainingLength},
				data:  padConstant1d(mix.data, channels, length, 0, trainingLength-length),
			}
		}
	}

	x := m.spec(mix)
	mean, std := meanStd(x.data)
	for i, v := range x.data {
		x.data[i] = float32((float64(v) - mean) / (1e-5 + std))
	}

	xt := mix.clone()
	meanT, stdT := meanStd(xt.data)
	for i, v := range xt.data {
		xt.data[i] = float32((float64(v) - meanT) / (1e-5 + stdT))
	}

	var saved, savedT []*tensor
	var lengths, lengthsT []int
	for idx, enc := range m.encoder {
		lengths = append(lengths, x.dim(-1))
		var inject *tensor
		if idx < len(m.tencoder) {
			lengthsT = append(lengthsT, xt.dim(-1))
			tenc := m.tencoder[idx]
			xt = tenc.forward(xt, nil)
			if !tenc.empty {
				savedT = append(savedT, xt)
			} else {
				inject = xt
			}
		}
		x = enc.forward(x, inject)
		if idx == 0 && m.freqEmb != nil {
			scale := float32(m.freqEmbScale * m.embScale)
			for c := 0; c < x.shape[0]; c++ {
				for f := 0; f < x.shape[1]; f++ {
					value := scale * m.freqEmb.row(f)[c]
					row := x.row(c, f)
					for i := range row {
						row[i] += value
					}
				}
			}
		}
		saved = append(saved, x)
	}

	if m.transformer != nil {
		if cfg.BottomChannels > 0 {
			freqs, time := x.shape[1], x.shape[2]
			flat := conv1d(x.reshape(x.shape[0], freqs*time), m.channelUpsampler.w, m.channelUpsampler.b, 1, 0, 1)
			x = flat.reshape(cfg.BottomChannels, freqs, time)
			xt = conv1d(xt, m.channelUpsamplerT.w, m.channelUpsamplerT.b, 1, 0, 1)
		}
		x, xt = m.transformer.forward(x, xt)
		if cfg.BottomChannels > 0 {
			freqs, time := x.shape[1], x.shape[2]
			flat := conv1d(x.reshape(x.shape[0], freqs*time), m.channelDownsampler.w, m.channelDownsampler.b, 1, 0, 1)
			x = flat.reshape(flat.shape[0], freqs, time)
			xt = conv1d(xt, m.channelDownsamplerT.w, m.channelDownsamplerT.b, 1, 0, 1)
		}
	}

	offset := cfg.Depth - len(m.tdecoder)
	for idx, dec := range m.decoder {
		skip := saved[len(saved)-1]
		saved = saved[:len(saved)-1]
		skipLength := lengths[len(lengths)-1]
		lengths = lengths[:len(lengths)-1]
		var pre *tensor
		x, pre = dec.forward(x, skip, skipLength)
		if idx >= offset {
			tdec := m.tdecoder[idx-offset]
			lengthT := lengthsT[len(lengthsT)-1]
			lengthsT = lengthsT[:len(lengthsT)-1]
			if tdec.empty {
				if pre.shape[1] != 1 {
					return nil, fmt.Errorf("expected a single frequency before the time branch, got %d", pre.shape[1])
				}
				xt, _ = tdec.forward(pre.reshape(pre.shape[0], pre.shape[2]), nil, lengthT)
			} else {
				skipT := savedT[len(savedT)-1]
				savedT = savedT[:len(savedT)-1]
				xt, _ = tdec.forward(xt, skipT, lengthT)
			}
		}
	}

	sources := len(cfg.Sources)
	for i, v := range x.data {
		x.data[i] = float32(float64(v)*std + mean)
	}
	spec := m.ispec(x, trainingLength)

	out := newTensor(sources, cfg.AudioChannels, trainingLength)
	for i := range out.data {
		out.data[i] = float32(float64(xt.data[i])*stdT + meanT)
	}
	for i, v := range spec.data {
		out.data[i] += v
	}
	if lengthPrePad > 0 {
		trimmed := newTensor(sources, cfg.AudioChannels, lengthPrePad)
		for c := 0; c < sources*cfg.AudioChannels; c++ {
			copy(trimmed.data[c*lengthPrePad:(c+1)*lengthPrePad], out.data[c*trainingLength:c*trainingLength+lengthPrePad])
		}
		out = trimmed
	}
	return out, nil
}
