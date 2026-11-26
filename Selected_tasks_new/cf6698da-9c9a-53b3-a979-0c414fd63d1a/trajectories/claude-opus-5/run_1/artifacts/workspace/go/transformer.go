package demucs

import "math"

// layerNormParams holds the affine parameters of a nn.LayerNorm.
type layerNormParams struct {
	weight []float32
	bias   []float32
}

func (n *layerNormParams) apply(tokens []float32, rows, dim int) {
	if n == nil {
		return
	}
	layerNorm(tokens, rows, dim, n.weight, n.bias)
}

// tokenGroupNormParams holds the affine parameters of the group norm applied
// over all the time steps of a (tokens, dim) activation.
type tokenGroupNormParams struct {
	groups int
	weight []float32
	bias   []float32
}

// apply normalizes over every token and the channels of a group at once, as
// demucs.transformer.MyGroupNorm does.
func (n *tokenGroupNormParams) apply(tokens []float32, rows, dim int) {
	if n == nil {
		return
	}
	perGroup := dim / n.groups
	for g := 0; g < n.groups; g++ {
		lo, hi := g*perGroup, (g+1)*perGroup
		var sum, sumSq float64
		for r := 0; r < rows; r++ {
			for _, v := range tokens[r*dim+lo : r*dim+hi] {
				sum += float64(v)
				sumSq += float64(v) * float64(v)
			}
		}
		count := float64(rows * perGroup)
		mean := sum / count
		variance := sumSq/count - mean*mean
		if variance < 0 {
			variance = 0
		}
		scale := 1 / math.Sqrt(variance+normEps)
		for r := 0; r < rows; r++ {
			row := tokens[r*dim+lo : r*dim+hi]
			for i, v := range row {
				row[i] = float32((float64(v)-mean)*scale*float64(n.weight[lo+i]) + float64(n.bias[lo+i]))
			}
		}
	}
}

// attention holds a nn.MultiheadAttention with a shared qkv projection.
type attention struct {
	heads    int
	dim      int
	inProjW  *tensor
	inProjB  []float32
	outProjW *tensor
	outProjB []float32
}

// forward runs multi head attention of query over the key/value tokens.
func (a *attention) forward(query []float32, queryRows int, key []float32, keyRows int) []float32 {
	dim := a.dim
	headDim := dim / a.heads
	q := make([]float32, queryRows*dim)
	k := make([]float32, keyRows*dim)
	v := make([]float32, keyRows*dim)
	matmulNT(q, query, a.inProjW.data[:dim*dim], queryRows, dim, dim, a.inProjB[:dim])
	matmulNT(k, key, a.inProjW.data[dim*dim:2*dim*dim], keyRows, dim, dim, a.inProjB[dim:2*dim])
	matmulNT(v, key, a.inProjW.data[2*dim*dim:], keyRows, dim, dim, a.inProjB[2*dim:])

	context := make([]float32, queryRows*dim)
	scale := float32(1 / math.Sqrt(float64(headDim)))
	parallelFor(queryRows, func(start, end int) {
		scores := make([]float32, keyRows)
		for row := start; row < end; row++ {
			for h := 0; h < a.heads; h++ {
				qv := q[row*dim+h*headDim : row*dim+(h+1)*headDim]
				for c := 0; c < keyRows; c++ {
					scores[c] = scale * dot(qv, k[c*dim+h*headDim:c*dim+(h+1)*headDim])
				}
				softmaxRow(scores)
				out := context[row*dim+h*headDim : row*dim+(h+1)*headDim]
				for c, p := range scores {
					axpy(out, p, v[c*dim+h*headDim:c*dim+(h+1)*headDim])
				}
			}
		}
	})
	out := make([]float32, queryRows*dim)
	matmulNT(out, context, a.outProjW.data, queryRows, dim, dim, a.outProjB)
	return out
}

// feedForward is the position wise network of a transformer layer.
type feedForward struct {
	linear1 convParams
	linear2 convParams
	gelu    bool
}

func (f *feedForward) forward(x []float32, rows, dim int) []float32 {
	hidden := f.linear1.w.shape[0]
	inner := make([]float32, rows*hidden)
	matmulNT(inner, x, f.linear1.w.data, rows, dim, hidden, f.linear1.b)
	if f.gelu {
		geluSlice(inner)
	} else {
		for i, v := range inner {
			if v < 0 {
				inner[i] = 0
			}
		}
	}
	out := make([]float32, rows*dim)
	matmulNT(out, inner, f.linear2.w.data, rows, hidden, dim, f.linear2.b)
	return out
}

// transformerLayer is either a self attention layer (ported from
// MyTransformerEncoderLayer) or a cross attention layer (ported from
// CrossTransformerEncoderLayer).
type transformerLayer struct {
	cross     bool
	normFirst bool
	dim       int
	norm1     *layerNormParams
	norm2     *layerNormParams
	norm3     *layerNormParams
	normOut   *tokenGroupNormParams
	attn      *attention
	ff        *feedForward
	gamma1    []float32
	gamma2    []float32
}

func scaleAdd(dst []float32, gamma []float32, src []float32, dim int) {
	for i, v := range src {
		if gamma != nil {
			dst[i] += gamma[i%dim] * v
		} else {
			dst[i] += v
		}
	}
}

// attend runs the attention block over the query tokens and, for a cross
// layer, the memory tokens.
func (l *transformerLayer) attend(query []float32, rows int, src []float32, srcRows int, normed bool) []float32 {
	if !l.cross {
		return l.attn.forward(query, rows, query, rows)
	}
	memory := src
	if normed {
		memory = make([]float32, len(src))
		copy(memory, src)
		l.norm2.apply(memory, srcRows, l.dim)
	}
	return l.attn.forward(query, rows, memory, srcRows)
}

// forward applies the layer to x (rows, dim), using src as the cross attention
// memory for cross layers.
func (l *transformerLayer) forward(x []float32, rows int, src []float32, srcRows int) []float32 {
	dim := l.dim
	out := make([]float32, len(x))
	copy(out, x)

	if !l.normFirst {
		scaleAdd(out, l.gamma1, l.attend(x, rows, src, srcRows, false), dim)
		l.norm1.apply(out, rows, dim)
		residual := make([]float32, len(out))
		copy(residual, out)
		scaleAdd(residual, l.gamma2, l.ff.forward(out, rows, dim), dim)
		l.norm2.apply(residual, rows, dim)
		return residual
	}

	normed := make([]float32, len(x))
	copy(normed, x)
	l.norm1.apply(normed, rows, dim)
	scaleAdd(out, l.gamma1, l.attend(normed, rows, src, srcRows, true), dim)

	ffIn := make([]float32, len(out))
	copy(ffIn, out)
	if l.cross {
		l.norm3.apply(ffIn, rows, dim)
	} else {
		l.norm2.apply(ffIn, rows, dim)
	}
	scaleAdd(out, l.gamma2, l.ff.forward(ffIn, rows, dim), dim)

	l.normOut.apply(out, rows, dim)
	return out
}

// crossTransformer ports demucs.transformer.CrossTransformerEncoder.
type crossTransformer struct {
	dim            int
	numLayers      int
	classicParity  int
	maxPeriod      float64
	weightPosEmbed float64
	normIn         *layerNormParams
	normInT        *layerNormParams
	normInGroup    *tokenGroupNormParams
	normInGroupT   *tokenGroupNormParams
	layers         []*transformerLayer
	layersT        []*transformerLayer
}

// create2DSinEmbedding ports demucs.transformer.create_2d_sin_embedding,
// already flattened to the (frames*freqs, dim) token order.
func create2DSinEmbedding(dim, freqs, frames int, maxPeriod float64) []float32 {
	half := dim / 2
	quarter := half / 2
	div := make([]float64, quarter)
	for j := range div {
		div[j] = math.Exp(float64(2*j) * -(math.Log(maxPeriod) / float64(half)))
	}
	out := make([]float32, frames*freqs*dim)
	for t := 0; t < frames; t++ {
		for f := 0; f < freqs; f++ {
			row := out[(t*freqs+f)*dim : (t*freqs+f+1)*dim]
			for j, d := range div {
				row[2*j] = float32(math.Sin(float64(t) * d))
				row[2*j+1] = float32(math.Cos(float64(t) * d))
				row[half+2*j] = float32(math.Sin(float64(f) * d))
				row[half+2*j+1] = float32(math.Cos(float64(f) * d))
			}
		}
	}
	return out
}

// createSinEmbedding ports demucs.transformer.create_sin_embedding.
func createSinEmbedding(length, dim int, maxPeriod float64) []float32 {
	half := dim / 2
	out := make([]float32, length*dim)
	for t := 0; t < length; t++ {
		row := out[t*dim : (t+1)*dim]
		for j := 0; j < half; j++ {
			phase := float64(t) / math.Pow(maxPeriod, float64(j)/float64(half-1))
			row[j] = float32(math.Cos(phase))
			row[half+j] = float32(math.Sin(phase))
		}
	}
	return out
}

// forward runs the transformer over the frequency branch x (channels, freqs,
// frames) and the time branch xt (channels, frames), returning both.
func (c *crossTransformer) forward(x, xt *tensor) (*tensor, *tensor) {
	channels, freqs, frames := x.shape[0], x.shape[1], x.shape[2]
	rows := frames * freqs
	tokens := make([]float32, rows*channels)
	for ch := 0; ch < channels; ch++ {
		for f := 0; f < freqs; f++ {
			row := x.row(ch, f)
			for t := 0; t < frames; t++ {
				tokens[(t*freqs+f)*channels+ch] = row[t]
			}
		}
	}
	c.normIn.apply(tokens, rows, channels)
	c.normInGroup.apply(tokens, rows, channels)
	pos2d := create2DSinEmbedding(channels, freqs, frames, c.maxPeriod)
	weight := float32(c.weightPosEmbed)
	for i, v := range pos2d {
		tokens[i] += weight * v
	}

	timeLen := xt.shape[1]
	tTokens := make([]float32, timeLen*channels)
	for ch := 0; ch < channels; ch++ {
		row := xt.row(ch)
		for t := 0; t < timeLen; t++ {
			tTokens[t*channels+ch] = row[t]
		}
	}
	c.normInT.apply(tTokens, timeLen, channels)
	c.normInGroupT.apply(tTokens, timeLen, channels)
	pos1d := createSinEmbedding(timeLen, channels, c.maxPeriod)
	for i, v := range pos1d {
		tTokens[i] += weight * v
	}

	for idx := 0; idx < c.numLayers; idx++ {
		if idx%2 == c.classicParity {
			tokens = c.layers[idx].forward(tokens, rows, nil, 0)
			tTokens = c.layersT[idx].forward(tTokens, timeLen, nil, 0)
		} else {
			previous := tokens
			tokens = c.layers[idx].forward(tokens, rows, tTokens, timeLen)
			tTokens = c.layersT[idx].forward(tTokens, timeLen, previous, rows)
		}
	}

	outX := newTensor(channels, freqs, frames)
	for ch := 0; ch < channels; ch++ {
		for f := 0; f < freqs; f++ {
			row := outX.row(ch, f)
			for t := 0; t < frames; t++ {
				row[t] = tokens[(t*freqs+f)*channels+ch]
			}
		}
	}
	outT := newTensor(channels, timeLen)
	for ch := 0; ch < channels; ch++ {
		row := outT.row(ch)
		for t := 0; t < timeLen; t++ {
			row[t] = tTokens[t*channels+ch]
		}
	}
	return outX, outT
}
