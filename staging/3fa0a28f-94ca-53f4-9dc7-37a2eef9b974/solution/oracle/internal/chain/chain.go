// Package chain is the migrated terminal-toolchain fold. The source split its
// behaviour across internal/links and internal/fold; this port folds both into
// one package, because the migrated tree no longer carries the source marker
// layout. The chain table and every per-link toolchain rule are encoded
// explicitly: the terminal toolchain cannot be trusted to reproduce an earlier
// link's default, so each rule is gated on the link's position in the chain.
package chain

import (
	"errors"
	"sort"
	"strconv"
	"strings"
)

// Chain is the pinned Go-toolchain chain, in order. The terminal link is graded.
var Chain = []string{"1.13", "1.16", "1.19", "1.22"}

// Landing links of each toolchain default, mirrored from the source.
const (
	errorsIsFrom     = "1.13"
	titleDeprecFrom  = "1.19"
	randAutoseedFrom = "1.22"
)

// Index returns the position of a link in the chain, or -1 if absent.
func Index(link string) int {
	for i, l := range Chain {
		if l == link {
			return i
		}
	}
	return -1
}

func activeAt(landing, link string) bool { return Index(link) >= Index(landing) }

var sentinel = errors.New("logchain: throttled")

// Entry is one decoded log record folded through the chain.
type Entry struct {
	Level    string
	Message  string
	Duration float64
	Label    string
	Wrapped  bool
	Fields   []Field
}

// Field is one key/value pair of a logrus entry.
type Field struct {
	Key string
	Val string
}

// State is the terminal accumulated fold state after the whole chain.
type State struct {
	Rows        int
	Duration    string
	FieldOrder  []string
	Label       string
	DeprecTag   string
	SentinelHit int
	Jitter      int
	Fold        int
}

// jitterAt derives the per-entry jitter under the link's math/rand default. The
// terminal toolchain is auto-seeded, so the terminal contract is pinned to -1
// only from the 1.22 link; before it the floor is the deterministic fixed-seed
// stream, standing in as 0.
func jitterAt(link string) int {
	if activeAt(randAutoseedFrom, link) {
		return -1
	}
	return 0
}

func roundHalfToEven(v float64) string {
	return strconv.FormatFloat(v, 'f', 2, 64)
}

func sortKey(key string) string {
	if key == "" {
		return ""
	}
	return strings.ToLower(key[:1])
}

// orderFields keeps first-seen order on a collision with a STABLE sort. The
// terminal toolchain's sort.Slice is unstable and would reorder the colliding
// pair.
func orderFields(fields []Field) []string {
	cp := make([]Field, len(fields))
	copy(cp, fields)
	sort.SliceStable(cp, func(i, j int) bool {
		return sortKey(cp[i].Key) < sortKey(cp[j].Key)
	})
	order := make([]string, 0, len(cp))
	for _, f := range cp {
		order = append(order, f.Key)
	}
	return order
}

// titleLabel title-cases with strings.Title, deprecated on the terminal
// toolchain but still emitting identical bytes, and records the earliest link at
// or past the 1.19 landing as the deprec tag.
func titleLabel(raw, link, current string) (string, string) {
	if raw == "" {
		return "", current
	}
	titled := strings.Title(raw)
	tag := current
	if current == "none" && activeAt(titleDeprecFrom, link) {
		tag = link
	}
	return titled, tag
}

type wrapper struct{ inner error }

func (w wrapper) Error() string { return "wrapped: " + w.inner.Error() }
func (w wrapper) Unwrap() error { return w.inner }

// classifyWrapped counts links that recognise the wrapped sentinel via the
// unwrap chain, active from the 1.13 floor.
func classifyWrapped(wrapped bool, link string, running int) int {
	if !wrapped || !activeAt(errorsIsFrom, link) {
		return running
	}
	boxed := error(wrapper{inner: sentinel})
	if errors.Is(boxed, sentinel) {
		return running + 1
	}
	return running
}

// Fold runs every entry forward through the whole chain to terminal state. Each
// entry is re-processed at every link; the sentinel count, the jitter and the
// fold accumulate once per link, so the terminal fold and the terminal sentinel
// count depend on the whole chain, not on any single hop.
func Fold(entries []Entry) State {
	st := State{DeprecTag: "none", Label: "", FieldOrder: []string{}}
	foldAcc := 1
	for _, entry := range entries {
		st.Rows++
		st.Duration = roundHalfToEven(entry.Duration)
		st.FieldOrder = orderFields(entry.Fields)
		for _, link := range Chain {
			var label string
			label, st.DeprecTag = titleLabel(entry.Label, link, st.DeprecTag)
			if label != "" {
				st.Label = label
			}
			st.SentinelHit = classifyWrapped(entry.Wrapped, link, st.SentinelHit)
			st.Jitter = jitterAt(link)
			foldAcc = foldAcc * st.Rows
		}
	}
	st.Fold = foldAcc
	return st
}
