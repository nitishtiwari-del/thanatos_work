package jinja

// popKwarg mirrors kwargs.pop(name) for macro and method calls: a
// missing key means the value is absent, never an error.
func popKwarg(d *Dict, name string) (Value, bool) {
	if d == nil {
		return nil, false
	}
	if v, ok := d.Get(mkStr(name)); ok {
		d.delKey(mkStr(name))
		return v, true
	}
	return nil, false
}

// delKwarg removes a keyword argument without looking at it.
func delKwarg(d *Dict, name string) {
	if d == nil {
		return
	}
	d.delKey(mkStr(name))
}
