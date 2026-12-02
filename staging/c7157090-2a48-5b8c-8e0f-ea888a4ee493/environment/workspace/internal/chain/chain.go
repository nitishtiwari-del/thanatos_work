// Package chain is the Go toolchain-chain link table, re-created faithfully and
// offline.
//
// The chain is 1.14 -> 1.17 -> 1.20 -> 1.22. Each link carries the toolchain
// behaviour that is observable at that version and that differs from an adjacent
// link. The link order is load-bearing: a scenario is folded forward through the
// links in THIS order, with the prior link's output as the next link's input, so
// an effect introduced at one link compounds into every later link.
package chain

// Chain is the pinned chain, in order. The terminal link is the one a checker
// grades.
var Chain = []string{"1.14", "1.17", "1.20", "1.22"}

// The link at which each toolchain behaviour lands. A behaviour is ACTIVE at a
// link if the link's version is at or past the landing link in Chain order.
const (
	PerIterCaptureFrom = "1.22" // per-iteration loop-variable capture from the 1.22 link
	DecimalRoundFrom   = "1.22" // the terminal link rounds the true decimal expansion
	SpreadMergeFrom    = "1.17" // group overrides are absorbed from the 1.17 link onward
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
