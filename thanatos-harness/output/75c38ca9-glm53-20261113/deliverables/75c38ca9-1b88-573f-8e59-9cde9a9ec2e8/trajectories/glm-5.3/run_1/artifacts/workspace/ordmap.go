package markdown2

// orderedMap mirrors a Python dict: it keeps the insertion order of its keys,
// which the original implementation relies on when iterating.
type orderedMap struct {
	keys []string
	vals map[string]string
}

func newOrderedMap() *orderedMap {
	return &orderedMap{vals: make(map[string]string)}
}

func (m *orderedMap) Len() int { return len(m.keys) }

func (m *orderedMap) Get(k string) (string, bool) {
	v, ok := m.vals[k]
	return v, ok
}

func (m *orderedMap) GetOr(k, def string) string {
	if v, ok := m.vals[k]; ok {
		return v
	}
	return def
}

// Has reports whether the key is present (even when empty).
func (m *orderedMap) Has(k string) bool {
	_, ok := m.vals[k]
	return ok
}

func (m *orderedMap) Set(k, v string) {
	if _, ok := m.vals[k]; !ok {
		m.keys = append(m.keys, k)
	}
	m.vals[k] = v
}

// SetIfAbsent implements dict.setdefault.
func (m *orderedMap) SetIfAbsent(k, v string) string {
	if existing, ok := m.vals[k]; ok {
		return existing
	}
	m.Set(k, v)
	return v
}

func (m *orderedMap) Delete(k string) {
	if _, ok := m.vals[k]; !ok {
		return
	}
	delete(m.vals, k)
	for i, key := range m.keys {
		if key == k {
			m.keys = append(m.keys[:i], m.keys[i+1:]...)
			break
		}
	}
}

// Keys returns the keys in insertion order.
func (m *orderedMap) Keys() []string { return m.keys }

// Copy returns a shallow copy with the same insertion order.
func (m *orderedMap) Copy() *orderedMap {
	out := newOrderedMap()
	for _, k := range m.keys {
		out.Set(k, m.vals[k])
	}
	return out
}

// Values returns the values in insertion order.
func (m *orderedMap) Values() []string {
	out := make([]string, 0, len(m.keys))
	for _, k := range m.keys {
		out = append(out, m.vals[k])
	}
	return out
}

// Items returns the key/value pairs in insertion order.
func (m *orderedMap) Items() []struct{ Key, Val string } {
	out := make([]struct{ Key, Val string }, 0, len(m.keys))
	for _, k := range m.keys {
		out = append(out, struct{ Key, Val string }{k, m.vals[k]})
	}
	return out
}

// orderedAnyMap is an insertion-ordered map with arbitrary values, used for
// metadata.
type orderedAnyMap struct {
	keys []string
	vals map[string]any
}

func newOrderedAnyMap() *orderedAnyMap {
	return &orderedAnyMap{vals: make(map[string]any)}
}

func (m *orderedAnyMap) Len() int { return len(m.keys) }

func (m *orderedAnyMap) Get(k string) (any, bool) {
	v, ok := m.vals[k]
	return v, ok
}

func (m *orderedAnyMap) Has(k string) bool {
	_, ok := m.vals[k]
	return ok
}

func (m *orderedAnyMap) Set(k string, v any) {
	if _, ok := m.vals[k]; !ok {
		m.keys = append(m.keys, k)
	}
	m.vals[k] = v
}

func (m *orderedAnyMap) Keys() []string { return m.keys }

func (m *orderedAnyMap) Items() []struct {
	Key string
	Val any
} {
	out := make([]struct {
		Key string
		Val any
	}, 0, len(m.keys))
	for _, k := range m.keys {
		out = append(out, struct {
			Key string
			Val any
		}{k, m.vals[k]})
	}
	return out
}
