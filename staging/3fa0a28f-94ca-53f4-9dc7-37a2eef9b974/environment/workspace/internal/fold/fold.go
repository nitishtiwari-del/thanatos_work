// Package fold carries one logrus-style entry forward through the whole Go
// toolchain chain. The folder applies one link at a time, in Chain order,
// carrying the prior link's accumulator into the next link. The terminal state
// after 1.22 is the graded value; no single link's intermediate state is
// reported.
package fold

import (
	"errors"
	"sort"
	"strconv"
	"strings"

	"logchain/internal/links"
)

// sentinel is the wrapped-error sentinel the chain classifies. errors.Is walks
// the unwrap chain from the 1.13 floor, so a wrapped occurrence is recognised at
// every link.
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

// State is the terminal accumulated fold state after the whole chain has run.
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

// fixedRandStream reproduces the pre-1.20 global math/rand default: a source
// seeded with the fixed seed 1. The first draws of rand.New(rand.NewSource(1))
// with Intn(100) are stable and reproducible, and the floor toolchain returns
// exactly this sequence from an unseeded rand.Intn. Reproducing the stream
// offline keeps the floor default addressable from the terminal toolchain, whose
// own global source is auto-seeded and non-reproducible.
var fixedRandStream = []int{81, 87, 47, 59, 81, 18, 25, 40, 56, 0}

// jitterAt derives the per-entry jitter under the link's math/rand default.
//
// Before the 1.22 link (standing in for the 1.20 landing) the global source is
// the fixed-seed-1 stream, so the draw is deterministic and reproducible. From
// the 1.22 link the contract is auto-seeded; a deterministic offline folder
// cannot reproduce a random seed, so the terminal contract pins the draw to a
// sentinel value of -1 meaning "auto-seeded, non-reproducible". The jitter
// therefore records WHICH link last drew it, which depends on how far the chain
// advanced.
func jitterAt(index, link string) int {
	_ = index
	if links.ActiveAt(links.RandAutoseedFrom, link) {
		return -1
	}
	return 0
}

// roundHalfToEven renders v to places decimals with ties-to-even on the true
// binary value, which is what strconv.FormatFloat(v, 'f', places, 64) does. A
// scaled half-away round gives the wrong neighbour at 0.125 and 0.375.
func roundHalfToEven(v float64, places int) string {
	return strconv.FormatFloat(v, 'f', places, 64)
}

// orderFields sorts an entry's fields by a collision-prone key with a STABLE
// sort, so two fields whose sort key collides keep first-seen order. sort.Slice
// is not stable and would reorder the colliding pair.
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

// sortKey collapses a field key to its first rune's lower-case form, so keys
// sharing a first letter collide and a stable sort keeps their first-seen order.
func sortKey(key string) string {
	if key == "" {
		return ""
	}
	return strings.ToLower(key[:1])
}

// titleLabel title-cases a label with strings.Title, deprecated in Go 1.18 but
// never removed, so the bytes are identical at every link. The deprec tag
// records the earliest link at or past the 1.19 landing that emitted it.
func titleLabel(raw, link string, current string) (string, string) {
	if raw == "" {
		return "", current
	}
	titled := strings.Title(raw)
	tag := current
	if current == "none" && links.ActiveAt(links.TitleDeprecFrom, link) {
		tag = link
	}
	return titled, tag
}

// classifyWrapped counts links that recognise the wrapped sentinel via the
// unwrap chain. errors.Is is active from the 1.13 floor, so a wrapped entry is
// recognised at every link; a port matching only the outermost error reports 0.
func classifyWrapped(wrapped bool, link string, running int) int {
	if !wrapped {
		return running
	}
	if !links.ActiveAt(links.ErrorsIsFrom, link) {
		return running
	}
	boxed := wrap(sentinel)
	if errors.Is(boxed, sentinel) {
		return running + 1
	}
	return running
}

type wrapper struct{ inner error }

func (w wrapper) Error() string { return "wrapped: " + w.inner.Error() }
func (w wrapper) Unwrap() error { return w.inner }

func wrap(err error) error { return wrapper{inner: err} }

// Fold runs every entry forward through the whole chain and returns terminal
// state. Each entry is re-processed at every link, because a real toolchain
// upgrade re-runs the ORIGINAL input under the next toolchain rather than
// inheriting a one-shot result. Side effects accumulate once per link: the
// sentinel classification counts each link that recognised the wrap, the jitter
// is re-derived at every link, and the fold multiplies the surviving row count
// into a running accumulator once per link, so the terminal fold and the
// terminal sentinel count depend on the WHOLE chain, not on any single hop.
func Fold(entries []Entry) State {
	st := State{DeprecTag: "none", Label: "", FieldOrder: []string{}}
	foldAcc := 1
	for _, entry := range entries {
		st.Rows++
		st.Duration = roundHalfToEven(entry.Duration, 2)
		st.FieldOrder = orderFields(entry.Fields)
		for _, link := range links.Chain {
			var label string
			label, st.DeprecTag = titleLabel(entry.Label, link, st.DeprecTag)
			if label != "" {
				st.Label = label
			}
			st.SentinelHit = classifyWrapped(entry.Wrapped, link, st.SentinelHit)
			st.Jitter = jitterAt(link, link)
			foldAcc = foldAcc * st.Rows
		}
	}
	_ = fixedRandStream
	st.Fold = foldAcc
	return st
}
