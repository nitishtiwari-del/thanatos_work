// SPDX-License-Identifier: Apache-2.0 OR BSD-2-Clause

// Command genhtmltables generates elementtables_canned.go in the repository's
// root package from the browser probe data under empiricism/, which
// html-containment.html produces from a browser.
//
// Usage:
//
//	go run ./empiricism [-in FILE] [-out FILE]
//
// The default input is empiricism/canned-data.json and the default output is
// standard output.
package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"go/format"
	"os"
	"sort"
	"strings"
)

// modelBits names the character-data kinds a browser probe can report.
var modelBits = []struct {
	name string
	bit  byte
}{
	{"comments", 1},
	{"entities", 2},
	{"raw", 4},
	{"text", 8},
	{"unended", 16},
	{"plain_text", 32},
}

// data is the shape of canned-data.json.
type data struct {
	ElementNames     []string                       `json:"elementNames"`
	CanContain       map[string][]string            `json:"canContain"`
	ClosedOnClose    map[string][]string            `json:"closedOnClose"`
	ClosedOnOpen     map[string][]string            `json:"closedOnOpen"`
	ExplicitClosers  map[string][]string            `json:"explicitClosers"`
	ImpliedElements  map[string]map[string][]string `json:"impliedElements"`
	TextContentModel map[string]map[string]bool     `json:"textContentModel"`
	Resumable        map[string]bool                `json:"resumable"`
}

// sourceLineWriter writes generated Go source a line at a time, keeping the
// indentation implied by the brackets each line opens or closes.
type sourceLineWriter struct {
	indent string
	buf    bytes.Buffer
}

func (w *sourceLineWriter) line(cs string) {
	n := len(cs)
	if n != 0 {
		lt := 0
		for ; lt < n; lt++ {
			c := cs[lt]
			if c == '}' || c == ')' {
				w.indent = w.indent[:len(w.indent)-2]
			} else {
				break
			}
		}
		w.buf.WriteString(w.indent)
		w.buf.WriteString(cs)
		for ; lt < n; lt++ {
			c := cs[lt]
			if c == '{' || c == '(' {
				w.indent += "  "
			} else if c == '}' || c == ')' {
				w.indent = w.indent[:len(w.indent)-2]
			}
		}
	}
	w.buf.WriteByte('\n')
}

func (w *sourceLineWriter) lines(lines ...string) {
	for _, l := range lines {
		w.line(l)
	}
}

// writeIntsLines writes one line of up to 16 comma-separated values per line.
func (w *sourceLineWriter) writeIntsLines(arr []int) {
	for i := 0; i < len(arr); i += 16 {
		end := i + 16
		if end > len(arr) {
			end = len(arr)
		}
		parts := make([]string, 0, end-i)
		for _, v := range arr[i:end] {
			parts = append(parts, fmt.Sprint(v))
		}
		w.line(strings.Join(parts, ", ") + ",")
	}
}

func (w *sourceLineWriter) writeBytesLines(arr []byte) {
	for i := 0; i < len(arr); i += 16 {
		end := i + 16
		if end > len(arr) {
			end = len(arr)
		}
		parts := make([]string, 0, end-i)
		for _, v := range arr[i:end] {
			parts = append(parts, fmt.Sprint(v))
		}
		w.line(strings.Join(parts, ", ") + ",")
	}
}

func (w *sourceLineWriter) writeStrings(arr []string) {
	w.line("[]string {")
	for i := 0; i < len(arr); i += 8 {
		end := i + 8
		if end > len(arr) {
			end = len(arr)
		}
		parts := make([]string, 0, end-i)
		for _, s := range arr[i:end] {
			parts = append(parts, quoteGoString(s))
		}
		w.line(strings.Join(parts, ", ") + ",")
	}
	w.line("},")
}

// writePacked packs a bit set into 32-bit words and writes a call that
// unpacks it again, followed by suffix.
func (w *sourceLineWriter) writePacked(arr []bool, suffix string) {
	packed := make([]uint32, (len(arr)+31)/32)
	for i, b := range arr {
		if b {
			packed[i>>5] |= 1 << (i & 0x1f)
		}
	}
	w.line("unpack([]uint32{")
	w.writeIntsLines(uint32sToInts(packed))
	w.line("}, " + fmt.Sprint(len(arr)) + ")" + suffix)
}

func uint32sToInts(us []uint32) []int {
	out := make([]int, len(us))
	for i, u := range us {
		out[i] = int(u)
	}
	return out
}

func (w *sourceLineWriter) writeIntMatrix(arr [][]int) {
	w.line("[][]int{")
	for _, row := range arr {
		w.line("{")
		w.writeIntsLines(row)
		w.line("},")
	}
	w.line("},")
}

func (w *sourceLineWriter) writeIntCube(arrs [][][]int) {
	w.line("[][][]int{")
	for _, arr := range arrs {
		if arr == nil {
			w.line("nil,")
			continue
		}
		w.line("{")
		for _, row := range arr {
			w.line("{")
			w.writeIntsLines(row)
			w.line("},")
		}
		w.line("},")
	}
	w.line("},")
}

func (w *sourceLineWriter) writeBytes(arr []byte) {
	w.line("[]byte{")
	w.writeBytesLines(arr)
	w.line("},")
}

func quoteGoString(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for _, c := range s {
		switch c {
		case '\n':
			b.WriteString("\\n")
		case '\r':
			b.WriteString("\\r")
		case '\t':
			b.WriteString("\\t")
		case '\\':
			b.WriteString("\\\\")
		case '"':
			b.WriteString("\\\"")
		default:
			b.WriteRune(c)
		}
	}
	b.WriteByte('"')
	return b.String()
}

func main() {
	in := flag.String("in", "canned-data.json", "input file")
	out := flag.String("out", "", "output file (default: stdout)")
	flag.Parse()

	raw, err := os.ReadFile(*in)
	if err != nil {
		fail(err)
	}
	var obj data
	if err := json.Unmarshal(raw, &obj); err != nil {
		fail(err)
	}

	src := &sourceLineWriter{}
	src.lines(
		"// SPDX-License-Identifier: Apache-2.0 OR BSD-2-Clause",
		"",
		"package htmlsanitizer",
		"",
		"// Code generated by the empiricism table generator; DO NOT EDIT.",
		"",
		"var htmlElementNamesCanned = newHtmlElementNames(",
	)
	src.writeStrings(obj.ElementNames)
	src.line(")")
	src.line("")

	newDenseElementBinaryMatrix(&obj, obj.CanContain, "cannedCanContain", src)
	newDenseElementBinaryMatrix(&obj, obj.ClosedOnClose, "cannedClosedOnClose", src)
	newDenseElementBinaryMatrix(&obj, obj.ClosedOnOpen, "cannedClosedOnOpen", src)
	newSparseElementToElements(&obj, obj.ExplicitClosers, "cannedExplicitClosers", src)
	newSparseElementMultitable(&obj, obj.ImpliedElements, "cannedImpliedElements", src)
	newTextContentModel(&obj, obj.TextContentModel, "cannedTextContentModel", src)
	newDenseElementSet(&obj, obj.Resumable, "cannedResumable", src)

	// The tables are written through gofmt, so that regenerating them
	// reproduces the committed file exactly.
	formatted, err := format.Source(src.buf.Bytes())
	if err != nil {
		fail(err)
	}
	if *out == "" {
		if _, err := os.Stdout.Write(formatted); err != nil {
			fail(err)
		}
		return
	}
	if err := os.WriteFile(*out, formatted, 0o644); err != nil {
		fail(err)
	}
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "html tables generator:", err)
	os.Exit(1)
}

// elementIndex maps an element name to its index, or to the custom element.
func elementIndex(d *data, name string) int {
	for i, n := range d.ElementNames {
		if n == name {
			return i
		}
	}
	return len(d.ElementNames) - 1
}

func newDenseElementBinaryMatrix(d *data, obj map[string][]string, fieldName string, src *sourceLineWriter) {
	dim := len(d.ElementNames)
	bits := make([]bool, dim*dim)
	for elname, arr := range obj {
		ai := elementIndex(d, elname)
		for _, name := range arr {
			bits[ai*dim+elementIndex(d, name)] = true
		}
	}
	src.lines("var " + fieldName + " = newDenseElementBinaryMatrix(")
	src.writePacked(bits, ", "+fmt.Sprint(dim)+")")
	src.line("")
}

func newDenseElementSet(d *data, obj map[string]bool, fieldName string, src *sourceLineWriter) {
	dim := len(d.ElementNames)
	bits := make([]bool, dim)
	for elname, b := range obj {
		bits[elementIndex(d, elname)] = b
	}
	src.lines("var " + fieldName + " = denseElementSet(")
	src.writePacked(bits, ")")
	src.line("")
}

func newSparseElementToElements(d *data, obj map[string][]string, fieldName string, src *sourceLineWriter) {
	var arrs [][]int
	for elname, arr := range obj {
		ei := elementIndex(d, elname)
		names := map[string]bool{}
		for _, name := range arr {
			names[name] = true
		}
		vals := make([]int, 0, len(names))
		for name := range names {
			vals = append(vals, elementIndex(d, name))
		}
		sort.Ints(vals)
		ints := make([]int, len(vals)+1)
		ints[0] = ei
		copy(ints[1:], vals)
		arrs = append(arrs, ints)
	}
	sort.Slice(arrs, func(i, j int) bool { return arrs[i][0] < arrs[j][0] })
	src.lines("var " + fieldName + " = newSparseElementToElements(")
	src.writeIntMatrix(arrs)
	src.line(")")
	src.line("")
}

func newSparseElementMultitable(d *data, obj map[string]map[string][]string, fieldName string, src *sourceLineWriter) {
	dim := len(d.ElementNames)
	arrs := make([][][]int, dim)
	for elname, subtable := range obj {
		ei := elementIndex(d, elname)
		tableArr := make([][]int, 0, len(subtable))
		for elnameb, els := range subtable {
			row := make([]int, len(els)+1)
			row[0] = elementIndex(d, elnameb)
			for i, el := range els {
				row[i+1] = elementIndex(d, el)
			}
			tableArr = append(tableArr, row)
		}
		sort.Slice(tableArr, func(i, j int) bool { return tableArr[i][0] < tableArr[j][0] })
		arrs[ei] = tableArr
	}
	src.lines("var " + fieldName + " = newSparseElementMultitable(")
	src.writeIntCube(arrs)
	src.line(")")
	src.line("")
}

func newTextContentModel(d *data, tcmObj map[string]map[string]bool, fieldName string, src *sourceLineWriter) {
	packedBits := make([]byte, len(d.ElementNames))
	for key, bitsObj := range tcmObj {
		ei := elementIndex(d, key)
		var b byte
		for _, mb := range modelBits {
			if bitsObj[mb.name] {
				b |= mb.bit
			} else {
				b &^= mb.bit
			}
		}
		packedBits[ei] = b
	}
	src.lines("var " + fieldName + " = textContentModel(")
	src.writeBytes(packedBits)
	src.line(")")
	src.line("")
}
