package jinja

// clear implements dict.clear.
func (d *Dict) clear() {
	d.entries = nil
	d.index = nil
}

// copy implements dict.copy.
func (d *Dict) copy() *Dict {
	out := NewDict()
	out.entries = append([]dictEntry{}, d.entries...)
	out.rebuild()
	return out
}

// pop implements dict.pop.
func (d *Dict) pop(key Value) (Value, *Error) {
	if err := d.checkHashable(key); err != nil {
		return nil, err
	}
	if v, ok := d.get(key); ok {
		d.delKey(key)
		return v, nil
	}
	return nil, keyError(key)
}

// popitem implements dict.popitem, removing the last entry.
func (d *Dict) popitem() (Value, Value) {
	last := d.entries[len(d.entries)-1]
	d.entries = d.entries[:len(d.entries)-1]
	d.rebuild()
	return last.key, last.val
}

// updateFromDict merges keyword arguments into the dict.
func (d *Dict) updateFromDict(src *Dict) error {
	for _, e := range src.entries {
		if err := d.Set(e.key, e.val); err != nil {
			return err
		}
	}
	return nil
}

// updateFrom implements dict.update with a mapping or iterable.
func (d *Dict) updateFrom(src Value) error {
	if src == nil || src == None() {
		return nil
	}
	if sd, ok := src.(*Dict); ok {
		return d.updateFromDict(sd)
	}
	if isUndefined(src) {
		return err2Error(src.(*undefinedT).fail(nil))
	}
	items, ok, gerr := seqItemsForUpdate(src)
	if gerr != nil {
		return gerr
	}
	if !ok {
		return typeError("'%s' object is not iterable", TypeName(src))
	}
	for i, it := range items {
		pair, ok, gerr := seqItemsForUpdate(it)
		if gerr != nil {
			return gerr
		}
		if !ok {
			return typeError("cannot convert dictionary update sequence element #%d to a sequence", i)
		}
		if len(pair) != 2 {
			return valueError("dictionary update sequence element #%d has length %d; 2 is required", i, len(pair))
		}
		if err := d.Set(pair[0], pair[1]); err != nil {
			return err
		}
	}
	return nil
}

// seqItemsForUpdate collects the items of an argument the way
// dict.update iterates it, strings included.
func seqItemsForUpdate(v Value) ([]Value, bool, *Error) {
	if s, ok := v.(strT); ok {
		r := []rune(s.s)
		out := make([]Value, 0, len(r))
		for _, c := range r {
			out = append(out, mkStr(string(c)))
		}
		return out, true, nil
	}
	if d, ok := v.(*Dict); ok {
		out := make([]Value, 0, d.Len())
		for _, e := range d.entries {
			out = append(out, tupleOf(e.key, e.val))
		}
		return out, true, nil
	}
	return iterableItems(v, true)
}

// keysView returns the dict keys view.
func (d *Dict) keysView() Value {
	return viewT{d: d, kind: viewKeys}
}

// valuesView returns the dict values view.
func (d *Dict) valuesView() Value {
	return viewT{d: d, kind: viewValues}
}

// itemsView returns the dict items view.
func (d *Dict) itemsView() Value {
	return viewT{d: d, kind: viewItems}
}
