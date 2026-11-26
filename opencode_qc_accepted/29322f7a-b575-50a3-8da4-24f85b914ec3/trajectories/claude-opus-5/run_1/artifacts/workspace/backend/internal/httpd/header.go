// SPDX-FileCopyrightText: 2023-2026 Sayantan Santra <sayantan.santra689@gmail.com>
// SPDX-License-Identifier: MIT

package httpd

import "strings"

// Field is a single HTTP header field. Names are kept as received for requests
// and lowercased for responses, mirroring the original server's wire format.
type Field struct {
	Name  string
	Value string
}

// Header is an ordered list of header fields. Lookups are case insensitive.
type Header []Field

// Get returns the value of the first field with the given name.
func (h Header) Get(name string) (string, bool) {
	for _, f := range h {
		if strings.EqualFold(f.Name, name) {
			return f.Value, true
		}
	}
	return "", false
}

// Value returns the value of the first field with the given name, or "".
func (h Header) Value(name string) string {
	v, _ := h.Get(name)
	return v
}

// Has reports whether a field with the given name is present.
func (h Header) Has(name string) bool {
	_, ok := h.Get(name)
	return ok
}

// All returns the values of every field with the given name.
func (h Header) All(name string) []string {
	var out []string
	for _, f := range h {
		if strings.EqualFold(f.Name, name) {
			out = append(out, f.Value)
		}
	}
	return out
}

// Set replaces every existing field of that name with a single field.
func (h *Header) Set(name, value string) {
	h.Del(name)
	*h = append(*h, Field{Name: name, Value: value})
}

// Add appends a field without touching existing ones.
func (h *Header) Add(name, value string) {
	*h = append(*h, Field{Name: name, Value: value})
}

// Del removes every field with the given name.
func (h *Header) Del(name string) {
	out := (*h)[:0]
	for _, f := range *h {
		if !strings.EqualFold(f.Name, name) {
			out = append(out, f)
		}
	}
	*h = out
}
