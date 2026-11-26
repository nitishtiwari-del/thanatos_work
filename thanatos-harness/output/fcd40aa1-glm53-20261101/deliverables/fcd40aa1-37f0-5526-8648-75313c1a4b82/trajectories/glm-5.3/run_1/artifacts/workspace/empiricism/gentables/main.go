// SPDX-License-Identifier: Apache-2.0 OR BSD-2-Clause

// Command gentables generates the sanitizer's element tables from
// empiricism/canned-data.json, the data that interrogating a browser's HTML
// parser produces.
//
// Run it via go generate, from the module root:
//
//	go run ./empiricism/gentables -in empiricism/canned-data.json -out elementtables_canned.go
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"go/format"
	"os"
	"sort"
	"strconv"
	"strings"
)

func main() {
	infile := flag.String("in", "canned-data.json", "the browser's JSON dump")
	outfile := flag.String("out", "elementtables_canned.go", "the Go source to write")
	flag.Parse()

	if err := run(*infile, *outfile); err != nil {
		fmt.Fprintf(os.Stderr, "html-sanitize table generator: %v\n", err)
		os.Exit(1)
	}
}

func run(infile, outfile string) error {
	in, err := os.ReadFile(infile)
	if err != nil {
		return err
	}
	var obj map[string]json.RawMessage
	if err := json.Unmarshal(in, &obj); err != nil {
		return err
	}

	var b strings.Builder
	b.WriteString("// Code generated from empiricism/canned-data.json; DO NOT EDIT.\n")
	b.WriteString("//\n// The browser probe data that html-containment.html gathers, in the\n")
	b.WriteString("// packed form the sanitizer's element tables read.\n\n")
	b.WriteString("package sanitize\n\n")

	elementNames, err := writeElementNames(&b, obj)
	if err != nil {
		return err
	}

	for _, name := range []struct{ json, goName string }{
		{"canContain", "CanContain"},
		{"closedOnClose", "ClosedOnClose"},
		{"closedOnOpen", "ClosedOnOpen"},
	} {
		var m map[string][]string
		if err := decode(obj[name.json], &m); err != nil {
			return fmt.Errorf("%s: %w", name.json, err)
		}
		if err := writeDenseElementBinaryMatrix(&b, elementNames, m, name.goName); err != nil {
			return err
		}
	}

	var explicitClosers map[string][]string
	if err := decode(obj["explicitClosers"], &explicitClosers); err != nil {
		return err
	}
	if err := writeSparseElementToElements(&b, elementNames, explicitClosers); err != nil {
		return err
	}

	var impliedElements map[string]map[string][]string
	if err := decode(obj["impliedElements"], &impliedElements); err != nil {
		return err
	}
	if err := writeSparseElementMultitable(&b, elementNames, impliedElements); err != nil {
		return err
	}

	var textContentModel map[string]map[string]bool
	if err := decode(obj["textContentModel"], &textContentModel); err != nil {
		return err
	}
	if err := writeTextContentModel(&b, elementNames, textContentModel); err != nil {
		return err
	}

	var resumable map[string]bool
	if err := decode(obj["resumable"], &resumable); err != nil {
		return err
	}
	if err := writeDenseElementSet(&b, elementNames, resumable, "Resumable"); err != nil {
		return err
	}

	formatted, err := format.Source([]byte(b.String()))
	if err != nil {
		return fmt.Errorf("generated source does not parse: %w", err)
	}
	if err := os.WriteFile(outfile, formatted, 0o644); err != nil {
		return err
	}
	return nil
}

func decode(raw json.RawMessage, v any) error {
	if len(raw) == 0 {
		return nil
	}
	return json.Unmarshal(raw, v)
}

func writeElementNames(b *strings.Builder, obj map[string]json.RawMessage) ([]string, error) {
	var names []string
	if err := decode(obj["elementNames"], &names); err != nil {
		return nil, err
	}
	if len(names) == 0 {
		return nil, fmt.Errorf("no element names")
	}
	b.WriteString("// cannedElementNames holds the canonical element names by element index.\n")
	b.WriteString("var cannedElementNames = []string{\n")
	for _, name := range names {
		b.WriteString("\t" + strconv.Quote(name) + ",\n")
	}
	b.WriteString("}\n\n")
	return names, nil
}

// indexForName returns the index of the given element name, or the index of the
// custom element name for one the tables do not define.
func indexForName(elementNames []string, canonName string) (int, error) {
	for i, name := range elementNames {
		if name == canonName {
			return i, nil
		}
	}
	for i, name := range elementNames {
		if name == customElementName {
			return i, nil
		}
	}
	return 0, fmt.Errorf("no %q element in the element name table", customElementName)
}

const customElementName = "xcustom"

func writeDenseElementBinaryMatrix(b *strings.Builder, elementNames []string, obj map[string][]string, fieldName string) error {
	dim := len(elementNames)
	bits := make([]bool, dim*dim)
	for elname, arr := range obj {
		ai, err := indexForName(elementNames, elname)
		if err != nil {
			return fmt.Errorf("%s: %w", fieldName, err)
		}
		for _, name := range arr {
			bi, err := indexForName(elementNames, name)
			if err != nil {
				return fmt.Errorf("%s: %w", fieldName, err)
			}
			bits[ai*dim+bi] = true
		}
	}
	b.WriteString("// canned" + fieldName + " packs a " + strconv.Itoa(dim) + " by " +
		strconv.Itoa(dim) + " boolean matrix.\n")
	b.WriteString("var canned" + fieldName + " = packedBits{\n")
	if err := writePackedBits(b, bits); err != nil {
		return err
	}
	b.WriteString("}\n\n")
	return nil
}

func writeSparseElementToElements(b *strings.Builder, elementNames []string, obj map[string][]string) error {
	var arrs [][]int
	for elname, arr := range obj {
		ei, err := indexForName(elementNames, elname)
		if err != nil {
			return err
		}
		seen := map[string]bool{}
		var names []string
		for _, name := range arr {
			if !seen[name] {
				seen[name] = true
				names = append(names, name)
			}
		}
		vals := make([]int, 0, len(names))
		for _, name := range names {
			i, err := indexForName(elementNames, name)
			if err != nil {
				return err
			}
			vals = append(vals, i)
		}
		sort.Ints(vals)
		row := append([]int{ei}, vals...)
		arrs = append(arrs, row)
	}
	sort.Slice(arrs, func(i, j int) bool { return arrs[i][0] < arrs[j][0] })
	b.WriteString("// cannedExplicitClosers holds, for each element index, the indices of the\n")
	b.WriteString("// close tags besides its own that close it.\n")
	b.WriteString("var cannedExplicitClosers = [][]int{\n")
	writeIntRows(b, arrs)
	b.WriteString("}\n\n")
	return nil
}

func writeSparseElementMultitable(b *strings.Builder, elementNames []string, obj map[string]map[string][]string) error {
	dim := len(elementNames)
	arrs := make([][][]int, dim)
	for elname, subtable := range obj {
		ei, err := indexForName(elementNames, elname)
		if err != nil {
			return err
		}
		tableArr := make([][]int, 0, len(subtable))
		for elnameb, els := range subtable {
			bi, err := indexForName(elementNames, elnameb)
			if err != nil {
				return err
			}
			row := []int{bi}
			for _, el := range els {
				i, err := indexForName(elementNames, el)
				if err != nil {
					return err
				}
				row = append(row, i)
			}
			tableArr = append(tableArr, row)
		}
		sort.Slice(tableArr, func(i, j int) bool { return tableArr[i][0] < tableArr[j][0] })
		arrs[ei] = tableArr
	}
	b.WriteString("// cannedImpliedElements holds, for an ancestor and descendant pair, the\n")
	b.WriteString("// element indices to open between them, in order.\n")
	b.WriteString("var cannedImpliedElements = [][][]int{\n")
	for _, arr := range arrs {
		if arr == nil {
			b.WriteString("\tnil,\n")
			continue
		}
		b.WriteString("\t{\n")
		writeIntRows(b, arr)
		b.WriteString("\t},\n")
	}
	b.WriteString("}\n\n")
	return nil
}

// modelBits maps the JSON's names for the kinds of character data an element can
// contain to the bit that packs them.
var modelBits = map[string]byte{
	"comments":   1,
	"entities":   2,
	"raw":        4,
	"text":       8,
	"unended":    16,
	"plain_text": 32,
}

func writeTextContentModel(b *strings.Builder, elementNames []string, obj map[string]map[string]bool) error {
	packed := make([]byte, len(elementNames))
	for key, bitsObj := range obj {
		ei, err := indexForName(elementNames, key)
		if err != nil {
			return err
		}
		var by byte
		for bitKey, value := range bitsObj {
			bit, ok := modelBits[bitKey]
			if !ok {
				return fmt.Errorf("unknown text content model bit %q", bitKey)
			}
			if value {
				by |= bit
			} else {
				by &= ^bit
			}
		}
		packed[ei] = by
	}
	b.WriteString("// cannedTextContentModel packs, for each element, the kinds of character\n")
	b.WriteString("// data it can contain.\n")
	b.WriteString("var cannedTextContentModel = []byte{\n")
	for _, by := range packed {
		b.WriteString("\t" + strconv.Itoa(int(by)) + ",\n")
	}
	b.WriteString("}\n\n")
	return nil
}

func writeDenseElementSet(b *strings.Builder, elementNames []string, obj map[string]bool, fieldName string) error {
	bits := make([]bool, len(elementNames))
	for elname, value := range obj {
		i, err := indexForName(elementNames, elname)
		if err != nil {
			return fmt.Errorf("%s: %w", fieldName, err)
		}
		bits[i] = value
	}
	b.WriteString("// canned" + fieldName + " packs a set of element indices.\n")
	b.WriteString("var canned" + fieldName + " = packedBits{\n")
	if err := writePackedBits(b, bits); err != nil {
		return err
	}
	b.WriteString("}\n\n")
	return nil
}

// writePackedBits writes a boolean array as 32-bit words, least significant bit
// first, the way the original's tables pack them.
func writePackedBits(b *strings.Builder, bits []bool) error {
	packed := make([]int32, (len(bits)+31)/32)
	for i, bit := range bits {
		if bit {
			packed[i>>5] |= 1 << uint(i&31)
		}
	}
	for i, word := range packed {
		if i%16 == 0 {
			if i != 0 {
				b.WriteString("\n")
			}
			b.WriteString("\t")
		} else {
			b.WriteString(" ")
		}
		b.WriteString(strconv.FormatInt(int64(word), 10))
		b.WriteString(",")
	}
	b.WriteString("\n")
	return nil
}

func writeIntRows(b *strings.Builder, rows [][]int) {
	for _, row := range rows {
		b.WriteString("\t{")
		for i, v := range row {
			if i != 0 {
				b.WriteString(", ")
			}
			b.WriteString(strconv.Itoa(v))
		}
		b.WriteString("},\n")
	}
}
