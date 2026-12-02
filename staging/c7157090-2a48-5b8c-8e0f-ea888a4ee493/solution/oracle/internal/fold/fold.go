// Package fold is the Go toolchain-chain fold, re-expressed for the terminal
// 1.22 runtime.
//
// The source split its behaviour across internal/chain/chain.go and
// internal/chain/replay.go; this port folds both into one package under a new
// path, because the migrated tree no longer carries the source marker layout.
// The chain table and every per-link version rule are encoded explicitly: the
// terminal toolchain cannot be trusted to reproduce an earlier link's behaviour,
// so each rule is gated on the link's position in the chain.
package fold

import (
	"math"
	"sort"
	"strconv"
)

// Chain is the pinned chain, in order. The terminal link is the one a checker
// grades.
var Chain = []string{"1.14", "1.17", "1.20", "1.22"}

// Landing links of each toolchain behaviour, mirrored from the source.
const (
	PerIterCaptureFrom = "1.22"
	DecimalRoundFrom   = "1.22"
	SpreadMergeFrom    = "1.17"
)

// ScalePlaces is the number of decimal places the weight is reported to.
const ScalePlaces = 1

// IndexOf returns the position of link in Chain, or -1.
func IndexOf(link string) int {
	for i, v := range Chain {
		if v == link {
			return i
		}
	}
	return -1
}

// ActiveAt is true when a behaviour that lands at landing is active at link.
func ActiveAt(landing, link string) bool {
	return IndexOf(link) >= IndexOf(landing)
}

// Constraint is one named constraint with a priority, in first-seen order.
type Constraint struct {
	Name     string
	Priority int
}

// Scenario is one resolution scenario folded through the chain.
type Scenario struct {
	Field       string
	HasValue    bool
	Weight      float64
	Constraints []Constraint
	Over        map[string]string
	OverOrder   []string
}

// FieldState is the terminal per-field state.
type FieldState struct {
	Defined  bool
	Weight   float64
	Messages []string
	Captured []string
}

// TerminalState is the whole terminal fold.
type TerminalState struct {
	Order     []string
	Terminal  map[string]FieldState
	Overrides map[string]string
	OverOrder []string
}

// definedAt is gated: a no-value field reads defaulted-absent before the terminal
// link and present-but-defaulted only at it, even though the terminal toolchain
// would give the live behaviour at every link.
func definedAt(hasValue bool, link string) bool {
	if hasValue {
		return true
	}
	return ActiveAt(PerIterCaptureFrom, link)
}

// roundWeightAt gates the decimal path behind the terminal link and uses the
// naive scale path before it. 0.35 is really 0.34999..., so the naive path
// reports 0.4 and the decimal path reports 0.3.
func roundWeightAt(value float64, link string) float64 {
	if ActiveAt(DecimalRoundFrom, link) {
		rounded, err := strconv.ParseFloat(strconv.FormatFloat(value, 'f', ScalePlaces, 64), 64)
		if err != nil {
			return value
		}
		return rounded
	}
	factor := math.Pow(10, float64(ScalePlaces))
	return math.Round(value*factor) / factor
}

// orderMessages orders by descending priority with a STABLE sort via
// sort.SliceStable, so equal priorities keep first-seen declaration order.
func orderMessages(constraints []Constraint) []string {
	indexed := make([]int, len(constraints))
	for i := range indexed {
		indexed[i] = i
	}
	sort.SliceStable(indexed, func(a, b int) bool {
		return constraints[indexed[a]].Priority > constraints[indexed[b]].Priority
	})
	out := make([]string, 0, len(indexed))
	for _, i := range indexed {
		out = append(out, constraints[i].Name)
	}
	return out
}

// capturedAt gates the per-iteration capture behind the terminal link. The
// terminal toolchain captures per-iteration for free, so before the terminal
// link the port reproduces the shared-variable last-value capture explicitly;
// from the terminal link onward it captures each constraint's own name.
func capturedAt(constraints []Constraint, link string) []string {
	captured := make([]string, 0, len(constraints))
	if ActiveAt(PerIterCaptureFrom, link) {
		for _, c := range constraints {
			name := c.Name
			captured = append(captured, name)
		}
		return captured
	}
	if len(constraints) == 0 {
		return captured
	}
	last := constraints[len(constraints)-1].Name
	for range constraints {
		captured = append(captured, last)
	}
	return captured
}

// mergeOverrides gates the merge behind the 1.17 link and stamps each override
// with the earliest link that could absorb it. A port that stamped 1.14 would
// diverge from the source.
func mergeOverrides(accumulated map[string]string, accOrder []string, over map[string]string, overOrder []string, link string) (map[string]string, []string) {
	if len(over) == 0 {
		return accumulated, accOrder
	}
	if !ActiveAt(SpreadMergeFrom, link) {
		return accumulated, accOrder
	}
	for _, name := range overOrder {
		if _, present := accumulated[name]; !present {
			accumulated[name] = link
			accOrder = append(accOrder, name)
		}
	}
	return accumulated, accOrder
}

// Replay folds every scenario forward through the whole chain.
func Replay(scenarios []Scenario) TerminalState {
	order := []string{}
	terminal := map[string]FieldState{}
	overrides := map[string]string{}
	overOrder := []string{}
	terminalLink := Chain[len(Chain)-1]

	for _, scenario := range scenarios {
		// Side effects accumulate once per live link, so the terminal override
		// map depends on the whole chain, not on any single hop.
		for _, link := range Chain {
			overrides, overOrder = mergeOverrides(overrides, overOrder, scenario.Over, scenario.OverOrder, link)
		}
		field := scenario.Field
		state := FieldState{
			Defined:  definedAt(scenario.HasValue, terminalLink),
			Weight:   roundWeightAt(scenario.Weight, terminalLink),
			Messages: orderMessages(scenario.Constraints),
			Captured: capturedAt(scenario.Constraints, terminalLink),
		}
		if _, seen := terminal[field]; !seen {
			order = append(order, field)
		}
		terminal[field] = state
	}

	return TerminalState{Order: order, Terminal: terminal, Overrides: overrides, OverOrder: overOrder}
}
