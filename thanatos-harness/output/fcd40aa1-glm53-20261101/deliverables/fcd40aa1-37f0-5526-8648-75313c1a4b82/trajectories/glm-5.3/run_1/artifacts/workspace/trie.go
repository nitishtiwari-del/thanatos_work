// Copyright (c) 2011, Mike Samuel
// All rights reserved.
//
// SPDX-License-Identifier: Apache-2.0 OR BSD-2-Clause
//
// Redistribution and use in source and binary forms, with or without
// modification, are permitted provided that the above copyright
// notice, this list of conditions and the following disclaimer.
// Redistributions in binary form must reproduce the above copyright
// notice, this list of conditions and the following disclaimer in the
// documentation and/or other materials provided with the distribution.
// THIS SOFTWARE IS PROVIDED BY THE COPYRIGHT HOLDERS AND CONTRIBUTORS
// "AS IS" AND ANY EXPRESS OR IMPLIED WARRANTIES, INCLUDING, BUT NOT
// LIMITED TO, THE IMPLIED WARRANTIES OF MERCHANTABILITY AND FITNESS FOR
// A PARTICULAR PURPOSE ARE DISCLAIMED. IN NO EVENT SHALL THE
// COPYRIGHT HOLDER OR CONTRIBUTORS BE LIABLE FOR ANY DIRECT, INDIRECT,
// INCIDENTAL, SPECIAL, EXEMPLARY, OR CONSEQUENTIAL DAMAGES (INCLUDING,
// BUT NOT LIMITED TO, PROCUREMENT OF SUBSTITUTE GOODS OR SERVICES;
// LOSS OF USE, DATA, OR PROFITS; OR BUSINESS INTERRUPTION) HOWEVER
// CAUSED AND ON ANY THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT
// LIABILITY, OR TORT (INCLUDING NEGLIGENCE OR OTHERWISE) ARISING IN
// ANY WAY OUT OF THE USE OF THIS SOFTWARE, EVEN IF ADVISED OF THE
// POSSIBILITY OF SUCH DAMAGE.

package sanitize

import "sort"

// trie is a trie over runes, as the original's Trie: it lets a greedy
// left-to-right scan prefer the longest punctuation string possible.
type trie[T any] struct {
	childMap []rune
	children []*trie[T]
	terminal bool
	value    T
}

// newTrie builds a trie over the given elements, which must not be empty.
func newTrie[T any](elements map[string]T) *trie[T] {
	keys := make([]string, 0, len(elements))
	for k := range elements {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	entries := make([]trieEntry[T], 0, len(keys))
	for _, k := range keys {
		entries = append(entries, trieEntry[T]{k, elements[k]})
	}
	return subTrie(entries, 0, 0, len(entries))
}

type trieEntry[T any] struct {
	key   string
	value T
}

func subTrie[T any](elements []trieEntry[T], depth, start, end int) *trie[T] {
	t := &trie[T]{}
	pos := start
	t.terminal = depth == len([]rune(elements[pos].key))
	if t.terminal {
		t.value = elements[pos].value
		if pos+1 == end { // base case
			return t
		}
		pos++
	}
	// Count the distinct children at this depth.
	childCount := 0
	{
		last := rune(-1)
		for i := pos; i < end; i++ {
			ch := []rune(elements[i].key)[depth]
			if ch != last {
				childCount++
				last = ch
			}
		}
	}
	t.childMap = make([]rune, childCount)
	t.children = make([]*trie[T], childCount)
	childStart := pos
	childIndex := 0
	lastCh := []rune(elements[pos].key)[depth]
	for i := pos + 1; i < end; i++ {
		ch := []rune(elements[i].key)[depth]
		if ch != lastCh {
			t.childMap[childIndex] = lastCh
			t.children[childIndex] = subTrie(elements, depth+1, childStart, i)
			childIndex++
			childStart = i
			lastCh = ch
		}
	}
	t.childMap[childIndex] = lastCh
	t.children[childIndex] = subTrie(elements, depth+1, childStart, end)
	return t
}

// isTerminal reports whether this node corresponds to a complete string in
// the input set.
func (t *trie[T]) isTerminal() bool { return t.terminal }

// terminalValue returns the value at a terminal node.
func (t *trie[T]) terminalValue() T { return t.value }

// lookupRune returns the child for the given rune, or nil.
func (t *trie[T]) lookupRune(ch rune) *trie[T] {
	i := sort.Search(len(t.childMap), func(i int) bool { return t.childMap[i] >= ch })
	if i < len(t.childMap) && t.childMap[i] == ch {
		return t.children[i]
	}
	return nil
}

// lookupString returns the descendant for this trie's string appended with
// s, or nil if there is none.
func (t *trie[T]) lookupString(s string) *trie[T] {
	n := t
	for _, ch := range s {
		n = n.lookupRune(ch)
		if n == nil {
			break
		}
	}
	return n
}

// containsRune reports whether the trie has a child for ch.
func (t *trie[T]) containsRune(ch rune) bool {
	i := sort.Search(len(t.childMap), func(i int) bool { return t.childMap[i] >= ch })
	return i < len(t.childMap) && t.childMap[i] == ch
}

// strings lists every string s such that this.lookupString(s).isTerminal(), in
// lexical order.
func (t *trie[T]) strings() []string {
	var out []string
	t.appendStringsTo("", &out)
	return out
}

func (t *trie[T]) appendStringsTo(prefix string, out *[]string) {
	if t.terminal {
		*out = append(*out, prefix)
	}
	for i := range t.childMap {
		t.children[i].appendStringsTo(prefix+string(t.childMap[i]), out)
	}
}
