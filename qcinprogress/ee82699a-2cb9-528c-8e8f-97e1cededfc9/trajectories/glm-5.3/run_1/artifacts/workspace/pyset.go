// CPython 3.12 set object simulation: table probing and iteration order.
//
// Copyright (c) 2001, 2002 Zope Foundation and Contributors.
// All Rights Reserved.
//
// This software is subject to the provisions of the Zope Public License,
// Version 2.1 (ZPL).  A copy of the ZPL should accompany this distribution.
// THIS SOFTWARE IS PROVIDED "AS IS" AND ANY AND ALL EXPRESS OR IMPLIED
// WARRANTIES ARE DISCLAIMED, INCLUDING, BUT NOT LIMITED TO, THE IMPLIED
// WARRANTIES OF TITLE, MERCHANTABILITY, AGAINST INFRINGEMENT, AND FITNESS
// FOR A PARTICULAR PURPOSE.
//
// Modified 2026-11-10 as part of the migration of Chameleon to Go.

package chameleon

import "math/big"

const (
	setMinSize      = 8
	setLinearProbes = 9
	setPerturbShift = 5
)

var setDummy = &markerVal{name: "dummy"}

type setSlot struct {
	key  Value // nil: unused; setDummy: deleted
	hash int64
}

type pySetT struct {
	table  []setSlot
	mask   int64
	fill   int64 // active + dummy
	used   int64
	finger int64
}

type pyFrozenSetT struct{ pySetT }

func (pySetT) pyval()       {}
func (pyFrozenSetT) pyval() {}

func newSetVal() *pySetT {
	s := &pySetT{}
	s.table = make([]setSlot, setMinSize)
	s.mask = setMinSize - 1
	return s
}

func newFrozenSetVal() *pyFrozenSetT {
	s := &pyFrozenSetT{}
	s.table = make([]setSlot, setMinSize)
	s.mask = setMinSize - 1
	return s
}

// Set returns a new set holding the items, or Python's TypeError.
func Set(items ...Value) (Value, error) {
	s := newSetVal()
	for _, it := range items {
		if err := s.add(it); err != nil {
			return nil, err
		}
	}
	return s, nil
}

func (s *pySetT) resize(minused int64) {
	newsize := int64(setMinSize)
	for newsize <= minused {
		newsize <<= 1
	}
	old := s.table
	s.table = make([]setSlot, newsize)
	s.mask = newsize - 1
	s.fill = s.used
	// Refit entries in table order (as set_table_resize does).
	for i := range old {
		e := &old[i]
		if e.key == nil || e.key == Value(setDummy) {
			continue
		}
		s.insertClean(e.key, e.hash)
	}
}

func (s *pySetT) insertClean(key Value, hash int64) {
	i := hash & s.mask
	perturb := uint64(hash)
	for {
		if s.table[i].key == nil {
			s.table[i] = setSlot{key, hash}
			return
		}
		perturb >>= setPerturbShift
		i = (i*5 + int64(perturb) + 1) & s.mask
	}
}

// lookup finds the slot for key: returns index of the matching entry (or -1)
// and a free slot index for insertion.
func (s *pySetT) lookup(key Value, hash int64) (entry int64, free int64) {
	i := hash & s.mask
	free = -1
	if s.table[i].key == nil {
		return -1, i
	}
	if s.match(&s.table[i], key, hash) {
		return i, -1
	}
	probes := int64(0)
	if i+setLinearProbes <= s.mask {
		probes = i + setLinearProbes
	}
	line := i + 1
	for probes > 0 {
		if s.table[line].key == nil {
			if free == -1 {
				free = line
			}
			return -1, free
		}
		if s.match(&s.table[line], key, hash) {
			return line, -1
		}
		line++
		probes--
	}
	perturb := uint64(hash)
	for {
		i = (i*5 + int64(perturb) + 1) & s.mask
		if s.table[i].key == nil {
			if free == -1 {
				free = i
			}
			return -1, free
		}
		if s.match(&s.table[i], key, hash) {
			return i, -1
		}
		probes = 0
		if i+setLinearProbes <= s.mask {
			probes = i + setLinearProbes
		}
		line = i + 1
		for probes > 0 {
			if s.table[line].key == nil {
				if free == -1 {
					free = line
				}
				return -1, free
			}
			if s.match(&s.table[line], key, hash) {
				return line, -1
			}
			line++
			probes--
		}
		perturb >>= setPerturbShift
	}
}

func (s *pySetT) match(e *setSlot, key Value, hash int64) bool {
	if e.hash != hash {
		return false
	}
	if e.key == key {
		return true
	}
	eq, err := pyEq(e.key, key)
	return err == nil && eq
}

func (s *pySetT) contains(key Value) (bool, error) {
	h, err := pyHash(key)
	if err != nil {
		return false, err
	}
	idx, _ := s.lookup(key, h)
	return idx >= 0, nil
}

func (s *pySetT) add(key Value) error {
	h, err := pyHash(key)
	if err != nil {
		return err
	}
	idx, free := s.lookup(key, h)
	if idx >= 0 {
		return nil
	}
	if free == -1 {
		free = h & s.mask
	}
	s.table[free] = setSlot{key, h}
	s.fill++
	s.used++
	if s.fill*5 >= s.mask*3 {
		n := s.used * 4
		if s.used > 50000 {
			n = s.used * 2
		}
		s.resize(n)
	}
	return nil
}

// discard removes a key; reports membership.
func (s *pySetT) discard(key Value) (bool, error) {
	h, err := pyHash(key)
	if err != nil {
		return false, err
	}
	idx, _ := s.lookup(key, h)
	if idx < 0 {
		return false, nil
	}
	s.table[idx] = setSlot{setDummy, 0}
	s.used--
	return true, nil
}

// pop removes and returns the entry at or after finger (CPython set.pop).
func (s *pySetT) pop() (Value, bool) {
	i := s.finger & s.mask
	for {
		if s.table[i].key != nil && s.table[i].key != Value(setDummy) {
			key := s.table[i].key
			s.table[i] = setSlot{setDummy, 0}
			s.used--
			s.finger = i + 1
			if s.fill*5 < s.mask*3 {
				return key, true
			}
			n := s.used * 4
			if s.used > 50000 {
				n = s.used * 2
			}
			s.resize(n)
			return key, true
		}
		if s.used == 0 {
			return nil, false
		}
		i = (i + 1) & s.mask
	}
}

// keys returns the set's elements in table order.
func (s *pySetT) keys() []Value {
	var out []Value
	for i := range s.table {
		if s.table[i].key != nil && s.table[i].key != Value(setDummy) {
			out = append(out, s.table[i].key)
		}
	}
	return out
}

func setEq(a, b *pySetT) (bool, error) {
	for _, k := range a.keys() {
		h, err := pyHash(k)
		if err != nil {
			return false, err
		}
		idx, _ := b.lookup(k, h)
		if idx < 0 {
			return false, nil
		}
	}
	return true, nil
}

func setRepr(s *pySetT, frozen bool, self Value) (string, error) {
	keys := s.keys()
	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		r, err := reprOf(k)
		if err != nil {
			return "", err
		}
		parts = append(parts, r)
	}
	if frozen {
		if len(parts) == 0 {
			return "frozenset()", nil
		}
		return "frozenset({" + joinStrings(parts, ", ") + "})", nil
	}
	if len(parts) == 0 {
		return "set()", nil
	}
	return "{" + joinStrings(parts, ", ") + "}", nil
}

// buildSetLike creates a set of the same kind as proto, inserting in order.
func buildSetLike(proto Value, vals []Value) (*pySetT, error) {
	var s *pySetT
	if _, ok := proto.(*pyFrozenSetT); ok {
		f := newFrozenSetVal()
		s = &f.pySetT
	} else {
		s = newSetVal()
	}
	for _, v := range vals {
		if err := s.add(v); err != nil {
			return nil, err
		}
	}
	return s, nil
}

func frozenOf(vals []Value) (*pyFrozenSetT, error) {
	f := newFrozenSetVal()
	for _, v := range vals {
		if err := f.add(v); err != nil {
			return nil, err
		}
	}
	return f, nil
}

func joinStrings(parts []string, sep string) string {
	out := ""
	for i, p := range parts {
		if i > 0 {
			out += sep
		}
		out += p
	}
	return out
}

// setFromValues builds a set from a slice of values, for comprehensions.
func setFromValues(vals []Value) (*pySetT, error) {
	s := newSetVal()
	for _, v := range vals {
		if err := s.add(v); err != nil {
			return nil, err
		}
	}
	return s, nil
}

// bigOne is a shared constant.
var bigOne = big.NewInt(1)
