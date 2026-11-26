package demucs

import "fmt"

// This file ports the layers of demucs/hdemucs.py used by HTDemucs:
// HEncLayer, HDecLayer and the DConv residual branch, together with the
// PyTorch state_dict keys they own.

// norm is either a GroupNorm with affine parameters or the identity.
type norm struct {
	groups     int
	channelNum int
	weight     []float32
	bias       []float32
}

func (n *norm) apply(x []float32, batch, channels, spatial int) {
	if n == nil {
		return
	}
	groupNorm(x, batch, channels, spatial, n.groups, n.weight, n.bias, 1e-5)
}

// convWeight holds a convolution weight and its optional bias.
type convWeight struct {
	weight []float32
	bias   []float32
}

// dconvBlock is the DConv residual branch of demucs/demucs.py.
type dconvBlock struct {
	channels int
	layers   []dconvLayer
}

type dconvLayer struct {
	hidden   int
	dilation int
	conv1    convWeight
	norm1    *norm
	conv2    convWeight
	norm2    *norm
	scale    []float32 // LayerScale per channel, along the channel axis
}

func (d *dconvBlock) forward(x []float32, length int) []float32 {
	// x is (C, length); every layer is residual.
	for _, l := range d.layers {
		y := conv1d(x, l.conv1.weight, l.conv1.bias, length, d.channels, l.hidden, 3, 1, l.dilation, l.dilation)
		l.norm1.apply(y, 1, l.hidden, length)
		for i := range y {
			y[i] = gelu(y[i])
		}
		z := conv1d(y, l.conv2.weight, l.conv2.bias, length, l.hidden, 2*d.channels, 1, 1, 0, 1)
		l.norm2.apply(z, 1, 2*d.channels, length)
		// GLU along the channel axis: halves 2C back to C.
		glu := make([]float32, d.channels*length)
		for c := 0; c < d.channels; c++ {
			for t := 0; t < length; t++ {
				glu[c*length+t] = z[c*length+t] * sigmoid32(z[(d.channels+c)*length+t])
			}
		}
		for c := range l.scale {
			s := l.scale[c]
			for t := 0; t < length; t++ {
				glu[c*length+t] *= s
			}
		}
		for i := range x {
			x[i] += glu[i]
		}
	}
	return x
}

func loadDconv(l *stateLoader, prefix string, channels, depth, compress int) (*dconvBlock, error) {
	if compress <= 0 {
		return nil, fmt.Errorf("dconv compress must be positive")
	}
	hidden := channels / compress
	if hidden == 0 {
		return nil, fmt.Errorf("dconv compress %d leaves no hidden channels for %d channels", compress, channels)
	}
	d := &dconvBlock{channels: channels}
	nd := depth
	if nd < 0 {
		nd = -nd
	}
	for i := 0; i < nd; i++ {
		dilation := 1
		if depth > 0 {
			dilation = 1 << uint(i)
		}
		layer := dconvLayer{hidden: hidden, dilation: dilation}
		var err error
		if layer.conv1.weight, err = l.tensor(fmt.Sprintf("%s.layers.%d.0.weight", prefix, i), hidden, channels, 3); err != nil {
			return nil, err
		}
		if layer.conv1.bias, err = l.tensor(fmt.Sprintf("%s.layers.%d.0.bias", prefix, i), hidden); err != nil {
			return nil, err
		}
		gn1w, err := l.tensor(fmt.Sprintf("%s.layers.%d.1.weight", prefix, i), hidden)
		if err != nil {
			return nil, err
		}
		gn1b, err := l.tensor(fmt.Sprintf("%s.layers.%d.1.bias", prefix, i), hidden)
		if err != nil {
			return nil, err
		}
		layer.norm1 = &norm{groups: 1, channelNum: hidden, weight: gn1w, bias: gn1b}
		if layer.conv2.weight, err = l.tensor(fmt.Sprintf("%s.layers.%d.3.weight", prefix, i), 2*channels, hidden, 1); err != nil {
			return nil, err
		}
		if layer.conv2.bias, err = l.tensor(fmt.Sprintf("%s.layers.%d.3.bias", prefix, i), 2*channels); err != nil {
			return nil, err
		}
		gn2w, err := l.tensor(fmt.Sprintf("%s.layers.%d.4.weight", prefix, i), 2*channels)
		if err != nil {
			return nil, err
		}
		gn2b, err := l.tensor(fmt.Sprintf("%s.layers.%d.4.bias", prefix, i), 2*channels)
		if err != nil {
			return nil, err
		}
		layer.norm2 = &norm{groups: 1, channelNum: 2 * channels, weight: gn2w, bias: gn2b}
		if layer.scale, err = l.tensor(fmt.Sprintf("%s.layers.%d.6.scale", prefix, i), channels); err != nil {
			return nil, err
		}
		d.layers = append(d.layers, layer)
	}
	return d, nil
}

// hTensor is a frequency branch activation of shape (channels, freq, time).
type hTensor struct {
	data     []float32
	channels int
	freq     int
	time     int
}

func (h *hTensor) clone() *hTensor {
	out := make([]float32, len(h.data))
	copy(out, h.data)
	return &hTensor{data: out, channels: h.channels, freq: h.freq, time: h.time}
}

// encLayer is HEncLayer from demucs/hdemucs.py, used by both branches.
type encLayer struct {
	freq       bool
	empty      bool
	kernelSize int
	stride     int
	pad        int

	conv  convWeight
	chin  int
	chout int

	norm1         *norm
	rewrite       convWeight
	rewriteKernel int
	rewritePad    int
	norm2         *norm
	dconv         *dconvBlock
}

// loadEncLayer reads the weights of one HEncLayer; kernel, stride and pad are
// the convolution parameters computed by the HTDemucs constructor.
func loadEncLayer(l *stateLoader, prefix string, freq, empty bool, chin, chout, kernel, stride, pad int,
	normEnabled bool, normGroups int, rewrite bool, context int, dconvMode int, dconvDepth, dconvComp int) (*encLayer, error) {
	e := &encLayer{
		freq: freq, empty: empty,
		kernelSize: kernel, stride: stride, pad: pad,
		chin: chin, chout: chout,
	}
	var err error
	if freq {
		e.conv.weight, err = l.tensor(fmt.Sprintf("%s.conv.weight", prefix), chout, chin, kernel, 1)
	} else {
		e.conv.weight, err = l.tensor(fmt.Sprintf("%s.conv.weight", prefix), chout, chin, kernel)
	}
	if err != nil {
		return nil, err
	}
	if e.conv.bias, err = l.tensor(fmt.Sprintf("%s.conv.bias", prefix), chout); err != nil {
		return nil, err
	}
	if empty {
		return e, nil
	}
	if normEnabled {
		w, err := l.tensor(fmt.Sprintf("%s.norm1.weight", prefix), chout)
		if err != nil {
			return nil, err
		}
		b, err := l.tensor(fmt.Sprintf("%s.norm1.bias", prefix), chout)
		if err != nil {
			return nil, err
		}
		e.norm1 = &norm{groups: normGroups, channelNum: chout, weight: w, bias: b}
	}
	if rewrite {
		k := 1 + 2*context
		e.rewriteKernel = k
		e.rewritePad = context
		if freq {
			e.rewrite.weight, err = l.tensor(fmt.Sprintf("%s.rewrite.weight", prefix), 2*chout, chout, k, k)
		} else {
			e.rewrite.weight, err = l.tensor(fmt.Sprintf("%s.rewrite.weight", prefix), 2*chout, chout, k)
		}
		if err != nil {
			return nil, err
		}
		if e.rewrite.bias, err = l.tensor(fmt.Sprintf("%s.rewrite.bias", prefix), 2*chout); err != nil {
			return nil, err
		}
		if normEnabled {
			w, err := l.tensor(fmt.Sprintf("%s.norm2.weight", prefix), 2*chout)
			if err != nil {
				return nil, err
			}
			b, err := l.tensor(fmt.Sprintf("%s.norm2.bias", prefix), 2*chout)
			if err != nil {
				return nil, err
			}
			e.norm2 = &norm{groups: normGroups, channelNum: 2 * chout, weight: w, bias: b}
		}
	}
	if dconvMode&1 != 0 {
		e.dconv, err = loadDconv(l, fmt.Sprintf("%s.dconv", prefix), chout, dconvDepth, dconvComp)
		if err != nil {
			return nil, err
		}
	}
	return e, nil
}

// forwardTime runs the layer over a time branch input of shape (chin, length),
// returning (chout, lengthOut).
func (e *encLayer) forwardTime(x []float32, length int) []float32 {
	le := length
	if le%e.stride != 0 {
		newLe := le + e.stride - le%e.stride
		padded := make([]float32, e.chin*newLe)
		for c := 0; c < e.chin; c++ {
			copy(padded[c*newLe:(c+1)*newLe], x[c*le:(c+1)*le])
		}
		x, le = padded, newLe
	}
	if e.pad != 0 {
		newLe := le + 2*e.pad
		padded := make([]float32, e.chin*newLe)
		for c := 0; c < e.chin; c++ {
			copy(padded[c*newLe+e.pad:c*newLe+e.pad+le], x[c*le:(c+1)*le])
		}
		x, le = padded, newLe
	}
	outLen := (le-e.kernelSize)/e.stride + 1
	y := conv1d(x, e.conv.weight, e.conv.bias, le, e.chin, e.chout, e.kernelSize, e.stride, 0, 1)
	if e.empty {
		return y
	}
	e.norm1.apply(y, 1, e.chout, outLen)
	for i := range y {
		y[i] = gelu(y[i])
	}
	if e.dconv != nil {
		y = e.dconv.forward(y, outLen)
	}
	if e.rewrite.weight != nil {
		r := conv1d(y, e.rewrite.weight, e.rewrite.bias, outLen, e.chout, 2*e.chout, e.rewriteKernel, 1, e.rewritePad, 1)
		e.norm2.apply(r, 1, 2*e.chout, outLen)
		z := make([]float32, e.chout*outLen)
		for c := 0; c < e.chout; c++ {
			for t := 0; t < outLen; t++ {
				z[c*outLen+t] = r[c*outLen+t] * sigmoid32(r[(e.chout+c)*outLen+t])
			}
		}
		return z
	}
	return y
}

// forwardFreq runs the layer over a frequency branch input of shape
// (chin, freq, time). inject may be nil; when set it is the time branch
// activation (chout, time) added right after the convolution, as in
// HEncLayer.forward.
func (e *encLayer) forwardFreq(x []float32, freq, time int, inject []float32) *hTensor {
	y := conv2dFreq(x, e.conv.weight, e.conv.bias, e.chin, freq, time, e.chout, e.kernelSize, e.stride, e.pad)
	freqOut := (freq+2*e.pad-e.kernelSize)/e.stride + 1
	if e.empty {
		return &hTensor{data: y, channels: e.chout, freq: freqOut, time: time}
	}
	if inject != nil {
		if len(inject) != e.chout*time {
			panic("encLayer: inject shape mismatch")
		}
		for c := 0; c < e.chout; c++ {
			for f := 0; f < freqOut; f++ {
				for t := 0; t < time; t++ {
					y[(c*freqOut+f)*time+t] += inject[c*time+t]
				}
			}
		}
	}
	e.norm1.apply(y, 1, e.chout, freqOut*time)
	for i := range y {
		y[i] = gelu(y[i])
	}
	if e.dconv != nil {
		y = dconvOverFreqRows(y, e.dconv, e.chout, freqOut, time)
	}
	if e.rewrite.weight != nil {
		k := e.rewriteKernel
		r := conv2d(y, e.rewrite.weight, e.rewrite.bias, e.chout, freqOut, time, 2*e.chout, k)
		freqMid := freqOut
		e.norm2.apply(r, 1, 2*e.chout, freqMid*time)
		z := make([]float32, e.chout*freqOut*time)
		for c := 0; c < e.chout; c++ {
			for f := 0; f < freqOut; f++ {
				for t := 0; t < time; t++ {
					z[(c*freqOut+f)*time+t] = r[(c*freqMid+f)*time+t] * sigmoid32(r[((e.chout+c)*freqMid+f)*time+t])
				}
			}
		}
		return &hTensor{data: z, channels: e.chout, freq: freqOut, time: time}
	}
	return &hTensor{data: y, channels: e.chout, freq: freqOut, time: time}
}

// dconvOverFreqRows applies the DConv branch to each frequency row of a
// (channels, freq, time) tensor independently over time, mirroring the
// permute/reshape in HEncLayer.forward and HDecLayer.forward.
func dconvOverFreqRows(x []float32, d *dconvBlock, channels, freq, time int) []float32 {
	out := make([]float32, len(x))
	row := make([]float32, channels*time)
	for f := 0; f < freq; f++ {
		for c := 0; c < channels; c++ {
			for t := 0; t < time; t++ {
				row[c*time+t] = x[(c*freq+f)*time+t]
			}
		}
		d.forward(row, time)
		for c := 0; c < channels; c++ {
			for t := 0; t < time; t++ {
				out[(c*freq+f)*time+t] = row[c*time+t]
			}
		}
	}
	return out
}

// decLayer is HDecLayer from demucs/hdemucs.py.
type decLayer struct {
	freq       bool
	empty      bool
	last       bool
	chin       int
	chout      int
	kernelSize int
	stride     int
	pad        int

	convTr        convWeight
	norm2         *norm
	rewrite       convWeight
	rewriteKernel int
	rewritePad    int
	norm1         *norm
	dconv         *dconvBlock
}

func loadDecLayer(l *stateLoader, prefix string, freq, empty, last bool, chin, chout, kernel, stride, pad int,
	normEnabled bool, normGroups int, rewrite bool, context int, dconvMode int, dconvDepth, dconvComp int) (*decLayer, error) {
	d := &decLayer{
		freq: freq, empty: empty, last: last,
		chin: chin, chout: chout,
		kernelSize: kernel, stride: stride, pad: pad,
	}
	var err error
	if freq {
		d.convTr.weight, err = l.tensor(fmt.Sprintf("%s.conv_tr.weight", prefix), chin, chout, kernel, 1)
	} else {
		d.convTr.weight, err = l.tensor(fmt.Sprintf("%s.conv_tr.weight", prefix), chin, chout, kernel)
	}
	if err != nil {
		return nil, err
	}
	if d.convTr.bias, err = l.tensor(fmt.Sprintf("%s.conv_tr.bias", prefix), chout); err != nil {
		return nil, err
	}
	if normEnabled {
		w, err := l.tensor(fmt.Sprintf("%s.norm2.weight", prefix), chout)
		if err != nil {
			return nil, err
		}
		b, err := l.tensor(fmt.Sprintf("%s.norm2.bias", prefix), chout)
		if err != nil {
			return nil, err
		}
		d.norm2 = &norm{groups: normGroups, channelNum: chout, weight: w, bias: b}
	}
	if empty {
		return d, nil
	}
	if rewrite {
		k := 1 + 2*context
		d.rewriteKernel = k
		d.rewritePad = context
		if freq {
			d.rewrite.weight, err = l.tensor(fmt.Sprintf("%s.rewrite.weight", prefix), 2*chin, chin, k, k)
		} else {
			d.rewrite.weight, err = l.tensor(fmt.Sprintf("%s.rewrite.weight", prefix), 2*chin, chin, k)
		}
		if err != nil {
			return nil, err
		}
		if d.rewrite.bias, err = l.tensor(fmt.Sprintf("%s.rewrite.bias", prefix), 2*chin); err != nil {
			return nil, err
		}
		if normEnabled {
			w, err := l.tensor(fmt.Sprintf("%s.norm1.weight", prefix), 2*chin)
			if err != nil {
				return nil, err
			}
			b, err := l.tensor(fmt.Sprintf("%s.norm1.bias", prefix), 2*chin)
			if err != nil {
				return nil, err
			}
			d.norm1 = &norm{groups: normGroups, channelNum: 2 * chin, weight: w, bias: b}
		}
	}
	if dconvMode&2 != 0 {
		d.dconv, err = loadDconv(l, fmt.Sprintf("%s.dconv", prefix), chin, dconvDepth, dconvComp)
		if err != nil {
			return nil, err
		}
	}
	return d, nil
}

// forwardTime decodes a time branch input of shape (chin, inLen) with the
// given skip connection, returning (chout, outLen): the transposed
// convolution output is cropped to the recorded output length, as HDecLayer
// does with its length argument.
func (d *decLayer) forwardTime(x, skip []float32, inLen, outLen int) []float32 {
	if !d.empty {
		for i := range x {
			x[i] += skip[i]
		}
	}
	var y []float32
	if !d.empty {
		if d.rewrite.weight != nil {
			r := conv1d(x, d.rewrite.weight, d.rewrite.bias, inLen, d.chin, 2*d.chin, d.rewriteKernel, 1, d.rewritePad, 1)
			d.norm1.apply(r, 1, 2*d.chin, inLen)
			y = make([]float32, d.chin*inLen)
			for c := 0; c < d.chin; c++ {
				for t := 0; t < inLen; t++ {
					y[c*inLen+t] = r[c*inLen+t] * sigmoid32(r[(d.chin+c)*inLen+t])
				}
			}
		} else {
			y = x
		}
		if d.dconv != nil {
			y = d.dconv.forward(y, inLen)
		}
	} else {
		y = x
	}
	zLen := (inLen-1)*d.stride + d.kernelSize
	z := convTranspose1d(y, d.convTr.weight, d.convTr.bias, d.chin, inLen, d.chout, d.kernelSize, d.stride)
	keep := make([]float32, d.chout*outLen)
	for c := 0; c < d.chout; c++ {
		copy(keep[c*outLen:(c+1)*outLen], z[c*zLen+d.pad:c*zLen+d.pad+outLen])
	}
	d.norm2.apply(keep, 1, d.chout, outLen)
	if !d.last {
		for i := range keep {
			keep[i] = gelu(keep[i])
		}
	}
	return keep
}

// forwardFreq decodes a frequency branch input of shape (chin, freq, time)
// with its skip connection, returning the output and the pre-conv_tr
// activation `pre` used by the merged time branch.
func (d *decLayer) forwardFreq(x, skip []float32, freq, time int) (*hTensor, []float32) {
	if !d.empty {
		for i := range x {
			x[i] += skip[i]
		}
	}
	var y []float32
	if !d.empty {
		if d.rewrite.weight != nil {
			r := conv2d(x, d.rewrite.weight, d.rewrite.bias, d.chin, freq, time, 2*d.chin, d.rewriteKernel)
			freqMid := freq
			d.norm1.apply(r, 1, 2*d.chin, freqMid*time)
			y = make([]float32, d.chin*freqMid*time)
			for c := 0; c < d.chin; c++ {
				for f := 0; f < freqMid; f++ {
					for t := 0; t < time; t++ {
						y[(c*freqMid+f)*time+t] = r[(c*freqMid+f)*time+t] * sigmoid32(r[((d.chin+c)*freqMid+f)*time+t])
					}
				}
			}
			freq = freqMid
		} else {
			y = x
		}
		if d.dconv != nil {
			y = dconvOverFreqRows(y, d.dconv, d.chin, freq, time)
		}
	} else {
		y = x
	}
	pre := y
	z := convTranspose2dFreq(y, d.convTr.weight, d.convTr.bias, d.chin, freq, time, d.chout, d.kernelSize, d.stride)
	freqOut := (freq-1)*d.stride + d.kernelSize
	if d.pad > 0 {
		kept := freqOut - 2*d.pad
		cropped := make([]float32, d.chout*kept*time)
		for c := 0; c < d.chout; c++ {
			for f := 0; f < kept; f++ {
				copy(cropped[(c*kept+f)*time:(c*kept+f+1)*time],
					z[(c*freqOut+d.pad+f)*time:(c*freqOut+d.pad+f+1)*time])
			}
		}
		z = cropped
		freqOut = kept
	}
	d.norm2.apply(z, 1, d.chout, freqOut*time)
	if !d.last {
		for i := range z {
			z[i] = gelu(z[i])
		}
	}
	return &hTensor{data: z, channels: d.chout, freq: freqOut, time: time}, pre
}
