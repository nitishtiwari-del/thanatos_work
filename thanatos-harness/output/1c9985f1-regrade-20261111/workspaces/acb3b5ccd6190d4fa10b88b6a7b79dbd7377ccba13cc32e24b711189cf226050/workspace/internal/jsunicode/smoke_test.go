// Copyright (c) 2018 Chris O'Hara <cohara87@gmail.com>
//
// Permission is hereby granted, free of charge, to any person obtaining a copy
// of this software and associated documentation files (the "Software"), to deal
// in the Software without restriction, including without limitation the rights
// to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
// copies of the Software, and to permit persons to whom the Software is
// furnished to do so, subject to the following conditions:
//
// The above copyright notice and this permission notice shall be included in
// all copies or substantial portions of the Software.
//
// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
// IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
// FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
// AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
// LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
// OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
// SOFTWARE.

package jsunicode

import "testing"

func TestSmoke(t *testing.T) {
	anySet, _ := BinaryProperty("Any")
	if !(anySet[0][0] == 0 && anySet[len(anySet)-1][1] == 0x10FFFF) {
		t.Errorf("Any range wrong: %v..%v", anySet[0][0], anySet[len(anySet)-1][1])
	}
	gr, _ := ScriptValue("Greek")
	lu, _ := GCValue("Lu")
	sc, _ := ScriptExtensionsValue("Greek")
	if !gr.Contains(0x3B1) || !lu.Contains('A') {
		t.Error("Greek/Lu sets wrong")
	}
	if !sc.Contains(0x342) || gr.Contains(0x342) {
		t.Error("scx vs sc wrong")
	}
	if string(ToUpper(0xDF)) != "SS" {
		t.Errorf("ToUpper sharp-s = %q", string(ToUpper(0xDF)))
	}
	if string(ToLower(0x130)) != "\u0069\u0307" {
		t.Errorf("ToLower U+0130 = %q", string(ToLower(0x130)))
	}
	if FoldRepr(0x212A) != FoldRepr('k') || FoldRepr('s') != FoldRepr(0x17F) {
		t.Error("fold repr wrong")
	}
	if FoldRepr(0x130) != 0x130 || FoldRepr(0x131) != 0x131 {
		t.Error("dotted I fold wrong")
	}
	if !IsCased(0x3A3) || !IsCaseIgnorable(0x342) {
		t.Error("cased/case-ignorable wrong")
	}
	if _, ok := BinaryProperty("Nonexistent"); ok {
		t.Error("unknown property accepted")
	}
	if _, ok := ScriptValue("Latin"); !ok {
		t.Error("Latin script missing")
	}
}
