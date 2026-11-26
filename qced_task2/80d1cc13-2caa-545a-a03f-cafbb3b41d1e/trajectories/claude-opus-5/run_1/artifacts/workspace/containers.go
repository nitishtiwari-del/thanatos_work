package glom

// ---------------------------------------------------------------- dict

type dictEntry struct {
	key, val Value
	hash     int64
	dead     bool
}

type pyDict struct {
	entries []dictEntry
	index   map[int64][]int
	count   int
	cls     *pyType
}

func (d *pyDict) typ() *pyType {
	if d.cls != nil {
		return d.cls
	}
	return clsDict
}

func newDict() *pyDict {
	return &pyDict{index: map[int64][]int{}}
}

// NewDict returns a dict built as dict(zip(keys, values)) is, or the
// TypeError Python raises for an unhashable key.
func NewDict(keys, values []Value) (res Value, err error) {
	defer func() {
		if r := recover(); r != nil {
			res, err = nil, panicToError(r)
		}
	}()
	d := newDict()
	n := len(keys)
	if len(values) < n {
		n = len(values)
	}
	for i := 0; i < n; i++ {
		d.setItem(keys[i], values[i])
	}
	return d, nil
}

func (d *pyDict) len() int { return d.count }

func (d *pyDict) items() []dictEntry {
	out := make([]dictEntry, 0, d.count)
	for _, e := range d.entries {
		if !e.dead {
			out = append(out, e)
		}
	}
	return out
}

func (d *pyDict) keys() []Value {
	out := make([]Value, 0, d.count)
	for _, e := range d.entries {
		if !e.dead {
			out = append(out, e.key)
		}
	}
	return out
}

func (d *pyDict) find(key Value) int {
	h := pyHash(key)
	for _, i := range d.index[h] {
		e := &d.entries[i]
		if e.dead {
			continue
		}
		if e.key == key || pyEq(e.key, key) {
			return i
		}
	}
	return -1
}

func (d *pyDict) setItem(key, val Value) {
	if i := d.find(key); i >= 0 {
		d.entries[i].val = val
		return
	}
	h := pyHash(key)
	d.entries = append(d.entries, dictEntry{key: key, val: val, hash: h})
	d.index[h] = append(d.index[h], len(d.entries)-1)
	d.count++
}

func (d *pyDict) getItemOK(key Value) (Value, bool) {
	if i := d.find(key); i >= 0 {
		return d.entries[i].val, true
	}
	return nil, false
}

// getItem raises KeyError when the key is absent.
func (d *pyDict) getItem(key Value) Value {
	if v, ok := d.getItemOK(key); ok {
		return v
	}
	raiseExc(newKeyError(key))
	return nil
}

func (d *pyDict) delItem(key Value) bool {
	i := d.find(key)
	if i < 0 {
		return false
	}
	d.entries[i].dead = true
	d.entries[i].key = nil
	d.entries[i].val = nil
	d.count--
	return true
}

func (d *pyDict) contains(key Value) bool { return d.find(key) >= 0 }

func (d *pyDict) copy() *pyDict {
	n := newDict()
	n.cls = d.cls
	for _, e := range d.items() {
		n.setItem(e.key, e.val)
	}
	return n
}

func (d *pyDict) update(other Value) {
	switch o := other.(type) {
	case *pyDict:
		for _, e := range o.items() {
			d.setItem(e.key, e.val)
		}
	case *pyScopeVars:
		for _, e := range o.dict.items() {
			d.setItem(e.key, e.val)
		}
	case *pyScope:
		for _, e := range o.flatten().items() {
			d.setItem(e.key, e.val)
		}
	default:
		seq := iterableItems(other, "dict update sequence")
		for i, item := range seq {
			pair := sequenceAsSlice(item)
			if pair == nil {
				raiseExc(typeErr("cannot convert dictionary update sequence element #%d to a sequence", i))
			}
			if len(pair) != 2 {
				raiseExc(valueErr("dictionary update sequence element #%d has length %d; 2 is required", i, len(pair)))
			}
			d.setItem(pair[0], pair[1])
		}
	}
}

// ---------------------------------------------------------------- set

type setEntry struct {
	key   Value
	hash  int64
	used  bool
	dummy bool
}

type pySet struct {
	table  []setEntry
	mask   int
	fill   int
	used   int
	frozen bool
}

func (s *pySet) typ() *pyType {
	if s.frozen {
		return clsFrozen
	}
	return clsSet
}

const setMinSize = 8
const linearProbes = 9
const perturbShift = 5

func newSet(frozen bool) *pySet {
	return &pySet{table: make([]setEntry, setMinSize), mask: setMinSize - 1, frozen: frozen}
}

// NewSet returns set(items), or the TypeError for an unhashable item.
func NewSet(items ...Value) (res Value, err error) {
	defer func() {
		if r := recover(); r != nil {
			res, err = nil, panicToError(r)
		}
	}()
	s := newSet(false)
	for _, it := range items {
		s.add(it)
	}
	return s, nil
}

// NewFrozenSet returns frozenset(items), or the TypeError for an unhashable
// item.
func NewFrozenSet(items ...Value) (res Value, err error) {
	defer func() {
		if r := recover(); r != nil {
			res, err = nil, panicToError(r)
		}
	}()
	s := newSet(true)
	for _, it := range items {
		s.add(it)
	}
	return s, nil
}

func (s *pySet) elems() []Value {
	out := make([]Value, 0, s.used)
	for i := range s.table {
		if s.table[i].used {
			out = append(out, s.table[i].key)
		}
	}
	return out
}

func (s *pySet) contains(key Value) bool {
	h := pyHash(key)
	i := int(uint64(h) & uint64(s.mask))
	perturb := uint64(h)
	for {
		probes := 0
		if i+linearProbes <= s.mask {
			probes = linearProbes
		}
		j := i
		for k := 0; ; k++ {
			e := &s.table[j]
			if !e.used && !e.dummy {
				return false
			}
			if e.used && e.hash == h && (e.key == key || pyEq(e.key, key)) {
				return true
			}
			if k >= probes {
				break
			}
			j++
		}
		perturb >>= perturbShift
		i = int((uint64(i)*5 + 1 + perturb) & uint64(s.mask))
	}
}

// add implements CPython's set_add_entry.
func (s *pySet) add(key Value) {
	h := pyHash(key)
	for {
		i := int(uint64(h) & uint64(s.mask))
		perturb := uint64(h)
		freeslot := -1
		for {
			probes := 0
			if i+linearProbes <= s.mask {
				probes = linearProbes
			}
			j := i
			for k := 0; ; k++ {
				e := &s.table[j]
				if !e.used && !e.dummy {
					// found unused or dummy
					if freeslot >= 0 {
						s.used++
						s.table[freeslot] = setEntry{key: key, hash: h, used: true}
						return
					}
					s.fill++
					s.used++
					s.table[j] = setEntry{key: key, hash: h, used: true}
					if s.fill*5 >= s.mask*3 {
						n := s.used * 4
						if s.used > 50000 {
							n = s.used * 2
						}
						s.resize(n)
					}
					return
				}
				if e.used && e.hash == h && (e.key == key || pyEq(e.key, key)) {
					return
				}
				if e.dummy && freeslot < 0 {
					freeslot = j
				}
				if k >= probes {
					break
				}
				j++
			}
			perturb >>= perturbShift
			i = int((uint64(i)*5 + 1 + perturb) & uint64(s.mask))
		}
	}
}

func (s *pySet) discard(key Value) bool {
	h := pyHash(key)
	i := int(uint64(h) & uint64(s.mask))
	perturb := uint64(h)
	for {
		probes := 0
		if i+linearProbes <= s.mask {
			probes = linearProbes
		}
		j := i
		for k := 0; ; k++ {
			e := &s.table[j]
			if !e.used && !e.dummy {
				return false
			}
			if e.used && e.hash == h && (e.key == key || pyEq(e.key, key)) {
				s.table[j] = setEntry{dummy: true}
				s.used--
				return true
			}
			if k >= probes {
				break
			}
			j++
		}
		perturb >>= perturbShift
		i = int((uint64(i)*5 + 1 + perturb) & uint64(s.mask))
	}
}

func (s *pySet) resize(minused int) {
	newsize := setMinSize
	for newsize <= minused {
		newsize <<= 1
	}
	old := s.table
	s.table = make([]setEntry, newsize)
	s.mask = newsize - 1
	s.fill = s.used
	for i := range old {
		if old[i].used {
			setInsertClean(s.table, s.mask, old[i].key, old[i].hash)
		}
	}
}

func setInsertClean(table []setEntry, mask int, key Value, h int64) {
	perturb := uint64(h)
	i := int(uint64(h) & uint64(mask))
	for {
		if !table[i].used {
			table[i] = setEntry{key: key, hash: h, used: true}
			return
		}
		if i+linearProbes <= mask {
			j := i
			for k := 0; k < linearProbes; k++ {
				j++
				if !table[j].used {
					table[j] = setEntry{key: key, hash: h, used: true}
					return
				}
			}
		}
		perturb >>= perturbShift
		i = int((uint64(i)*5 + 1 + perturb) & uint64(mask))
	}
}

// merge implements CPython's set_merge, used by set(aset) and set.copy().
func (s *pySet) merge(other *pySet) {
	if other == s || other.used == 0 {
		return
	}
	if (s.fill+other.used)*5 >= s.mask*3 {
		s.resize((s.used + other.used) * 2)
	}
	if s.fill == 0 && s.mask == other.mask && other.fill == other.used {
		for i := 0; i <= other.mask; i++ {
			if other.table[i].used {
				s.table[i] = other.table[i]
			}
		}
		s.fill = other.fill
		s.used = other.used
		return
	}
	if s.fill == 0 {
		s.fill = other.used
		s.used = other.used
		for i := 0; i <= other.mask; i++ {
			if other.table[i].used {
				setInsertClean(s.table, s.mask, other.table[i].key, other.table[i].hash)
			}
		}
		return
	}
	for i := 0; i <= other.mask; i++ {
		if other.table[i].used {
			s.add(other.table[i].key)
		}
	}
}

func (s *pySet) copySet() *pySet {
	n := newSet(s.frozen)
	n.merge(s)
	return n
}

// setFromValue builds a new set the way set(x)/frozenset(x) does.
func setFromValue(v Value, frozen bool) *pySet {
	s := newSet(frozen)
	switch o := v.(type) {
	case *pySet:
		s.merge(o)
	case *pyDict:
		for _, e := range o.items() {
			s.add(e.key)
		}
	default:
		for _, it := range iterableItems(v, "set") {
			s.add(it)
		}
	}
	return s
}
