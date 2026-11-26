package jinja

// loopVarsSlot returns the _loop_vars slot of the enclosing function
// when the frame is inside a loop body, mirroring the extra keyword
// the original passes to calls.
func (l *lowerer) loopVarsSlot(f *frame, ff *frame) refKey {
	if !f.loopFrame {
		return refKey{}
	}
	return l.funcSlot(ff, "_loop_vars")
}

// blockVarsSlot returns the _block_vars slot of the enclosing block
// function when the frame is a block frame.
func (l *lowerer) blockVarsSlot(f *frame, ff *frame) refKey {
	if !f.blockFrame {
		return refKey{}
	}
	return l.funcSlot(ff, "_block_vars")
}
