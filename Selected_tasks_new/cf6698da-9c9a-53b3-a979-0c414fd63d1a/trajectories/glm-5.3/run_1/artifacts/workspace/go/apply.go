package demucs

import (
	"context"
	"errors"
	"fmt"
	"math"
	"sync"
)

// This file ports demucs/apply.py: applying a model (or a bag of models) to a
// mix, with chunking and overlap cross-fade, the random time shift trick and
// the bag weighting.

// tensorChunk is a view into a (channels, total) buffer, mirroring
// apply.TensorChunk.
type tensorChunk struct {
	data     []float32
	channels int
	total    int // per channel length of the underlying data
	offset   int // absolute start of the chunk
	length   int // chunk length
}

// subChunk builds a chunk of this chunk, as TensorChunk does for a chunk input.
func (c tensorChunk) subChunk(offset, length int) tensorChunk {
	if offset > c.length {
		offset = c.length
	}
	if length > c.length-offset {
		length = c.length - offset
	}
	if length < 0 {
		length = 0
	}
	return tensorChunk{data: c.data, channels: c.channels, total: c.total,
		offset: c.offset + offset, length: length}
}

// padded zero pads the chunk to targetLength, centered, mirroring
// TensorChunk.padded.
func (c tensorChunk) padded(targetLength int) []float32 {
	delta := targetLength - c.length
	if delta < 0 {
		panic("padded: target length is shorter than the chunk")
	}
	start := c.offset - delta/2
	end := start + targetLength
	correctStart := start
	if correctStart < 0 {
		correctStart = 0
	}
	correctEnd := end
	if correctEnd > c.total {
		correctEnd = c.total
	}
	if correctEnd < correctStart {
		correctEnd = correctStart
	}
	padLeft := correctStart - start
	padRight := end - correctEnd
	out := make([]float32, c.channels*targetLength)
	for ch := 0; ch < c.channels; ch++ {
		src := c.data[ch*c.total+correctStart : ch*c.total+correctEnd]
		copy(out[ch*targetLength+padLeft:ch*targetLength+padLeft+len(src)], src)
	}
	_ = padRight
	return out
}

// centerTrim crops the time axis of x (channels, length) to n samples, keeping
// the center, as demucs.utils.center_trim does.
func centerTrim(x []float32, channels, length, n int) []float32 {
	delta := length - n
	if delta <= 0 {
		return x
	}
	start := delta / 2
	out := make([]float32, channels*n)
	for ch := 0; ch < channels; ch++ {
		copy(out[ch*n:(ch+1)*n], x[ch*length+start:ch*length+start+n])
	}
	return out
}

// triangleWeight builds the cross-fade weight of apply_model: a triangle of
// length segmentLength, normalized and raised to transitionPower.
func triangleWeight(segmentLength int, transitionPower float64) []float64 {
	half := segmentLength / 2
	second := segmentLength - half
	w := make([]float64, segmentLength)
	for i := 1; i <= half; i++ {
		w[i-1] = float64(i)
	}
	for i := 0; i < second; i++ {
		w[half+i] = float64(second - i)
	}
	max := w[0]
	for _, v := range w {
		if v > max {
			max = v
		}
	}
	for i, v := range w {
		w[i] = math.Pow(v/max, transitionPower)
	}
	return w
}

// applyPlan holds the precomputed shape of the separation: one pass per
// (bag member, shift iteration), in reference order, with the random shift
// offset drawn upfront so that the progress total is known from the start.
type applyPlan struct {
	offsets []int // shift offset of each pass
	segment []int // segment length in samples used by each pass
	passLen []int // length of the mix seen by each pass
	counts  []int // number of chunks of each pass
	total   int   // total number of chunk computations
	passes  int   // number of passes
}

// planSeparation draws every random shift offset and counts the chunks of
// every pass, in the exact order of the reference implementation.
//
// The reference draws the shift offsets with random.randint, and every
// transformer forward pass consumes random.randrange(sin_random_shift + 1)
// draws from the same global generator, which for this port is always
// randrange(1): a valueless draw that still advances the generator until its
// top bit is zero. Reproducing the full draw sequence, interleaved between
// the offset draws, is what makes multi shift separations match the reference.
func (m *Model) planSeparation(length int, opts *Options, rng *pyRandom) (*applyPlan, error) {
	plan := &applyPlan{}
	for _, member := range m.members {
		segment := member.segmentSamples
		if opts.Segment > 0 {
			segment = int(opts.Segment * float64(m.SampleRate))
		}
		if segment <= 0 {
			return nil, fmt.Errorf("segment length must be positive, got %d samples", segment)
		}
		maxShift := int(0.5 * float64(m.SampleRate))
		shifts := opts.Shifts
		if shifts < 0 {
			shifts = 0
		}
		if shifts == 0 {
			passes := 1
			for p := 0; p < passes; p++ {
				count := 1
				if !opts.NoSplit {
					stride := int((1 - opts.Overlap) * float64(segment))
					if stride <= 0 {
						return nil, fmt.Errorf("overlap %g leaves no room between chunks", opts.Overlap)
					}
					count = (length + stride - 1) / stride
				}
				plan.offsets = append(plan.offsets, 0)
				plan.segment = append(plan.segment, segment)
				plan.passLen = append(plan.passLen, length)
				plan.counts = append(plan.counts, count)
				plan.total += count
				plan.passes++
				member.consumeSinEmbeddingDraws(rng, count)
			}
		}
		for s := 0; s < shifts; s++ {
			offset := rng.Randint(0, maxShift)
			passLength := length + maxShift - offset
			count := 1
			if !opts.NoSplit {
				stride := int((1 - opts.Overlap) * float64(segment))
				if stride <= 0 {
					return nil, fmt.Errorf("overlap %g leaves no room between chunks", opts.Overlap)
				}
				count = (passLength + stride - 1) / stride
			}
			plan.offsets = append(plan.offsets, offset)
			plan.segment = append(plan.segment, segment)
			plan.passLen = append(plan.passLen, passLength)
			plan.counts = append(plan.counts, count)
			plan.total += count
			plan.passes++
			member.consumeSinEmbeddingDraws(rng, count)
		}
	}
	return plan, nil
}

// consumeSinEmbeddingDraws advances the generator exactly as the reference
// does when running n model forward passes: each pass draws the random shift
// of the sinusoidal position embedding, random.randrange(1) here, which
// returns zero but consumes words until the drawn top bit is zero.
func (m *htModel) consumeSinEmbeddingDraws(rng *pyRandom, n int) {
	if m.cross == nil {
		return
	}
	for i := 0; i < n; i++ {
		rng.RandBelow(1)
	}
}

// applyState carries the options, the plan and the progress accounting.
type applyState struct {
	opts      *Options
	ctx       context.Context
	plan      *applyPlan
	passIndex int
	mu        sync.Mutex
	done      int
}

func (st *applyState) canceled() error {
	if st.ctx != nil {
		if err := st.ctx.Err(); err != nil {
			return fmt.Errorf("separation canceled: %w", err)
		}
	}
	return nil
}

// chunkDone reports a completed chunk computation.
func (st *applyState) chunkDone() {
	st.mu.Lock()
	st.done++
	done := st.done
	st.mu.Unlock()
	if st.opts.Progress != nil {
		st.opts.Progress(done, st.plan.total)
	}
}

// finishProgress reports the final progress.
func (st *applyState) finishProgress() {
	if st.opts.Progress == nil {
		return
	}
	st.opts.Progress(st.plan.total, st.plan.total)
}

// applyBag ports apply_model for the whole bag, weighting and averaging the
// members per source. mix is the normalized mix of shape (channels, length).
func (m *Model) applyBag(mix []float32, channels, length int, st *applyState) ([]float32, error) {
	sources := len(m.Sources)
	estimates := make([]float32, sources*channels*length)
	totals := make([]float64, sources)
	for mi := range m.members {
		res, err := m.applyMember(mi, mix, channels, length, st)
		if err != nil {
			return nil, err
		}
		for k, w := range m.weights[mi] {
			wf := float32(w)
			for i := k * channels * length; i < (k+1)*channels*length; i++ {
				res[i] *= wf
			}
			totals[k] += float64(w)
		}
		for i := range estimates {
			estimates[i] += res[i]
		}
	}
	for k := range totals {
		if totals[k] == 0 {
			return nil, fmt.Errorf("bag weights for source %q sum to zero", m.Sources[k])
		}
		for i := k * channels * length; i < (k+1)*channels*length; i++ {
			estimates[i] = float32(float64(estimates[i]) / totals[k])
		}
	}
	return estimates, nil
}

// applyMember ports apply_model for one bag member, handling the shift trick.
func (m *Model) applyMember(mi int, mix []float32, channels, length int, st *applyState) ([]float32, error) {
	sources := len(m.Sources)
	if st.opts.Shifts > 0 {
		maxShift := int(0.5 * float64(m.SampleRate))
		target := length + 2*maxShift
		padded := tensorChunk{data: mix, channels: channels, total: length, offset: 0, length: length}.padded(target)
		out := make([]float32, sources*channels*length)
		for s := 0; s < st.opts.Shifts; s++ {
			if err := st.canceled(); err != nil {
				return nil, err
			}
			offset := st.plan.offsets[st.passIndex]
			shifted := tensorChunk{data: padded, channels: channels, total: target,
				offset: offset, length: length + maxShift - offset}
			res, err := m.applyNoShifts(mi, shifted, st)
			if err != nil {
				return nil, err
			}
			st.passIndex++
			// out += res[..., max_shift - offset:]
			drop := maxShift - offset
			shiftedLength := length + maxShift - offset
			for i := 0; i < sources*channels; i++ {
				src := res[i*shiftedLength+drop : (i+1)*shiftedLength]
				dst := out[i*length : (i+1)*length]
				for t := range dst {
					dst[t] += src[t]
				}
			}
		}
		for i := range out {
			out[i] /= float32(st.opts.Shifts)
		}
		return out, nil
	}
	chunk := tensorChunk{data: mix, channels: channels, total: length, offset: 0, length: length}
	res, err := m.applyNoShifts(mi, chunk, st)
	if err != nil {
		return nil, err
	}
	st.passIndex++
	return res, nil
}

// applyNoShifts runs the split (chunked) or unsplit path of apply_model on a
// mix view.
func (m *Model) applyNoShifts(mi int, mix tensorChunk, st *applyState) ([]float32, error) {
	if st.opts.NoSplit {
		res, err := m.applyBase(mi, mix, st)
		if err != nil {
			return nil, err
		}
		st.chunkDone()
		return res, nil
	}
	sources := len(m.Sources)
	channels := m.AudioChannels
	length := mix.length
	segment := st.plan.segment[st.passIndex]
	stride := int((1 - st.opts.Overlap) * float64(segment))
	if stride <= 0 {
		return nil, fmt.Errorf("overlap %g leaves no room between chunks", st.opts.Overlap)
	}
	weight := triangleWeight(segment, st.opts.TransitionPower)
	var offsets []int
	for off := 0; off < length; off += stride {
		offsets = append(offsets, off)
	}
	out := make([]float32, sources*channels*length)
	sumWeight := make([]float64, length)

	type chunkResult struct {
		data []float32
		err  error
	}
	results := make([]chunkResult, len(offsets))
	workers := st.opts.Workers
	if workers < 1 {
		workers = 1
	}
	if workers > len(offsets) {
		workers = len(offsets)
	}
	if workers < 1 {
		workers = 1
	}
	var mu sync.Mutex
	next := 0
	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				mu.Lock()
				i := next
				if i >= len(offsets) {
					mu.Unlock()
					return
				}
				next++
				mu.Unlock()
				if err := st.canceled(); err != nil {
					mu.Lock()
					results[i].err = err
					mu.Unlock()
					return
				}
				chunk := mix.subChunk(offsets[i], segment)
				data, err := m.applyBase(mi, chunk, st)
				mu.Lock()
				results[i] = chunkResult{data: data, err: err}
				mu.Unlock()
				if err != nil {
					return
				}
				st.chunkDone()
			}
		}()
	}
	wg.Wait()
	for i := range results {
		if results[i].err != nil {
			return nil, results[i].err
		}
	}
	for i, off := range offsets {
		chunkOut := results[i].data
		chunkLength := len(chunkOut) / (sources * channels)
		w := weight[:chunkLength]
		for sc := 0; sc < sources*channels; sc++ {
			src := chunkOut[sc*chunkLength : (sc+1)*chunkLength]
			dst := out[sc*length+off:]
			for t := 0; t < chunkLength; t++ {
				dst[t] += float32(w[t]) * src[t]
			}
		}
		for t := 0; t < chunkLength; t++ {
			sumWeight[off+t] += w[t]
		}
	}
	for i := range sumWeight {
		if sumWeight[i] <= 0 {
			return nil, errors.New("chunk weights do not cover the whole signal")
		}
	}
	for sc := 0; sc < sources*channels; sc++ {
		dst := out[sc*length : (sc+1)*length]
		for t := range dst {
			dst[t] = float32(float64(dst[t]) / sumWeight[t])
		}
	}
	return out, nil
}

// applyBase is the unsplit base case of apply_model: pad the chunk to the
// model valid length, run the model and center trim the result.
func (m *Model) applyBase(mi int, chunk tensorChunk, st *applyState) ([]float32, error) {
	member := m.members[mi]
	validLength := 0
	if st.opts.Segment > 0 {
		validLength = int(st.opts.Segment * float64(m.SampleRate))
		if validLength < chunk.length {
			return nil, fmt.Errorf("segment of %g seconds is %d samples, shorter than the %d sample chunk",
				st.opts.Segment, validLength, chunk.length)
		}
	} else {
		v, err := member.validLength(chunk.length)
		if err != nil {
			return nil, err
		}
		validLength = v
	}
	padded := chunk.padded(validLength)
	res, err := m.members[mi].forward(padded, m.AudioChannels, validLength)
	if err != nil {
		return nil, err
	}
	return centerTrim(res, len(m.Sources)*m.AudioChannels, validLength, chunk.length), nil
}
