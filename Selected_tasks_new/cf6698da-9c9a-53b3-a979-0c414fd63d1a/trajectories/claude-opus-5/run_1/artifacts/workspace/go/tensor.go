package demucs

import (
	"fmt"
	"runtime"
	"sync"
	"sync/atomic"
)

// tensor is a dense row major float32 array with an explicit shape.
type tensor struct {
	shape []int
	data  []float32
}

func numel(shape []int) int {
	n := 1
	for _, s := range shape {
		n *= s
	}
	return n
}

func newTensor(shape ...int) *tensor {
	return &tensor{shape: shape, data: make([]float32, numel(shape))}
}

func (t *tensor) dim(i int) int {
	if i < 0 {
		i += len(t.shape)
	}
	return t.shape[i]
}

func (t *tensor) rank() int { return len(t.shape) }

// row returns the slice of the last axis starting at the given leading indices.
func (t *tensor) row(idx ...int) []float32 {
	stride := t.shape[len(t.shape)-1]
	off := 0
	for i, v := range idx {
		off = off*t.shape[i] + v
	}
	return t.data[off*stride : off*stride+stride]
}

func (t *tensor) reshape(shape ...int) *tensor {
	if numel(shape) != len(t.data) {
		panic(fmt.Sprintf("demucs: cannot reshape %v into %v", t.shape, shape))
	}
	return &tensor{shape: shape, data: t.data}
}

func (t *tensor) clone() *tensor {
	out := &tensor{shape: append([]int(nil), t.shape...), data: make([]float32, len(t.data))}
	copy(out.data, t.data)
	return out
}

func sameShape(a, b []int) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// parallelDepth tracks whether a parallel region is already running, so that
// inner loops do not oversubscribe the processors.
var parallelDepth atomic.Int32

// parallelFor splits [0, n) over the available processors and runs fn on each
// range. Work is always split the same way for a given n, and every call site
// accumulates into disjoint outputs, so results do not depend on scheduling.
func parallelFor(n int, fn func(start, end int)) {
	if n <= 0 {
		return
	}
	workers := runtime.GOMAXPROCS(0)
	if workers > n {
		workers = n
	}
	if workers <= 1 || parallelDepth.Load() > 0 {
		fn(0, n)
		return
	}
	parallelDepth.Add(1)
	defer parallelDepth.Add(-1)
	var wg sync.WaitGroup
	chunk := (n + workers - 1) / workers
	for start := 0; start < n; start += chunk {
		end := start + chunk
		if end > n {
			end = n
		}
		wg.Add(1)
		go func(start, end int) {
			defer wg.Done()
			fn(start, end)
		}(start, end)
	}
	wg.Wait()
}
