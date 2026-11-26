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

// Command gentables turns the browser probe data in canned-data.json into the
// Go source of the element tables the sanitizer uses to balance tags.
//
// Regenerate the tables with "go generate ./..." from the repository root, or
// run it directly:
//
//	go run ./empiricism/gentables -in empiricism/canned-data.json -out elementtables_canned.go
//
// See empiricism/README.md for how canned-data.json is collected.
package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"go/format"
	"log"
	"os"
	"sort"
	"strconv"
)

// licenceHeader is the header that every Go file of the module carries,
// which the generated file carries too.
const licenceHeader = `// Copyright (c) 2011, Mike Samuel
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

`

// cannedData is the shape of canned-data.json that the tables need.
type cannedData struct {
	ElementNames     []string                       `json:"elementNames"`
	CanContain       map[string][]string            `json:"canContain"`
	ClosedOnClose    map[string][]string            `json:"closedOnClose"`
	ClosedOnOpen     map[string][]string            `json:"closedOnOpen"`
	ExplicitClosers  map[string][]string            `json:"explicitClosers"`
	ImpliedElements  map[string]map[string][]string `json:"impliedElements"`
	TextContentModel map[string]map[string]bool     `json:"textContentModel"`
	Resumable        map[string]bool                `json:"resumable"`
}

// modelBits maps the content model keys of canned-data.json to the bits of
// the packed text content model.
var modelBits = map[string]byte{
	"comments":   1,
	"entities":   2,
	"raw":        4,
	"text":       8,
	"unended":    16,
	"plain_text": 32,
}

func main() {
	log.SetFlags(0)
	log.SetPrefix("gentables: ")
	in := flag.String("in", "empiricism/canned-data.json", "the browser probe data to read")
	out := flag.String("out", "elementtables_canned.go", "the Go source file to write")
	flag.Parse()

	text, err := os.ReadFile(*in)
	if err != nil {
		log.Fatal(err)
	}
	var data cannedData
	if err := json.Unmarshal(text, &data); err != nil {
		log.Fatalf("%s: %v", *in, err)
	}
	source, err := generate(&data, *in)
	if err != nil {
		log.Fatal(err)
	}
	if err := os.WriteFile(*out, source, 0o644); err != nil {
		log.Fatal(err)
	}
}

// names maps element names to their index, with every unknown name mapping to
// the index of the custom element name.
type names struct {
	index  map[string]int
	custom int
}

func newNames(elementNames []string) (*names, error) {
	n := &names{index: make(map[string]int, len(elementNames)), custom: -1}
	for i, name := range elementNames {
		n.index[name] = i
		if name == "xcustom" {
			n.custom = i
		}
	}
	if n.custom < 0 {
		return nil, fmt.Errorf("the element names do not include xcustom")
	}
	return n, nil
}

func (n *names) indexOf(name string) int {
	if i, ok := n.index[name]; ok {
		return i
	}
	return n.custom
}

// generate returns the formatted Go source of the element tables.
func generate(data *cannedData, in string) ([]byte, error) {
	en, err := newNames(data.ElementNames)
	if err != nil {
		return nil, err
	}
	dim := len(data.ElementNames)

	var buf bytes.Buffer
	buf.WriteString(licenceHeader)
	fmt.Fprintf(&buf, "// Code generated by empiricism/gentables from %s; DO NOT EDIT.\n\n", in)
	buf.WriteString("package sanitizer\n\n")
	buf.WriteString("// cannedTables is the element metadata that empiricism/README.md\n")
	buf.WriteString("// describes, as collected from browsers.\n")
	buf.WriteString("var cannedTables = newElementTables(\n")

	buf.WriteString("\tnewElementNames([]string{\n")
	for _, name := range data.ElementNames {
		fmt.Fprintf(&buf, "\t\t%s,\n", strconv.Quote(name))
	}
	buf.WriteString("\t}),\n")

	for _, matrix := range []map[string][]string{data.CanContain, data.ClosedOnClose, data.ClosedOnOpen} {
		bits := make([]bool, dim*dim)
		for name, others := range matrix {
			ai := en.indexOf(name)
			for _, other := range others {
				bits[ai*dim+en.indexOf(other)] = true
			}
		}
		buf.WriteString("\tnewDenseElementBinaryMatrix(")
		writePacked(&buf, bits)
		fmt.Fprintf(&buf, ", %d),\n", dim)
	}

	buf.WriteString("\t&sparseElementToElements{arrs: [][]int{\n")
	for _, row := range sparseRows(en, data.ExplicitClosers, true) {
		writeIntRow(&buf, row)
	}
	buf.WriteString("\t}},\n")

	buf.WriteString("\t&sparseElementMultitable{arrs: [][][]int{\n")
	multi := make([][][]int, dim)
	for name, subtable := range data.ImpliedElements {
		multi[en.indexOf(name)] = sparseRows(en, subtable, false)
	}
	for _, rows := range multi {
		if rows == nil {
			buf.WriteString("\t\tnil,\n")
			continue
		}
		buf.WriteString("\t\t{\n")
		for _, row := range rows {
			writeIntRow(&buf, row)
		}
		buf.WriteString("\t\t},\n")
	}
	buf.WriteString("\t}},\n")

	buf.WriteString("\t[]textContentModelBit{\n")
	model := make([]byte, dim)
	for name, bitsObj := range data.TextContentModel {
		var b byte
		for key, on := range bitsObj {
			bit, ok := modelBits[key]
			if !ok {
				return nil, fmt.Errorf("unknown text content model bit %q", key)
			}
			if on {
				b |= bit
			} else {
				b &= ^bit
			}
		}
		model[en.indexOf(name)] = b
	}
	for i, b := range model {
		if i%16 == 0 {
			buf.WriteString("\t\t")
		}
		fmt.Fprintf(&buf, "%d,", b)
		if i%16 == 15 || i+1 == len(model) {
			buf.WriteString("\n")
		} else {
			buf.WriteString(" ")
		}
	}
	buf.WriteString("\t},\n")

	resumable := make([]bool, dim)
	for name, on := range data.Resumable {
		resumable[en.indexOf(name)] = on
	}
	buf.WriteString("\t&denseElementSet{bits: ")
	writePacked(&buf, resumable)
	buf.WriteString("},\n")

	buf.WriteString(")\n")
	return format.Source(buf.Bytes())
}

// sparseRows turns a mapping from an element name to element names into rows
// that start with the key's index and continue with the mapped indices,
// sorted by key as the tables' binary search needs.  With sortValues the
// values of each row become a sorted set, which the row's own binary search
// needs.
func sparseRows(en *names, table map[string][]string, sortValues bool) [][]int {
	rows := make([][]int, 0, len(table))
	for name, values := range table {
		row := make([]int, 1, len(values)+1)
		row[0] = en.indexOf(name)
		for _, value := range values {
			row = append(row, en.indexOf(value))
		}
		if sortValues {
			sort.Ints(row[1:])
			row = append(row[:1], dedupe(row[1:])...)
		}
		rows = append(rows, row)
	}
	sort.Slice(rows, func(i, j int) bool { return rows[i][0] < rows[j][0] })
	return rows
}

// dedupe returns the sorted slice without its repeated values.
func dedupe(sorted []int) []int {
	out := sorted[:0]
	for i, v := range sorted {
		if i == 0 || v != sorted[i-1] {
			out = append(out, v)
		}
	}
	return out
}

// writeIntRow writes one row of a sparse table.
func writeIntRow(buf *bytes.Buffer, row []int) {
	buf.WriteString("\t\t{")
	for i, v := range row {
		if i != 0 {
			buf.WriteString(", ")
		}
		fmt.Fprintf(buf, "%d", v)
	}
	buf.WriteString("},\n")
}

// writePacked writes the bits as the call that unpacks them.
func writePacked(buf *bytes.Buffer, bits []bool) {
	packed := make([]uint32, (len(bits)+31)/32)
	for i, b := range bits {
		if b {
			packed[i>>5] |= 1 << (uint(i) & 0x1f)
		}
	}
	buf.WriteString("unpackBits([]uint32{\n")
	for i, word := range packed {
		if i%8 == 0 {
			buf.WriteString("\t\t")
		}
		fmt.Fprintf(buf, "%d,", word)
		if i%8 == 7 || i+1 == len(packed) {
			buf.WriteString("\n")
		} else {
			buf.WriteString(" ")
		}
	}
	fmt.Fprintf(buf, "\t}, %d)", len(bits))
}
