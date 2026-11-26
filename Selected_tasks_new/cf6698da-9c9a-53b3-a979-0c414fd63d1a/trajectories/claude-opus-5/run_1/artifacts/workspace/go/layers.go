package demucs

// convParams holds the weight and bias of a convolution.
type convParams struct {
	w *tensor
	b []float32
}

// groupNormParams holds the affine parameters of a nn.GroupNorm.
type groupNormParams struct {
	groups int
	weight []float32
	bias   []float32
}

// apply normalizes a tensor whose first axis is the channel axis, in place.
func (g *groupNormParams) apply(t *tensor) {
	if g == nil {
		return
	}
	channels := t.shape[0]
	groupNorm(t.data, channels, len(t.data)/channels, g.groups, g.weight, g.bias)
}

// dconvLayer is one residual branch of demucs.demucs.DConv.
type dconvLayer struct {
	conv1    convParams
	norm1    *groupNormParams
	conv2    convParams
	norm2    *groupNormParams
	scale    []float32
	dilation int
	padding  int
}

type dconvBlock struct {
	layers []*dconvLayer
}

// applyOne runs the residual branches over a (channels, length) tensor in place.
func (d *dconvBlock) applyOne(x *tensor) {
	channels := x.shape[0]
	length := x.shape[1]
	for _, layer := range d.layers {
		y := conv1d(x, layer.conv1.w, layer.conv1.b, 1, layer.padding, layer.dilation)
		layer.norm1.apply(y)
		geluSlice(y.data)
		z := conv1d(y, layer.conv2.w, layer.conv2.b, 1, 0, 1)
		layer.norm2.apply(z)
		g := glu(z)
		for c := 0; c < channels; c++ {
			scale := layer.scale[c]
			dst := x.data[c*length : (c+1)*length]
			src := g.data[c*length : (c+1)*length]
			for i, v := range src {
				dst[i] += scale * v
			}
		}
	}
}

// applyBatch runs the residual branches over a (batch, channels, length)
// tensor in place.
func (d *dconvBlock) applyBatch(x *tensor) {
	batch, channels, length := x.shape[0], x.shape[1], x.shape[2]
	if batch == 1 {
		d.applyOne(x.reshape(channels, length))
		return
	}
	stride := channels * length
	parallelFor(batch, func(start, end int) {
		for b := start; b < end; b++ {
			view := &tensor{shape: []int{channels, length}, data: x.data[b*stride : (b+1)*stride]}
			d.applyOne(view)
		}
	})
}

// permuteToBatch turns a (channels, freqs, frames) tensor into the
// (freqs, channels, frames) layout the DConv branch works on.
func permuteToBatch(x *tensor) *tensor {
	channels, freqs, frames := x.shape[0], x.shape[1], x.shape[2]
	out := newTensor(freqs, channels, frames)
	for c := 0; c < channels; c++ {
		for f := 0; f < freqs; f++ {
			copy(out.row(f, c), x.row(c, f))
		}
	}
	return out
}

// permuteFromBatch is the inverse of permuteToBatch.
func permuteFromBatch(x *tensor) *tensor {
	freqs, channels, frames := x.shape[0], x.shape[1], x.shape[2]
	out := newTensor(channels, freqs, frames)
	for f := 0; f < freqs; f++ {
		for c := 0; c < channels; c++ {
			copy(out.row(c, f), x.row(f, c))
		}
	}
	return out
}

// encLayer ports demucs.hdemucs.HEncLayer.
type encLayer struct {
	freq    bool
	empty   bool
	stride  int
	pad     int
	context int
	conv    convParams
	norm1   *groupNormParams
	rewrite *convParams
	norm2   *groupNormParams
	dconv   *dconvBlock
}

func (l *encLayer) forward(x, inject *tensor) *tensor {
	if !l.freq && x.rank() == 3 {
		x = x.reshape(x.shape[0]*x.shape[1], x.shape[2])
	}
	if !l.freq {
		length := x.shape[1]
		if length%l.stride != 0 {
			extra := l.stride - length%l.stride
			x = &tensor{
				shape: []int{x.shape[0], length + extra},
				data:  padConstant1d(x.data, x.shape[0], length, 0, extra),
			}
		}
	}
	var y *tensor
	if l.freq {
		y = conv2dFreq(x, l.conv.w, l.conv.b, l.stride, l.pad)
	} else {
		y = conv1d(x, l.conv.w, l.conv.b, l.stride, l.pad, 1)
	}
	if l.empty {
		return y
	}
	if inject != nil {
		addInject(y, inject)
	}
	l.norm1.apply(y)
	geluSlice(y.data)
	if l.dconv != nil {
		if l.freq {
			batched := permuteToBatch(y)
			l.dconv.applyBatch(batched)
			y = permuteFromBatch(batched)
		} else {
			l.dconv.applyBatch(y.reshape(1, y.shape[0], y.shape[1]))
		}
	}
	if l.rewrite == nil {
		return y
	}
	var z *tensor
	if l.freq {
		z = conv2dFreq(y, l.rewrite.w, l.rewrite.b, 1, l.context)
	} else {
		z = conv1d(y, l.rewrite.w, l.rewrite.b, 1, l.context, 1)
	}
	l.norm2.apply(z)
	return glu(z)
}

// addInject adds the time branch output to the frequency branch, broadcasting
// over the frequency axis.
func addInject(y, inject *tensor) {
	if y.rank() == 2 {
		for i, v := range inject.data {
			y.data[i] += v
		}
		return
	}
	channels, freqs := y.shape[0], y.shape[1]
	for c := 0; c < channels; c++ {
		src := inject.row(c)
		for f := 0; f < freqs; f++ {
			dst := y.row(c, f)
			for i, v := range src {
				dst[i] += v
			}
		}
	}
}

// decLayer ports demucs.hdemucs.HDecLayer.
type decLayer struct {
	freq    bool
	empty   bool
	last    bool
	chin    int
	stride  int
	pad     int
	context int
	convTr  convParams
	norm2   *groupNormParams
	rewrite *convParams
	norm1   *groupNormParams
	dconv   *dconvBlock
}

func (l *decLayer) forward(x, skip *tensor, length int) (*tensor, *tensor) {
	if l.freq && x.rank() == 2 {
		x = x.reshape(l.chin, x.shape[0]/l.chin, x.shape[1])
	}
	var y *tensor
	if !l.empty {
		y = x.clone()
		for i, v := range skip.data {
			y.data[i] += v
		}
		if l.rewrite != nil {
			var r *tensor
			if l.freq {
				r = conv2dFreq(y, l.rewrite.w, l.rewrite.b, 1, l.context)
			} else {
				r = conv1d(y, l.rewrite.w, l.rewrite.b, 1, l.context, 1)
			}
			l.norm1.apply(r)
			y = glu(r)
		}
		if l.dconv != nil {
			if l.freq {
				batched := permuteToBatch(y)
				l.dconv.applyBatch(batched)
				y = permuteFromBatch(batched)
			} else {
				l.dconv.applyBatch(y.reshape(1, y.shape[0], y.shape[1]))
			}
		}
	} else {
		y = x
	}
	var z *tensor
	if l.freq {
		z = convTranspose2dFreq(y, l.convTr.w, l.convTr.b, l.stride)
	} else {
		z = convTranspose1d(y, l.convTr.w, l.convTr.b, l.stride)
	}
	l.norm2.apply(z)
	if l.freq {
		if l.pad > 0 {
			z = trimFreq(z, l.pad)
		}
	} else {
		z = trimTime(z, l.pad, length)
	}
	if !l.last {
		geluSlice(z.data)
	}
	return z, y
}

// trimFreq removes pad frequencies on both sides of a (channels, freqs, frames)
// tensor.
func trimFreq(x *tensor, pad int) *tensor {
	channels, freqs, frames := x.shape[0], x.shape[1], x.shape[2]
	out := newTensor(channels, freqs-2*pad, frames)
	for c := 0; c < channels; c++ {
		for f := pad; f < freqs-pad; f++ {
			copy(out.row(c, f-pad), x.row(c, f))
		}
	}
	return out
}

// trimTime keeps length samples starting at offset of a (channels, frames)
// tensor.
func trimTime(x *tensor, offset, length int) *tensor {
	channels, frames := x.shape[0], x.shape[1]
	out := newTensor(channels, length)
	for c := 0; c < channels; c++ {
		copy(out.row(c), x.data[c*frames+offset:c*frames+offset+length])
	}
	return out
}
