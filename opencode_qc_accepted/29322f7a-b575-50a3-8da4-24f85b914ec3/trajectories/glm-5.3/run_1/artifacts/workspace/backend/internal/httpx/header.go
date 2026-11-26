// SPDX-FileCopyrightText: 2023-2026 Sayantan Santra <sayantan.santra689@gmail.com>
// SPDX-License-Identifier: MIT

package httpx

import (
	"strings"
)

// Header is an ordered, case-insensitive multi-map of header values. Keys are
// stored in the case they were set with; lookups are ASCII-case-insensitive,
// matching the http crate's HeaderMap.
type Header struct {
	entries []headerEntry
}

type headerEntry struct {
	key   string
	value string
}

// Add appends a value for the key.
func (h *Header) Add(key, value string) {
	h.entries = append(h.entries, headerEntry{key: key, value: value})
}

// Set replaces all values for the key.
func (h *Header) Set(key, value string) {
	h.removeAll(key)
	h.Add(key, value)
}

func (h *Header) removeAll(key string) {
	kept := h.entries[:0]
	for _, e := range h.entries {
		if !strings.EqualFold(e.key, key) {
			kept = append(kept, e)
		}
	}
	h.entries = kept
}

// Get returns the first value for the key, or "".
func (h *Header) Get(key string) string {
	for _, e := range h.entries {
		if strings.EqualFold(e.key, key) {
			return e.value
		}
	}
	return ""
}

// Values returns all values for the key.
func (h *Header) Values(key string) []string {
	var out []string
	for _, e := range h.entries {
		if strings.EqualFold(e.key, key) {
			out = append(out, e.value)
		}
	}
	return out
}

// Has reports whether the key is present.
func (h *Header) Has(key string) bool {
	for _, e := range h.entries {
		if strings.EqualFold(e.key, key) {
			return true
		}
	}
	return false
}

// Entries returns the raw entries in insertion order.
func (h *Header) Entries() []headerEntry {
	return h.entries
}
