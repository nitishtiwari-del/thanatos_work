// Python set and frozenset, reproducing CPython 3.12's hash table layout so
// that iteration order matches.
// Ported to Go for Chameleon. Modified: 2026-11-01.

package py

const (
	setMinSize    = 8
	linearProbes  = 9
	perturbShift  = 5
	stateEmpty    = 0
	stateActive   = 1
	stateDummy    = 2
	setMaxPresize = 50000
)

type setEntry struct {
	key   Value
	hash  int64
	state int
}

// Set is a Python set or frozenset.
type Set struct {
	Host
	table  []setEntry
	mask   uint64
	fill   int
	used   int
	finger uint64
	frozen bool
	hashed int64
	hasHsh bool
}

// NewSet returns an empty set.
func NewSet() *Set {
	s := &Set{table: make([]setEntry, setMinSize), mask: setMinSize - 1}
	return s
}

// NewFrozenSet returns an empty frozenset.
func NewFrozenSet() *Set {
	s := NewSet()
	s.frozen = true
	return s
}

// Len returns the number of elements.
func (s *Set) Len() int { return s.used }

// IsFrozen reports whether this is a frozenset.
func (s *Set) IsFrozen() bool { return s.frozen }

// List returns the elements in table order.
func (s *Set) List() []Value {
	out := make([]Value, 0, s.used)
	for i := range s.table {
		if s.table[i].state == stateActive {
			out = append(out, s.table[i].key)
		}
	}
	return out
}

// Add inserts a value.
func (s *Set) Add(key Value) error {
	h, err := Hash(key)
	if err != nil {
		return err
	}
	return s.addEntry(key, h)
}

func (s *Set) addEntry(key Value, hash int64) error {
	for {
		mask := s.mask
		i := uint64(hash) & mask
		freeslot := -1
		perturb := uint64(hash)
		for {
			idx := int(i)
			probes := 0
			if i+linearProbes <= mask {
				probes = linearProbes
			}
			for j := 0; ; j++ {
				e := &s.table[idx]
				if e.state == stateEmpty {
					if freeslot >= 0 {
						s.table[freeslot].key = key
						s.table[freeslot].hash = hash
						s.table[freeslot].state = stateActive
						s.used++
						return nil
					}
					e.key = key
					e.hash = hash
					e.state = stateActive
					s.fill++
					s.used++
					if uint64(s.fill)*5 < mask*3 {
						return nil
					}
					minused := s.used * 4
					if s.used > setMaxPresize {
						minused = s.used * 2
					}
					s.resize(minused)
					return nil
				}
				if e.state == stateActive && e.hash == hash {
					eq, err := valueEqual(e.key, key)
					if err != nil {
						return err
					}
					if eq {
						return nil
					}
				} else if e.state == stateDummy && freeslot < 0 {
					freeslot = idx
				}
				if j >= probes {
					break
				}
				idx++
			}
			perturb >>= perturbShift
			i = (i*5 + 1 + perturb) & mask
		}
	}
}

func (s *Set) resize(minused int) {
	newsize := setMinSize
	for newsize <= minused {
		newsize <<= 1
	}
	old := s.table
	s.table = make([]setEntry, newsize)
	s.mask = uint64(newsize - 1)
	s.fill = s.used
	for i := range old {
		if old[i].state == stateActive {
			s.insertClean(old[i].key, old[i].hash)
		}
	}
}

func (s *Set) insertClean(key Value, hash int64) {
	mask := s.mask
	perturb := uint64(hash)
	i := uint64(hash) & mask
	for {
		idx := int(i)
		if s.table[idx].state == stateEmpty {
			s.table[idx] = setEntry{key: key, hash: hash, state: stateActive}
			return
		}
		if i+linearProbes <= mask {
			for j := 0; j < linearProbes; j++ {
				idx++
				if s.table[idx].state == stateEmpty {
					s.table[idx] = setEntry{key: key, hash: hash, state: stateActive}
					return
				}
			}
		}
		perturb >>= perturbShift
		i = (i*5 + 1 + perturb) & mask
	}
}

func (s *Set) lookup(key Value) (int, error) {
	h, err := Hash(key)
	if err != nil {
		return -1, err
	}
	return s.lookupHash(key, h)
}

func (s *Set) lookupHash(key Value, hash int64) (int, error) {
	mask := s.mask
	i := uint64(hash) & mask
	perturb := uint64(hash)
	for {
		idx := int(i)
		probes := 0
		if i+linearProbes <= mask {
			probes = linearProbes
		}
		for j := 0; ; j++ {
			e := &s.table[idx]
			if e.state == stateEmpty {
				return -1, nil
			}
			if e.state == stateActive && e.hash == hash {
				eq, err := valueEqual(e.key, key)
				if err != nil {
					return -1, err
				}
				if eq {
					return idx, nil
				}
			}
			if j >= probes {
				break
			}
			idx++
		}
		perturb >>= perturbShift
		i = (i*5 + 1 + perturb) & mask
	}
}

// Contains reports whether the set holds key.
func (s *Set) Contains(key Value) (bool, error) {
	if sub, ok := key.(*Set); ok && !sub.frozen {
		// CPython retries with a frozenset copy.
		f := sub.FrozenCopy()
		i, err := s.lookup(f)
		return i >= 0, err
	}
	i, err := s.lookup(key)
	return i >= 0, err
}

// Discard removes a key if present, reporting whether it was found.
func (s *Set) Discard(key Value) (bool, error) {
	i, err := s.lookup(key)
	if err != nil {
		return false, err
	}
	if i < 0 {
		return false, nil
	}
	s.table[i].key = nil
	s.table[i].hash = -1
	s.table[i].state = stateDummy
	s.used--
	return true, nil
}

// Pop removes and returns an arbitrary element.
func (s *Set) Pop() (Value, error) {
	if s.used == 0 {
		return nil, NewExc(KeyErrorType, NewStr("pop from an empty set"))
	}
	i := s.finger & s.mask
	for s.table[i].state != stateActive {
		i++
		if i > s.mask {
			i = 0
		}
	}
	key := s.table[i].key
	s.table[i].key = nil
	s.table[i].hash = -1
	s.table[i].state = stateDummy
	s.used--
	s.finger = i + 1
	return key, nil
}

// Clear empties the set.
func (s *Set) Clear() {
	s.table = make([]setEntry, setMinSize)
	s.mask = setMinSize - 1
	s.fill = 0
	s.used = 0
	s.finger = 0
}

// Copy returns a shallow copy, preserving table layout.
func (s *Set) Copy() *Set {
	out := &Set{table: make([]setEntry, len(s.table)), mask: s.mask,
		fill: s.fill, used: s.used, frozen: s.frozen}
	copy(out.table, s.table)
	return out
}

// FrozenCopy returns a frozenset with the same contents.
func (s *Set) FrozenCopy() *Set {
	out := s.Copy()
	out.frozen = true
	return out
}

// Merge adds all elements of another set, as CPython's set_merge does.
func (s *Set) Merge(other *Set) error {
	if s.fill == 0 && s.mask == other.mask && other.used == other.fill {
		s.table = make([]setEntry, len(other.table))
		copy(s.table, other.table)
		s.fill = other.fill
		s.used = other.used
		return nil
	}
	if (uint64(s.fill+other.used))*5 >= s.mask*3 {
		s.resize((s.used + other.used) * 2)
	}
	for i := range other.table {
		if other.table[i].state == stateActive {
			if err := s.addEntry(other.table[i].key, other.table[i].hash); err != nil {
				return err
			}
		}
	}
	return nil
}

func (s *Set) hashValue() (int64, error) {
	if s.hasHsh {
		return s.hashed, nil
	}
	var h uint64
	for i := range s.table {
		if s.table[i].state != stateActive {
			continue
		}
		h ^= shuffleBits(uint64(s.table[i].hash))
	}
	h ^= (uint64(s.used) + 1) * 1927868237
	h ^= (h >> 11) ^ (h >> 25)
	h = h*69069 + 907133923
	r := int64(h & uint64(hashModulus))
	if r == -1 {
		r = 590923713
	}
	s.hashed = r
	s.hasHsh = true
	return r, nil
}

func shuffleBits(h uint64) uint64 {
	return ((h ^ 89869747) ^ (h << 16)) * 3644798167
}

// SetFromValues builds a set from a slice of values.
func SetFromValues(items []Value, frozen bool) (*Set, error) {
	s := NewSet()
	s.frozen = frozen
	for _, it := range items {
		if err := s.Add(it); err != nil {
			return nil, err
		}
	}
	return s, nil
}

// IsSubset reports whether s is a subset of other.
func (s *Set) IsSubset(other *Set) (bool, error) {
	if s.used > other.used {
		return false, nil
	}
	for _, k := range s.List() {
		ok, err := other.Contains(k)
		if err != nil {
			return false, err
		}
		if !ok {
			return false, nil
		}
	}
	return true, nil
}

// Equal reports whether two sets hold the same elements.
func (s *Set) Equal(other *Set) (bool, error) {
	if s.used != other.used {
		return false, nil
	}
	return s.IsSubset(other)
}
