// Fold a resolution scenario forward through the whole Go toolchain chain.
//
// The replayer applies one link at a time, in Chain order, carrying the prior
// link's output into the next link. The terminal state after 1.22 is the graded
// value; no single link's intermediate state is reported.
package chain

import (
	"math"
	"sort"
	"strconv"
)

// Constraint is one named constraint with a priority, in first-seen declaration
// order.
type Constraint struct {
	Name     string
	Priority int
}

// Scenario is one resolution scenario folded through the chain.
type Scenario struct {
	Field string
	// Whether the resolved field carries an explicit value in the scenario.
	// A field with no explicit value is observable only through the
	// per-iteration capture flip at the terminal link.
	HasValue bool
	// The raw numeric weight boundary a constraint reports.
	Weight float64
	// Equal-and-unequal-priority constraint names, in first-seen order.
	Constraints []Constraint
	// Per-scenario group overrides absorbed only from the spread-merge link.
	Over map[string]string
	// Deterministic iteration order of the Over keys, since a Go map has none.
	OverOrder []string
}

// FieldState is the terminal per-field state.
type FieldState struct {
	Defined  bool
	Weight   float64
	Messages []string
	// Captured is the loop-variable capture result: the last constraint name
	// before the per-iteration link, each own name from it onward.
	Captured []string
}

// TerminalState is the whole terminal fold.
type TerminalState struct {
	Order     []string
	Terminal  map[string]FieldState
	Overrides map[string]string
	OverOrder []string
}

// definedAt mirrors the per-iteration flip for presence: a no-value field reads
// defaulted-absent before the terminal link and present-but-defaulted only at it.
func definedAt(hasValue bool, link string) bool {
	if hasValue {
		return true
	}
	return ActiveAt(PerIterCaptureFrom, link)
}

// roundWeightAt scales and rounds with the naive float64 path on the floor links
// and rounds the true decimal expansion half-to-even on the terminal link. 0.35
// is really 0.34999..., so the naive path reports 0.4 and the decimal path 0.3.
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

// orderMessages orders the constraint messages by descending priority with a
// STABLE sort, so two constraints of equal priority keep first-seen order.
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

// capturedAt reproduces the Go 1.22 loop-variable capture flip. Each constraint
// gets a deferred closure that reads the loop variable; the closures are resolved
// after the loop. Before the per-iteration link all closures share the one
// variable and read the LAST constraint name; from 1.22 onward each closure reads
// its own iteration's name. The terminal captured list is graded.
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

// mergeOverrides merges a link's group overrides into the accumulated map,
// stamped with the link. The merge is only taken from the 1.17 link, so a
// scenario's overrides cannot be absorbed at the 1.14 floor at all; the earliest
// link that can absorb them is 1.17. Each override value is replaced by the link
// at which it was first absorbed, so the terminal map records 1.17 for an override
// live from the floor, never 1.14. A port that merged at every link would stamp
// 1.14, which is the observable divergence. A key already present keeps its stamp.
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
		// map depends on the WHOLE chain, not on any single hop.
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
