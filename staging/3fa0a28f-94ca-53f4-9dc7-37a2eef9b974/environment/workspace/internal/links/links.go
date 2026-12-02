// Package links is the Go-toolchain version-chain link table, re-created
// faithfully and offline. The chain is 1.13 -> 1.16 -> 1.19 -> 1.22. Each link
// carries the toolchain defaults observable at that version that differ from an
// adjacent link. The link order is load-bearing: an entry is folded forward
// through the links in THIS order, with the prior link's accumulator as the next
// link's input, so an effect introduced at one link compounds into every later
// link.
package links

// Chain is the pinned Go-toolchain chain, in order. The terminal link is the one
// a checker grades.
var Chain = []string{"1.13", "1.16", "1.19", "1.22"}

// Landing links of each toolchain default. A default is ACTIVE at a link if the
// link's version is at or past the landing link in Chain order.
const (
	ErrorsIsFrom      = "1.13" // errors.Is / %w wrapping lands in Go 1.13
	TitleDeprecFrom   = "1.19" // strings.Title deprecated in Go 1.18, recorded from 1.19
	RandAutoseedFrom  = "1.22" // global math/rand auto-seeded from Go 1.20, terminal link here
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

// ActiveAt reports whether a default landing at ``landing`` is active at ``link``.
func ActiveAt(landing, link string) bool {
	return Index(link) >= Index(landing)
}
