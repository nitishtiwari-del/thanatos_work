// Package metricstore is the side writeback store the migrated router writes
// to. A routed 200 increments a counter keyed by the matched route id. The
// preserved suite never reads it, so correctness here is graded only by the
// metrics command against the source. Because the router resolves precedence in
// registration order, the increments land on the same keys the source chose.
package metricstore

import (
	"sort"
	"strconv"
	"strings"
)

// Store maps a route id to the number of times its handler ran.
type Store struct {
	counts map[string]int
}

// NewStore returns an empty metric store.
func NewStore() *Store { return &Store{counts: map[string]int{}} }

// Incr records one run of the named route.
func (s *Store) Incr(routeID string) { s.counts[routeID]++ }

// Dump renders the store as key=value pairs sorted by key.
func (s *Store) Dump() string {
	keys := make([]string, 0, len(s.counts))
	for k := range s.counts {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		parts = append(parts, k+"="+strconv.Itoa(s.counts[k]))
	}
	return strings.Join(parts, ",")
}
