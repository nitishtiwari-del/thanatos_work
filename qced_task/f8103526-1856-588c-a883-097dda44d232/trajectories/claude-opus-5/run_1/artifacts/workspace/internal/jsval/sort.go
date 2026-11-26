package jsval

// Sort sorts items in place the way Array.prototype.sort does, with the given
// comparator. Values the comparator cannot order consistently still end up in
// the same order as in the original, because this is the algorithm V8 runs:
// the leading ordered run is found first, and the rest is inserted into it
// with a binary insertion sort. For a comparator that does order its values
// the result is simply a stable sort.
//
// A comparator result is read like the one of JavaScript: negative when the
// first value comes first.
func Sort(items []Value, cmp func(a, b Value) float64) {
	// Elements that are undefined always sort last, without being compared.
	undefinedCount := 0
	rest := items[:0]
	for _, item := range items {
		if IsUndefined(item) {
			undefinedCount++
			continue
		}
		rest = append(rest, item)
	}
	for i := len(items) - undefinedCount; i < len(items); i++ {
		items[i] = Undefined
	}
	a := items[:len(items)-undefinedCount]

	if len(a) < 2 {
		return
	}
	runLength := countAndMakeRun(a, cmp)
	binaryInsertionSort(a, runLength, cmp)
}

// countAndMakeRun returns the length of the ordered run at the start of a,
// reversing it when it runs downwards.
func countAndMakeRun(a []Value, cmp func(a, b Value) float64) int {
	if len(a) < 2 {
		return 1
	}
	runLength := 2
	isDescending := cmp(a[1], a[0]) < 0
	previous := a[1]
	for i := 2; i < len(a); i++ {
		order := cmp(a[i], previous)
		if isDescending {
			if order >= 0 {
				break
			}
		} else if order < 0 {
			break
		}
		previous = a[i]
		runLength++
	}
	if isDescending {
		for i, j := 0, runLength-1; i < j; i, j = i+1, j-1 {
			a[i], a[j] = a[j], a[i]
		}
	}
	return runLength
}

// binaryInsertionSort inserts the elements from start on into the sorted part
// of a that comes before them.
func binaryInsertionSort(a []Value, start int, cmp func(a, b Value) float64) {
	if start == 0 {
		start = 1
	}
	for ; start < len(a); start++ {
		left, right := 0, start
		pivot := a[right]
		for left < right {
			mid := left + (right-left)/2
			if cmp(pivot, a[mid]) < 0 {
				right = mid
			} else {
				left = mid + 1
			}
		}
		for p := start; p > left; p-- {
			a[p] = a[p-1]
		}
		a[left] = pivot
	}
}
