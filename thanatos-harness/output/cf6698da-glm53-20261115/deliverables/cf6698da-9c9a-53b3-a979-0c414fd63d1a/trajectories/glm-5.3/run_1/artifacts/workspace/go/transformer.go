package demucs

import (
	"fmt"
	"math"
)

// This file ports the CrossTransformerEncoder of demucs/transformer.py used by
// HTDemucs, including the classic (self attention) and cross attention
// encoder layers, the sinusoidal position embeddings (1D for the time branch,
// 2D for the frequency branch) and PyTorch's MultiheadAttention.

// multiheadAttention is torch.nn.MultiheadAttention with batch_first=True.
type multiheadAttention struct {
	dim   int
	heads int
	inW   []float32 // (3*dim, dim)
	inB   []float32 // (3*dim,)
	outW  []float32 // (dim, dim)
	outB  []float32 // (dim,)
	// Transposed views of the weights, as (in, out) row major matrices, so
	// that the projections run as plain matrix products.
	qwt []float32
	kwt []float32
	vwt []float32
	owt []float32
}

func loadMultiheadAttention(l *stateLoader, prefix string, dim, heads int) (*multiheadAttention, error) {
	a := &multiheadAttention{dim: dim, heads: heads}
	var err error
	if a.inW, err = l.tensor(fmt.Sprintf("%s.in_proj_weight", prefix), 3*dim, dim); err != nil {
		return nil, err
	}
	if a.inB, err = l.tensor(fmt.Sprintf("%s.in_proj_bias", prefix), 3*dim); err != nil {
		return nil, err
	}
	if a.outW, err = l.tensor(fmt.Sprintf("%s.out_proj.weight", prefix), dim, dim); err != nil {
		return nil, err
	}
	if a.outB, err = l.tensor(fmt.Sprintf("%s.out_proj.bias", prefix), dim); err != nil {
		return nil, err
	}
	a.qwt = transposeSquare(a.inW[0 : dim*dim])
	a.kwt = transposeSquare(a.inW[dim*dim : 2*dim*dim])
	a.vwt = transposeSquare(a.inW[2*dim*dim : 3*dim*dim])
	a.owt = transposeSquare(a.outW)
	return a, nil
}

// transposeSquare transposes a square matrix stored row major.
func transposeSquare(w []float32) []float32 {
	n := 1
	for n*n < len(w) {
		n++
	}
	if n*n != len(w) {
		panic("transposeSquare: not a square matrix")
	}
	out := make([]float32, len(w))
	for i := 0; i < n; i++ {
		for j := 0; j < n; j++ {
			out[j*n+i] = w[i*n+j]
		}
	}
	return out
}

// project applies one slice of the input projection (0=q, 1=k, 2=v).
func (a *multiheadAttention) project(x []float32, n int, which int) []float32 {
	out := make([]float32, n*a.dim)
	// y = x @ W^T + b, with W the (dim, dim) block of in_proj_weight.
	w := [][]float32{a.qwt, a.kwt, a.vwt}[which]
	b := a.inB[which*a.dim : (which+1)*a.dim]
	matmul(x, w, out, b, n, a.dim, a.dim)
	return out
}

// forward computes the attention of query q (nq, dim) against key/value k
// (nk, dim), returning (nq, dim).
func (a *multiheadAttention) forward(q, k []float32, nq, nk int) []float32 {
	dim := a.dim
	heads := a.heads
	hd := dim / heads
	scale := 1 / math.Sqrt(float64(hd))

	qp := a.project(q, nq, 0)
	kp := a.project(k, nk, 1)
	vp := a.project(k, nk, 2)

	out := make([]float32, nq*dim)
	scores := make([]float32, nq*nk)
	kt := make([]float32, nk*hd)
	vh := make([]float32, nk*hd)
	head := make([]float32, nq*hd)

	for h := 0; h < heads; h++ {
		for i := 0; i < nq; i++ {
			copy(head[i*hd:(i+1)*hd], qp[i*dim+h*hd:i*dim+(h+1)*hd])
		}
		for i := 0; i < nk; i++ {
			for j := 0; j < hd; j++ {
				kt[j*nk+i] = kp[i*dim+h*hd+j]
				vh[i*hd+j] = vp[i*dim+h*hd+j]
			}
		}
		matmul(head, kt, scores, nil, nq, hd, nk)
		for i := range scores {
			scores[i] = float32(float64(scores[i]) * scale)
		}
		// Softmax over the key axis, with the maximum subtracted as torch does.
		for i := 0; i < nq; i++ {
			row := scores[i*nk : (i+1)*nk]
			max := row[0]
			for _, v := range row[1:] {
				if v > max {
					max = v
				}
			}
			sum := float64(0)
			for j := range row {
				row[j] = float32(math.Exp(float64(row[j]) - float64(max)))
				sum += float64(row[j])
			}
			for j := range row {
				row[j] = float32(float64(row[j]) / sum)
			}
		}
		oh := make([]float32, nq*hd)
		matmul(scores, vh, oh, nil, nq, nk, hd)
		for i := 0; i < nq; i++ {
			copy(out[i*dim+h*hd:i*dim+(h+1)*hd], oh[i*hd:(i+1)*hd])
		}
	}
	proj := make([]float32, nq*dim)
	matmul(out, a.owt, proj, a.outB, nq, dim, dim)
	return proj
}

// transformerLinear is an nn.Linear of the transformer feed forward block.
type transformerLinear struct {
	wt []float32 // (in, out), the transposed weight
	b  []float32
}

func (t *transformerLinear) forward(x []float32, n int) []float32 {
	outDim := len(t.b)
	inDim := len(t.wt) / outDim
	out := make([]float32, n*outDim)
	matmul(x, t.wt, out, t.b, n, inDim, outDim)
	return out
}

// affineNorm is a LayerNorm over the last axis, a GroupNorm over the
// (token, channel) axes (MyGroupNorm) or the identity.
type affineNorm struct {
	kind     int
	groups   int
	channels int
	w        []float32
	b        []float32
}

const (
	normIdentity = iota
	normLayer
	normGroup
)

// applyLast normalizes an activation of shape (nTokens, dim).
func (n *affineNorm) applyLast(x []float32, nTokens, dim int) {
	switch n.kind {
	case normLayer:
		layerNorm(x, dim, nTokens*dim, n.w, n.b, 1e-5)
	case normGroup:
		groupNormLast(x, nTokens, dim, n.groups, n.w, n.b, 1e-5)
	}
}

// classicLayer is MyTransformerEncoderLayer: a pre or post norm
// nn.TransformerEncoderLayer with LayerScale and an optional final GroupNorm.
type classicLayer struct {
	dim       int
	normFirst bool
	norm1     affineNorm
	norm2     affineNorm
	normOut   *affineNorm
	gamma1    []float32
	gamma2    []float32
	selfAttn  *multiheadAttention
	linear1   transformerLinear
	linear2   transformerLinear
	useGelu   bool
}

// crossLayer is CrossTransformerEncoderLayer from demucs/transformer.py.
type crossLayer struct {
	dim       int
	normFirst bool
	norm1     affineNorm
	norm2     affineNorm
	norm3     affineNorm
	normOut   *affineNorm
	gamma1    []float32
	gamma2    []float32
	crossAttn *multiheadAttention
	linear1   transformerLinear
	linear2   transformerLinear
	useGelu   bool
}

func loadAffine(l *stateLoader, prefix string, kind int, dim, groups int) (affineNorm, error) {
	n := affineNorm{kind: kind, groups: groups, channels: dim}
	if kind == normIdentity {
		return n, nil
	}
	var err error
	if n.w, err = l.tensor(fmt.Sprintf("%s.weight", prefix), dim); err != nil {
		return n, err
	}
	if n.b, err = l.tensor(fmt.Sprintf("%s.bias", prefix), dim); err != nil {
		return n, err
	}
	return n, nil
}

func loadGroupOut(l *stateLoader, prefix string, dim int) (*affineNorm, error) {
	g := &affineNorm{kind: normGroup, groups: 1, channels: dim}
	var err error
	if g.w, err = l.tensor(fmt.Sprintf("%s.weight", prefix), dim); err != nil {
		return nil, err
	}
	if g.b, err = l.tensor(fmt.Sprintf("%s.bias", prefix), dim); err != nil {
		return nil, err
	}
	return g, nil
}

func loadLinear(l *stateLoader, prefix string, outDim, inDim int) (transformerLinear, error) {
	var t transformerLinear
	w, err := l.tensor(fmt.Sprintf("%s.weight", prefix), outDim, inDim)
	if err != nil {
		return t, err
	}
	if t.b, err = l.tensor(fmt.Sprintf("%s.bias", prefix), outDim); err != nil {
		return t, err
	}
	t.wt = make([]float32, len(w))
	for o := 0; o < outDim; o++ {
		for i := 0; i < inDim; i++ {
			t.wt[i*outDim+o] = w[o*inDim+i]
		}
	}
	return t, nil
}

func loadClassicLayer(l *stateLoader, prefix string, dim, heads, hidden int, normFirst, normOut, layerScale, useGelu bool) (*classicLayer, error) {
	c := &classicLayer{dim: dim, normFirst: normFirst, useGelu: useGelu}
	var err error
	if c.norm1, err = loadAffine(l, fmt.Sprintf("%s.norm1", prefix), normLayer, dim, 1); err != nil {
		return nil, err
	}
	if c.norm2, err = loadAffine(l, fmt.Sprintf("%s.norm2", prefix), normLayer, dim, 1); err != nil {
		return nil, err
	}
	if normFirst && normOut {
		if c.normOut, err = loadGroupOut(l, fmt.Sprintf("%s.norm_out", prefix), dim); err != nil {
			return nil, err
		}
	}
	if layerScale {
		if c.gamma1, err = l.tensor(fmt.Sprintf("%s.gamma_1.scale", prefix), dim); err != nil {
			return nil, err
		}
		if c.gamma2, err = l.tensor(fmt.Sprintf("%s.gamma_2.scale", prefix), dim); err != nil {
			return nil, err
		}
	}
	if c.selfAttn, err = loadMultiheadAttention(l, fmt.Sprintf("%s.self_attn", prefix), dim, heads); err != nil {
		return nil, err
	}
	if c.linear1, err = loadLinear(l, fmt.Sprintf("%s.linear1", prefix), hidden, dim); err != nil {
		return nil, err
	}
	if c.linear2, err = loadLinear(l, fmt.Sprintf("%s.linear2", prefix), dim, hidden); err != nil {
		return nil, err
	}
	return c, nil
}

func loadCrossLayer(l *stateLoader, prefix string, dim, heads, hidden int, normFirst, normOut, layerScale, useGelu bool) (*crossLayer, error) {
	c := &crossLayer{dim: dim, normFirst: normFirst, useGelu: useGelu}
	var err error
	if c.norm1, err = loadAffine(l, fmt.Sprintf("%s.norm1", prefix), normLayer, dim, 1); err != nil {
		return nil, err
	}
	if c.norm2, err = loadAffine(l, fmt.Sprintf("%s.norm2", prefix), normLayer, dim, 1); err != nil {
		return nil, err
	}
	if c.norm3, err = loadAffine(l, fmt.Sprintf("%s.norm3", prefix), normLayer, dim, 1); err != nil {
		return nil, err
	}
	if normFirst && normOut {
		if c.normOut, err = loadGroupOut(l, fmt.Sprintf("%s.norm_out", prefix), dim); err != nil {
			return nil, err
		}
	}
	if layerScale {
		if c.gamma1, err = l.tensor(fmt.Sprintf("%s.gamma_1.scale", prefix), dim); err != nil {
			return nil, err
		}
		if c.gamma2, err = l.tensor(fmt.Sprintf("%s.gamma_2.scale", prefix), dim); err != nil {
			return nil, err
		}
	}
	if c.crossAttn, err = loadMultiheadAttention(l, fmt.Sprintf("%s.cross_attn", prefix), dim, heads); err != nil {
		return nil, err
	}
	if c.linear1, err = loadLinear(l, fmt.Sprintf("%s.linear1", prefix), hidden, dim); err != nil {
		return nil, err
	}
	if c.linear2, err = loadLinear(l, fmt.Sprintf("%s.linear2", prefix), dim, hidden); err != nil {
		return nil, err
	}
	return c, nil
}

func scaleInPlace(x []float32, scale []float32, tokens, dim int) {
	for i := 0; i < tokens; i++ {
		row := x[i*dim : (i+1)*dim]
		for j := range scale {
			row[j] *= scale[j]
		}
	}
}

func activate(x []float32, useGelu bool) {
	for i := range x {
		if useGelu {
			x[i] = gelu(x[i])
		} else if x[i] < 0 {
			x[i] = 0
		}
	}
}

func (c *classicLayer) feedForward(x []float32, n int) []float32 {
	h := c.linear1.forward(x, n)
	activate(h, c.useGelu)
	return c.linear2.forward(h, n)
}

func (c *crossLayer) feedForward(x []float32, n int) []float32 {
	h := c.linear1.forward(x, n)
	activate(h, c.useGelu)
	return c.linear2.forward(h, n)
}

func (c *classicLayer) forward(x []float32, n int) []float32 {
	dim := c.dim
	if c.normFirst {
		h := make([]float32, n*dim)
		copy(h, x)
		c.norm1.applyLast(h, n, dim)
		attn := c.selfAttn.forward(h, h, n, n)
		if c.gamma1 != nil {
			scaleInPlace(attn, c.gamma1, n, dim)
		}
		for i := range x {
			x[i] += attn[i]
		}
		copy(h, x)
		c.norm2.applyLast(h, n, dim)
		ff := c.feedForward(h, n)
		if c.gamma2 != nil {
			scaleInPlace(ff, c.gamma2, n, dim)
		}
		for i := range x {
			x[i] += ff[i]
		}
		if c.normOut != nil {
			c.normOut.applyLast(x, n, dim)
		}
		return x
	}
	attn := c.selfAttn.forward(x, x, n, n)
	if c.gamma1 != nil {
		scaleInPlace(attn, c.gamma1, n, dim)
	}
	for i := range x {
		x[i] += attn[i]
	}
	c.norm1.applyLast(x, n, dim)
	ff := c.feedForward(x, n)
	if c.gamma2 != nil {
		scaleInPlace(ff, c.gamma2, n, dim)
	}
	for i := range x {
		x[i] += ff[i]
	}
	c.norm2.applyLast(x, n, dim)
	return x
}

func (c *crossLayer) forward(x, k []float32, nx, nk int) []float32 {
	dim := c.dim
	if c.normFirst {
		qn := make([]float32, nx*dim)
		copy(qn, x)
		c.norm1.applyLast(qn, nx, dim)
		kn := make([]float32, nk*dim)
		copy(kn, k)
		c.norm2.applyLast(kn, nk, dim)
		attn := c.crossAttn.forward(qn, kn, nx, nk)
		if c.gamma1 != nil {
			scaleInPlace(attn, c.gamma1, nx, dim)
		}
		for i := range x {
			x[i] += attn[i]
		}
		h2 := make([]float32, nx*dim)
		copy(h2, x)
		c.norm3.applyLast(h2, nx, dim)
		ff := c.feedForward(h2, nx)
		if c.gamma2 != nil {
			scaleInPlace(ff, c.gamma2, nx, dim)
		}
		for i := range x {
			x[i] += ff[i]
		}
		if c.normOut != nil {
			c.normOut.applyLast(x, nx, dim)
		}
		return x
	}
	attn := c.crossAttn.forward(x, k, nx, nk)
	if c.gamma1 != nil {
		scaleInPlace(attn, c.gamma1, nx, dim)
	}
	for i := range x {
		x[i] += attn[i]
	}
	c.norm1.applyLast(x, nx, dim)
	ff := c.feedForward(x, nx)
	if c.gamma2 != nil {
		scaleInPlace(ff, c.gamma2, nx, dim)
	}
	for i := range x {
		x[i] += ff[i]
	}
	c.norm2.applyLast(x, nx, dim)
	return x
}

// transformerLayer dispatches between the classic and the cross layer.
type transformerLayer struct {
	classic *classicLayer
	cross   *crossLayer
}

func (t *transformerLayer) forwardSelf(x []float32, n int) []float32 {
	if t.classic != nil {
		return t.classic.forward(x, n)
	}
	return t.cross.forward(x, x, n, n)
}

func (t *transformerLayer) forwardCross(x, k []float32, nx, nk int) []float32 {
	if t.classic != nil {
		return t.classic.forward(x, nx)
	}
	return t.cross.forward(x, k, nx, nk)
}

// crossTransformer is CrossTransformerEncoder from demucs/transformer.py.
type crossTransformer struct {
	dim            int
	layers         []transformerLayer
	layersT        []transformerLayer
	classicParity  int
	normIn         affineNorm
	normInT        affineNorm
	weightPosEmbed float64
	maxPeriod      float64
}

func loadCrossTransformer(l *stateLoader, prefix string, cfg *modelConfig, dim int) (*crossTransformer, error) {
	if dim%cfg.THeads != 0 {
		return nil, fmt.Errorf("transformer dim %d is not divisible by %d heads", dim, cfg.THeads)
	}
	hidden := int(float64(dim) * cfg.THiddenScale)
	t := &crossTransformer{
		dim:            dim,
		classicParity:  0,
		weightPosEmbed: cfg.TWeightPosEmbed,
		maxPeriod:      cfg.TMaxPeriod,
	}
	if cfg.TCrossFirst {
		t.classicParity = 1
	}
	// norm_in: LayerNorm when enabled, MyGroupNorm(1, dim) when norm_in_group
	// is set, the identity otherwise.
	normKind := normLayer
	normGroups := 1
	if !cfg.TNormIn {
		if cfg.TNormInGroup {
			normKind = normGroup
		} else {
			normKind = normIdentity
		}
	}
	var err error
	if t.normIn, err = loadAffine(l, fmt.Sprintf("%s.norm_in", prefix), normKind, dim, normGroups); err != nil {
		return nil, err
	}
	if t.normInT, err = loadAffine(l, fmt.Sprintf("%s.norm_in_t", prefix), normKind, dim, normGroups); err != nil {
		return nil, err
	}
	for i := 0; i < cfg.TLayers; i++ {
		layerPrefix := fmt.Sprintf("%s.layers.%d", prefix, i)
		layerTPrefix := fmt.Sprintf("%s.layers_t.%d", prefix, i)
		if i%2 == t.classicParity {
			cl, err := loadClassicLayer(l, layerPrefix, dim, cfg.THeads, hidden,
				cfg.TNormFirst, cfg.TNormOut, cfg.TLayerScale, cfg.TGelu)
			if err != nil {
				return nil, err
			}
			clT, err := loadClassicLayer(l, layerTPrefix, dim, cfg.THeads, hidden,
				cfg.TNormFirst, cfg.TNormOut, cfg.TLayerScale, cfg.TGelu)
			if err != nil {
				return nil, err
			}
			t.layers = append(t.layers, transformerLayer{classic: cl})
			t.layersT = append(t.layersT, transformerLayer{classic: clT})
		} else {
			cl, err := loadCrossLayer(l, layerPrefix, dim, cfg.THeads, hidden,
				cfg.TNormFirst, cfg.TNormOut, cfg.TLayerScale, cfg.TGelu)
			if err != nil {
				return nil, err
			}
			clT, err := loadCrossLayer(l, layerTPrefix, dim, cfg.THeads, hidden,
				cfg.TNormFirst, cfg.TNormOut, cfg.TLayerScale, cfg.TGelu)
			if err != nil {
				return nil, err
			}
			t.layers = append(t.layers, transformerLayer{cross: cl})
			t.layersT = append(t.layersT, transformerLayer{cross: clT})
		}
	}
	return t, nil
}

// sinEmbedding1D ports create_sin_embedding with shift=0: the result has shape
// (length, dim), with the cos of the phase on the first half of the channels
// and the sin on the second half.
func sinEmbedding1D(length, dim int, maxPeriod float64) []float32 {
	half := dim / 2
	emb := make([]float32, length*dim)
	for t := 0; t < length; t++ {
		pos := float64(t)
		for j := 0; j < half; j++ {
			phase := pos / math.Pow(maxPeriod, float64(j)/float64(half-1))
			emb[t*dim+j] = float32(math.Cos(phase))
			emb[t*dim+half+j] = float32(math.Sin(phase))
		}
	}
	return emb
}

// sinEmbedding2D ports create_2d_sin_embedding for the frequency branch: the
// result has shape (dim, height, width), matching the (C, Fr, T) layout.
func sinEmbedding2D(dim, height, width int, maxPeriod float64) []float32 {
	if dim%4 != 0 {
		panic("sinEmbedding2D: dim must be a multiple of 4")
	}
	half := dim / 2
	pe := make([]float32, dim*height*width)
	quart := half / 2
	// divterm[j] = exp(-2j * ln(maxPeriod) / (dim/2)), as in the reference.
	divterm := make([]float64, quart)
	for j := 0; j < quart; j++ {
		divterm[j] = math.Exp(-float64(2*j) * math.Log(maxPeriod) / float64(half))
	}
	for f := 0; f < height; f++ {
		for t := 0; t < width; t++ {
			for j := 0; j < quart; j++ {
				dw := divterm[j]
				sinW := float32(math.Sin(float64(t) * dw))
				cosW := float32(math.Cos(float64(t) * dw))
				sinH := float32(math.Sin(float64(f) * dw))
				cosH := float32(math.Cos(float64(f) * dw))
				base := f*width + t
				pe[(2*j)*height*width+base] = sinW
				pe[(2*j+1)*height*width+base] = cosW
				pe[(half+2*j)*height*width+base] = sinH
				pe[(half+2*j+1)*height*width+base] = cosH
			}
		}
	}
	return pe
}

// forward runs the transformer over the frequency branch x (channels, freq,
// time) and the time branch xt (channels, time), mirroring
// CrossTransformerEncoder.forward.
func (t *crossTransformer) forward(x *hTensor, xt []float32, xtLen int) (*hTensor, []float32) {
	dim := t.dim
	freq, time := x.freq, x.time
	nx := freq * time
	// Frequency branch tokens: (time*freq, dim), token index n = t*freq + f.
	xTok := make([]float32, nx*dim)
	for c := 0; c < dim; c++ {
		for f := 0; f < freq; f++ {
			for ti := 0; ti < time; ti++ {
				xTok[(ti*freq+f)*dim+c] = x.data[(c*freq+f)*time+ti]
			}
		}
	}
	t.normIn.applyLast(xTok, nx, dim)
	pos2d := sinEmbedding2D(dim, freq, time, t.maxPeriod)
	wpe := float32(t.weightPosEmbed)
	for c := 0; c < dim; c++ {
		for f := 0; f < freq; f++ {
			for ti := 0; ti < time; ti++ {
				xTok[(ti*freq+f)*dim+c] += wpe * pos2d[(c*freq+f)*time+ti]
			}
		}
	}
	// Time branch tokens: (xtLen, dim).
	xtTok := make([]float32, xtLen*dim)
	for c := 0; c < dim; c++ {
		for ti := 0; ti < xtLen; ti++ {
			xtTok[ti*dim+c] = xt[c*xtLen+ti]
		}
	}
	t.normInT.applyLast(xtTok, xtLen, dim)
	pos1d := sinEmbedding1D(xtLen, dim, t.maxPeriod)
	for i := range xtTok {
		xtTok[i] += wpe * pos1d[i]
	}
	for i := range t.layers {
		if i%2 == t.classicParity {
			xTok = t.layers[i].forwardSelf(xTok, nx)
			xtTok = t.layersT[i].forwardSelf(xtTok, xtLen)
		} else {
			oldX := make([]float32, len(xTok))
			copy(oldX, xTok)
			xTok = t.layers[i].forwardCross(xTok, xtTok, nx, xtLen)
			xtTok = t.layersT[i].forwardCross(xtTok, oldX, xtLen, nx)
		}
	}
	out := &hTensor{data: make([]float32, dim*freq*time), channels: dim, freq: freq, time: time}
	for c := 0; c < dim; c++ {
		for f := 0; f < freq; f++ {
			for ti := 0; ti < time; ti++ {
				out.data[(c*freq+f)*time+ti] = xTok[(ti*freq+f)*dim+c]
			}
		}
	}
	xtOut := make([]float32, dim*xtLen)
	for c := 0; c < dim; c++ {
		for ti := 0; ti < xtLen; ti++ {
			xtOut[c*xtLen+ti] = xtTok[ti*dim+c]
		}
	}
	return out, xtOut
}
