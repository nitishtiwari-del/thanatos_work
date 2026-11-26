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
// LIMITED TO, THE IMPLIED WARRANTIES OF MERCHANTABILITY AND FITNESS
// FOR A PARTICULAR PURPOSE ARE DISCLAIMED. IN NO EVENT SHALL THE
// COPYRIGHT HOLDER OR CONTRIBUTORS BE LIABLE FOR ANY DIRECT, INDIRECT,
// INCIDENTAL, SPECIAL, EXEMPLARY, OR CONSEQUENTIAL DAMAGES (INCLUDING,
// BUT NOT LIMITED TO, PROCUREMENT OF SUBSTITUTE GOODS OR SERVICES;
// LOSS OF USE, DATA, OR PROFITS; OR BUSINESS INTERRUPTION) HOWEVER
// CAUSED AND ON ANY THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT
// LIABILITY, OR TORT (INCLUDING NEGLIGENCE OR OTHERWISE) ARISING IN
// ANY WAY OUT OF THE USE OF THIS SOFTWARE, EVEN IF ADVISED OF THE
// POSSIBILITY OF SUCH DAMAGE.

package sanitizer

import "testing"

func TestElementTablesContainment(t *testing.T) {
	metadata := htmlElementTables()
	ol := metadata.indexForName("ol")
	li := metadata.indexForName("li")
	table := metadata.indexForName("table")
	tbody := metadata.indexForName("tbody")
	tr := metadata.indexForName("tr")
	td := metadata.indexForName("td")
	p := metadata.indexForName("p")
	div := metadata.indexForName("div")

	if !metadata.canContain(ol, li) {
		t.Error("an ordered list cannot contain a list item")
	}
	if metadata.canContain(p, div) {
		t.Error("a paragraph can contain a div")
	}
	if !metadata.canContain(td, p) {
		t.Error("a table cell cannot contain a paragraph")
	}
	if got := metadata.impliedElements(table, td); len(got) != 3 ||
		got[0] != table || got[1] != tbody || got[2] != tr {
		t.Errorf("a cell in a table implies %v, want a table, a body and a row", got)
	}
	if got := metadata.impliedElements(ol, p); len(got) != 1 || got[0] != li {
		t.Errorf("content in a list implies %v, want a list item", got)
	}
	if !metadata.canContainText(p) {
		t.Error("a paragraph cannot contain text")
	}
	if metadata.canContainText(metadata.indexForName("table")) {
		t.Error("a table can contain text")
	}
	if !metadata.resumable(metadata.indexForName("i")) {
		t.Error("an italic element is not resumable")
	}
	if metadata.resumable(p) {
		t.Error("a paragraph is resumable")
	}
	if !metadata.isTextContentRaw(metadata.indexForName("script")) {
		t.Error("the content of a script element is not raw")
	}
	if metadata.indexForName("xcustom") != metadata.indexForName("no-such-element") {
		t.Error("an unknown element name does not map to the custom element index")
	}
}

func TestElementTablesUnpackedBitsRoundTrip(t *testing.T) {
	bits := []bool{true, false, false, true, true}
	packed := []uint32{0b11001}
	unpacked := unpackBits(packed, len(bits))
	for i, want := range bits {
		if unpacked[i] != want {
			t.Errorf("unpackBits[%d] = %v, want %v", i, unpacked[i], want)
		}
	}
}
