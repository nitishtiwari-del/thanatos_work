package demucs

import (
	"context"
	"fmt"
	"math"
	"math/rand"
	"sync"
)

// audioView is a window over a mix, mirroring demucs.apply.TensorChunk.
type audioView struct {
	data   *tensor
	offset int
	length int
}

func newAudioView(data *tensor, offset, length int) audioView {
	total := data.shape[1]
	if length > total-offset {
		length = total - offset
	}
	return audioView{data: data, offset: offset, length: length}
}

// sub returns a window inside the view, clipped to its end.
func (v audioView) sub(offset, length int) audioView {
	if length > v.length-offset {
		length = v.length - offset
	}
	return audioView{data: v.data, offset: v.offset + offset, length: length}
}

// padded extracts the window, zero padding it to target samples and centering
// it the way demucs.apply.TensorChunk.padded does.
func (v audioView) padded(target int) *tensor {
	channels := v.data.shape[0]
	total := v.data.shape[1]
	delta := target - v.length
	start := v.offset - delta/2
	end := start + target
	from := start
	if from < 0 {
		from = 0
	}
	to := end
	if to > total {
		to = total
	}
	out := newTensor(channels, target)
	if to > from {
		left := from - start
		for c := 0; c < channels; c++ {
			copy(out.row(c)[left:left+to-from], v.data.row(c)[from:to])
		}
	}
	return out
}

// centerTrim keeps the center of the last axis, as demucs.utils.center_trim.
func centerTrim(x *tensor, length int) (*tensor, error) {
	total := x.dim(-1)
	delta := total - length
	if delta < 0 {
		return nil, fmt.Errorf("demucs: cannot trim %d samples to %d", total, length)
	}
	if delta == 0 {
		return x, nil
	}
	rows := len(x.data) / total
	out := &tensor{shape: append(append([]int{}, x.shape[:len(x.shape)-1]...), length), data: make([]float32, rows*length)}
	for r := 0; r < rows; r++ {
		copy(out.data[r*length:(r+1)*length], x.data[r*total+delta/2:r*total+delta/2+length])
	}
	return out, nil
}

// transitionWeight builds the triangular cross fade of demucs.apply.
func transitionWeight(length int, power float64) []float32 {
	weight := make([]float64, length)
	half := length / 2
	for i := 0; i < half; i++ {
		weight[i] = float64(i + 1)
	}
	for i := half; i < length; i++ {
		weight[i] = float64(length - i)
	}
	maxValue := weight[0]
	for _, v := range weight {
		if v > maxValue {
			maxValue = v
		}
	}
	out := make([]float32, length)
	for i, v := range weight {
		out[i] = float32(math.Pow(v/maxValue, power))
	}
	return out
}

// applyState carries everything a separation needs across its nested passes.
type applyState struct {
	model           *Model
	ctx             context.Context
	split           bool
	overlap         float64
	transitionPower float64
	segment         float64
	workers         int
	progress        func(done, total int)

	mu    sync.Mutex
	done  int
	total int
}

func (s *applyState) tick() {
	if s.progress == nil {
		return
	}
	s.mu.Lock()
	s.done++
	done, total := s.done, s.total
	s.mu.Unlock()
	s.progress(done, total)
}

// segmentLength returns the chunk length in samples used for a bag member.
func (s *applyState) segmentLength(member *htdemucs) int {
	if s.segment > 0 {
		return int(float64(member.cfg.SampleRate) * s.segment)
	}
	return member.cfg.trainingLength()
}

func (s *applyState) stride(member *htdemucs) int {
	stride := int((1 - s.overlap) * float64(s.segmentLength(member)))
	if stride < 1 {
		stride = 1
	}
	return stride
}

func (s *applyState) chunkCount(member *htdemucs, length int) int {
	if !s.split {
		return 1
	}
	return ceilDiv(length, s.stride(member))
}

// apply runs every bag member over the mix and averages their estimates.
func (m *Model) apply(ctx context.Context, mix *tensor, opts *Options) (*tensor, error) {
	state := &applyState{
		model:           m,
		ctx:             ctx,
		split:           !opts.NoSplit,
		overlap:         opts.Overlap,
		transitionPower: opts.TransitionPower,
		segment:         opts.Segment,
		workers:         opts.Workers,
		progress:        opts.Progress,
	}
	if state.transitionPower <= 0 {
		state.transitionPower = 1
	}
	if state.overlap < 0 {
		state.overlap = 0
	}
	if state.overlap >= 1 {
		return nil, fmt.Errorf("demucs: overlap %v must be below 1", opts.Overlap)
	}
	if state.segment > 0 && state.segment > m.segmentSeconds() {
		return nil, fmt.Errorf("demucs: segment %v is longer than the model segment %v", state.segment, m.segmentSeconds())
	}

	length := mix.shape[1]
	shifts := opts.Shifts
	if shifts < 0 {
		shifts = 0
	}
	rng := rand.New(rand.NewSource(opts.Seed))
	offsets := make([][]int, len(m.members))
	for i, member := range m.members {
		maxShift := int(0.5 * float64(member.cfg.SampleRate))
		for j := 0; j < shifts; j++ {
			offsets[i] = append(offsets[i], rng.Intn(maxShift+1))
			state.total += state.chunkCount(member, length+maxShift-offsets[i][j])
		}
		if shifts == 0 {
			state.total += state.chunkCount(member, length)
		}
	}

	sources := len(m.Sources)
	estimates := newTensor(sources, m.AudioChannels, length)
	totals := make([]float32, sources)
	for i, member := range m.members {
		out, err := state.applyShifts(member, newAudioView(mix, 0, length), offsets[i])
		if err != nil {
			return nil, err
		}
		stride := m.AudioChannels * length
		for k := 0; k < sources; k++ {
			weight := m.weights[i][k]
			totals[k] += weight
			segment := out.data[k*stride : (k+1)*stride]
			dst := estimates.data[k*stride : (k+1)*stride]
			for j, v := range segment {
				dst[j] += weight * v
			}
		}
	}
	stride := m.AudioChannels * length
	for k := 0; k < sources; k++ {
		if totals[k] == 0 {
			continue
		}
		dst := estimates.data[k*stride : (k+1)*stride]
		for j := range dst {
			dst[j] /= totals[k]
		}
	}
	if state.progress != nil {
		state.progress(state.total, state.total)
	}
	return estimates, nil
}

// applyShifts averages the estimates over randomly shifted copies of the mix.
func (s *applyState) applyShifts(member *htdemucs, mix audioView, offsets []int) (*tensor, error) {
	if len(offsets) == 0 {
		return s.applySplit(member, mix)
	}
	length := mix.length
	maxShift := int(0.5 * float64(member.cfg.SampleRate))
	padded := mix.padded(length + 2*maxShift)
	out := newTensor(len(s.model.Sources), s.model.AudioChannels, length)
	for _, offset := range offsets {
		view := newAudioView(padded, offset, length+maxShift-offset)
		shifted, err := s.applySplit(member, view)
		if err != nil {
			return nil, err
		}
		trim := maxShift - offset
		frames := shifted.dim(-1)
		rows := len(shifted.data) / frames
		for r := 0; r < rows; r++ {
			dst := out.data[r*length : (r+1)*length]
			src := shifted.data[r*frames+trim : r*frames+trim+length]
			for i, v := range src {
				dst[i] += v
			}
		}
	}
	scale := float32(1) / float32(len(offsets))
	for i := range out.data {
		out.data[i] *= scale
	}
	return out, nil
}

// applySplit cuts the mix into overlapping chunks and cross fades the
// estimates of each chunk.
func (s *applyState) applySplit(member *htdemucs, mix audioView) (*tensor, error) {
	if !s.split {
		out, err := s.applyOne(member, mix)
		if err != nil {
			return nil, err
		}
		s.tick()
		return out, nil
	}
	length := mix.length
	segmentLength := s.segmentLength(member)
	stride := s.stride(member)
	weight := transitionWeight(segmentLength, s.transitionPower)

	var starts []int
	for offset := 0; offset < length; offset += stride {
		starts = append(starts, offset)
	}
	sources := len(s.model.Sources)
	channels := s.model.AudioChannels
	out := newTensor(sources, channels, length)
	sumWeight := make([]float32, length)

	workers := s.workers
	if workers < 1 {
		workers = 1
	}
	for base := 0; base < len(starts); base += workers {
		if err := s.ctx.Err(); err != nil {
			return nil, err
		}
		batch := starts[base:min(base+workers, len(starts))]
		results := make([]*tensor, len(batch))
		errs := make([]error, len(batch))
		var wg sync.WaitGroup
		for i, offset := range batch {
			wg.Add(1)
			go func(i, offset int) {
				defer wg.Done()
				if err := s.ctx.Err(); err != nil {
					errs[i] = err
					return
				}
				results[i], errs[i] = s.applyOne(member, mix.sub(offset, segmentLength))
			}(i, offset)
		}
		wg.Wait()
		for i, offset := range batch {
			if errs[i] != nil {
				return nil, errs[i]
			}
			chunk := results[i]
			chunkLength := chunk.dim(-1)
			for r := 0; r < sources*channels; r++ {
				dst := out.data[r*length+offset : r*length+offset+chunkLength]
				src := chunk.data[r*chunkLength : (r+1)*chunkLength]
				for j, v := range src {
					dst[j] += weight[j] * v
				}
			}
			for j := 0; j < chunkLength; j++ {
				sumWeight[offset+j] += weight[j]
			}
			s.tick()
		}
	}
	for r := 0; r < sources*channels; r++ {
		row := out.data[r*length : (r+1)*length]
		for j := range row {
			row[j] /= sumWeight[j]
		}
	}
	return out, nil
}

// applyOne runs the model over a single chunk.
func (s *applyState) applyOne(member *htdemucs, mix audioView) (*tensor, error) {
	validLength := mix.length
	switch {
	case s.segment > 0:
		validLength = int(float64(member.cfg.SampleRate) * s.segment)
	case member.cfg.UseTrainSegment:
		validLength = member.cfg.trainingLength()
	}
	if mix.length > validLength {
		return nil, fmt.Errorf("demucs: a mix of %d samples is longer than the model segment of %d samples",
			mix.length, validLength)
	}
	out, err := member.forward(mix.padded(validLength))
	if err != nil {
		return nil, err
	}
	return centerTrim(out, mix.length)
}

// matchChannels adapts the channel count of a mix to the one the model takes.
func (m *Model) matchChannels(mix [][]float32) ([][]float32, error) {
	if len(mix) == 0 {
		return nil, fmt.Errorf("demucs: the mix has no channel")
	}
	length := len(mix[0])
	if length == 0 {
		return nil, fmt.Errorf("demucs: the mix is empty")
	}
	for _, channel := range mix {
		if len(channel) != length {
			return nil, fmt.Errorf("demucs: the mix channels have different lengths")
		}
	}
	target := m.AudioChannels
	switch {
	case len(mix) == target:
		return mix, nil
	case target == 1:
		mono := make([]float32, length)
		for _, channel := range mix {
			for i, v := range channel {
				mono[i] += v
			}
		}
		scale := float32(1) / float32(len(mix))
		for i := range mono {
			mono[i] *= scale
		}
		return [][]float32{mono}, nil
	case len(mix) == 1:
		out := make([][]float32, target)
		for c := range out {
			out[c] = mix[0]
		}
		return out, nil
	case len(mix) > target:
		return mix[:target], nil
	default:
		return nil, fmt.Errorf("demucs: the mix has %d channels but the model takes %d", len(mix), target)
	}
}

// Separate separates a mix given at the model sample rate, indexed by channel
// and sample.
func (m *Model) Separate(mix [][]float32, opts *Options) (*Separation, error) {
	wav, err := m.matchChannels(mix)
	if err != nil {
		return nil, err
	}
	return m.separate(wav, opts)
}

// SeparateAt separates a mix given at an arbitrary sample rate. The mix is
// resampled to the model sample rate first and the stems are returned at the
// model sample rate.
func (m *Model) SeparateAt(mix [][]float32, rate int, opts *Options) (*Separation, error) {
	wav, err := m.matchChannels(mix)
	if err != nil {
		return nil, err
	}
	if rate <= 0 {
		return nil, fmt.Errorf("demucs: invalid sample rate %d", rate)
	}
	if rate != m.SampleRate {
		wav = ResampleChannels(wav, rate, m.SampleRate)
	}
	return m.separate(wav, opts)
}

// separate normalizes the mix, applies the model and scales the stems back,
// as demucs.api.Separator does.
func (m *Model) separate(wav [][]float32, opts *Options) (*Separation, error) {
	if opts == nil {
		opts = DefaultOptions()
	}
	ctx := opts.Context
	if ctx == nil {
		ctx = context.Background()
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	channels := len(wav)
	length := len(wav[0])
	mix := newTensor(channels, length)
	for c, channel := range wav {
		copy(mix.row(c), channel)
	}

	reference := make([]float32, length)
	for c := 0; c < channels; c++ {
		row := mix.row(c)
		for i, v := range row {
			reference[i] += v
		}
	}
	scale := float32(1) / float32(channels)
	for i := range reference {
		reference[i] *= scale
	}
	refMean, refStd := meanStd(reference)
	spread := refStd + 1e-8
	for i, v := range mix.data {
		mix.data[i] = float32((float64(v) - refMean) / spread)
	}

	out, err := m.apply(ctx, mix, opts)
	if err != nil {
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	separation := &Separation{Sources: m.Sources}
	for s := range m.Sources {
		stem := make([][]float32, m.AudioChannels)
		for c := 0; c < m.AudioChannels; c++ {
			signal := make([]float32, length)
			row := out.row(s, c)
			for i, v := range row {
				signal[i] = float32(float64(v)*spread + refMean)
			}
			stem[c] = signal
		}
		separation.Stems = append(separation.Stems, stem)
	}
	return separation, nil
}
