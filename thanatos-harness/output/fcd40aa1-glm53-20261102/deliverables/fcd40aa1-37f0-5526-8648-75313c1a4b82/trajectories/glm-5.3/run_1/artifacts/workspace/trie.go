// Copyright (c) 2011, Mike Samuel
// All rights reserved.
//
// SPDX-License-Identifier: Apache-2.0 OR BSD-2-Clause
//
// Redistribution and use in source and binary forms, with or without
// modification, are permitted provided that the following conditions
// are met:
//
// Redistributions of source code must retain the above copyright
// notice, this list of conditions and the following disclaimer.
// Redistributions in binary form must reproduce the above copyright
// notice, this list of conditions and the following disclaimer in the
// documentation and/or other materials provided with the distribution.
// THIS SOFTWARE IS PROVIDED BY THE COPYRIGHT HOLDERS AND CONTRIBUTORS
// "AS IS" AND ANY EXPRESS OR IMPLIED WARRANTIES, INCLUDING, BUT NOT
// LIMITED TO, THE IMPLIED WARRANTIES OF MERCHANTABILITY AND FITNESS FOR
// A PARTICULAR PURPOSE ARE DISCLAIMED. IN NO EVENT SHALL THE COPYRIGHT
// OWNER OR CONTRIBUTORS BE LIABLE FOR ANY DIRECT, INDIRECT, INCIDENTAL,
// SPECIAL, EXEMPLARY, OR CONSEQUENTIAL DAMAGES (INCLUDING, BUT NOT
// LIMITED TO, PROCUREMENT OF SUBSTITUTE GOODS OR SERVICES; LOSS OF USE,
// DATA, OR PROFITS; OR BUSINESS INTERRUPTION) HOWEVER CAUSED AND ON ANY
// THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT LIABILITY, OR TORT
// (INCLUDING NEGLIGENCE OR OTHERWISE) ARISING IN ANY WAY OUT OF THE USE
// OF THIS SOFTWARE, EVEN IF ADVISED OF THE POSSIBILITY OF SUCH DAMAGE.

package htmlsanitizer

import "sort"

// trieEntry is one string/value pair that a trie maps.
type trieEntry[T any] struct {
	key   string
	value T
}

// trie separates punctuation tokens in a run of non-whitespace characters by
// preferring the longest punctuation string possible in a greedy left-to-right
// scan.
type trie[T any] struct {
	childMap []rune
	children []*trie[T]
	terminal bool
	value    T
	hasValue bool
}

// newTrie builds a trie over the given entries.  The entries are not modified.
func newTrie[T any](elements []trieEntry[T]) *trie[T] {
	sorted := make([]trieEntry[T], len(elements))
	copy(sorted, elements)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].key < sorted[j].key })
	return newTrieFromSorted(sorted, 0, 0, len(sorted))
}

// newTrieFromSorted builds the subtree for elements[start:end] at the given
// depth.  The elements must be sorted by key and unique.
func newTrieFromSorted[T any](elements []trieEntry[T], depth, start, end int) *trie[T] {
	t := &trie[T]{}
	pos := start
	t.terminal = depth == len(elements[pos].key)
	if t.terminal {
		t.value = elements[pos].value
		t.hasValue = true
		if pos+1 == end { // base case
			return t
		}
		pos++
	}
	var childCount int
	{
		last := rune(-1)
		for i := pos; i < end; i++ {
			ch := rune(elements[i].key[depth])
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
	lastCh := rune(elements[pos].key[depth])
	for i := pos + 1; i < end; i++ {
		ch := rune(elements[i].key[depth])
		if ch != lastCh {
			t.childMap[childIndex] = lastCh
			t.children[childIndex] = newTrieFromSorted(elements, depth+1, childStart, i)
			childIndex++
			childStart = i
			lastCh = ch
		}
	}
	t.childMap[childIndex] = lastCh
	t.children[childIndex] = newTrieFromSorted(elements, depth+1, childStart, end)
	return t
}

// isTerminal reports whether this node corresponds to a complete string in the
// input set.
func (t *trie[T]) isTerminal() bool { return t.terminal }

// getValue returns the value at this terminal node.
func (t *trie[T]) getValue() T { return t.value }

// lookup returns the child corresponding to the given character, or nil if
// there is no such child.
func (t *trie[T]) lookup(ch rune) *trie[T] {
	i := sort.Search(len(t.childMap), func(i int) bool { return t.childMap[i] >= ch })
	if i < len(t.childMap) && t.childMap[i] == ch {
		return t.children[i]
	}
	return nil
}

// lookupString returns the descendant of this trie corresponding to the string
// for this trie appended with s, or nil if there is no such descendant.
func (t *trie[T]) lookupString(s string) *trie[T] {
	for _, r := range s {
		t = t.lookup(r)
		if t == nil {
			break
		}
	}
	return t
}

func (t *trie[T]) contains(ch rune) bool {
	return t.lookup(ch) != nil
}

// toStringList appends all strings s such that lookupString(s) is terminal to
// strings in lexical order.
func (t *trie[T]) toStringList(strings *[]string) {
	t.toStringListWithPrefix("", strings)
}

func (t *trie[T]) toStringListWithPrefix(prefix string, strings *[]string) {
	if t.terminal {
		*strings = append(*strings, prefix)
	}
	for i, ch := range t.childMap {
		t.children[i].toStringListWithPrefix(prefix+string(ch), strings)
	}
}
