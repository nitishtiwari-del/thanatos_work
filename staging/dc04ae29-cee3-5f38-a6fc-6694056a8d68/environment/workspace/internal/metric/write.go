// Package metric is the side writeback store. A routed 200 increments a counter
// keyed by the MATCHED ROUTE ID. The preserved suite never reads this store, so
// a migration that preserves every status code while landing increments on a
// different key passes the visible suite and still corrupts the writeback; that
// survival is exactly what this slot grades.
package metric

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

// Dump renders the store as key=value pairs sorted by key, so the dump is a
// deterministic observable independent of map iteration order.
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
