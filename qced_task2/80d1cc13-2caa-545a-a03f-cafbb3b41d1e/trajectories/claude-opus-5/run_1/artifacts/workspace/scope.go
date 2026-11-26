package glom

// pyScope is collections.ChainMap, as glom uses it for the scope.
type pyScope struct {
	maps []*pyDict
	// attrs holds instance attributes set on the ChainMap object itself,
	// which are not part of the mapping
	attrs *pyDict
}

func (s *pyScope) typ() *pyType { return clsChainMap }

func newScope(d *pyDict) *pyScope {
	return &pyScope{maps: []*pyDict{d}}
}

func (s *pyScope) newChild(d *pyDict) *pyScope {
	if d == nil {
		d = newDict()
	}
	maps := make([]*pyDict, 0, len(s.maps)+1)
	maps = append(maps, d)
	maps = append(maps, s.maps...)
	return &pyScope{maps: maps}
}

func (s *pyScope) getOK(key Value) (Value, bool) {
	for _, m := range s.maps {
		if v, ok := m.getItemOK(key); ok {
			return v, true
		}
	}
	return nil, false
}

func (s *pyScope) getItem(key Value) Value {
	if v, ok := s.getOK(key); ok {
		return v
	}
	raiseExc(newKeyError(key))
	return nil
}

// get is ChainMap.get(key, default).
func (s *pyScope) get(key Value, def Value) Value {
	if v, ok := s.getOK(key); ok {
		return v
	}
	return def
}

func (s *pyScope) setItem(key, val Value) { s.maps[0].setItem(key, val) }

func (s *pyScope) delItem(key Value) {
	if !s.maps[0].delItem(key) {
		raiseExc(newKeyError(key))
	}
}

func (s *pyScope) contains(key Value) bool {
	_, ok := s.getOK(key)
	return ok
}

func (s *pyScope) update(other Value) {
	switch o := other.(type) {
	case *pyDict:
		for _, e := range o.items() {
			s.setItem(e.key, e.val)
		}
	case *pyScope:
		for _, e := range o.flatten().items() {
			s.setItem(e.key, e.val)
		}
	default:
		s.maps[0].update(other)
	}
}

// flatten is dict(chainmap).
func (s *pyScope) flatten() *pyDict {
	d := newDict()
	for i := len(s.maps) - 1; i >= 0; i-- {
		for _, e := range s.maps[i].items() {
			d.setItem(e.key, e.val)
		}
	}
	return d
}
