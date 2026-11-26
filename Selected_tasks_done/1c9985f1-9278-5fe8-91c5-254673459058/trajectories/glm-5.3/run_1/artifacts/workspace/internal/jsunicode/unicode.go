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

// Package jsunicode provides the Unicode data tables that back the JavaScript
// semantics of the ported library: the general categories, scripts, script
// extensions and binary properties accepted by the regular expression property
// escapes, the full case mappings used by toUpperCase and toLowerCase, and the
// simple case folding classes used by case-insensitive regular expression
// matching under the u flag.
//
// The tables are those of the ECMAScript regular expression dialect, not those
// of Go's unicode package.
package jsunicode

import "sort"

// RangeList is a sorted, non-overlapping list of code point ranges.
type RangeList [][2]uint32

var setRanges []RangeList

func init() {
	setRanges = make([]RangeList, len(setRangesSrc))
	for i, src := range setRangesSrc {
		setRanges[i] = decodeRanges(src)
	}
}

func decodeRanges(src string) RangeList {
	var out RangeList
	i := 0
	for i < len(src) {
		lo := 0
		for i < len(src) && src[i] >= '0' && src[i] <= '9' {
			lo = lo*10 + int(src[i]-'0')
			i++
		}
		hi := lo
		if i < len(src) && src[i] == '-' {
			i++
			hi = 0
			for i < len(src) && src[i] >= '0' && src[i] <= '9' {
				hi = hi*10 + int(src[i]-'0')
				i++
			}
		}
		if i < len(src) && src[i] == ',' {
			i++
		}
		out = append(out, [2]uint32{uint32(lo), uint32(hi)})
	}
	return out
}

// Contains reports whether the list contains cp.
func (r RangeList) Contains(cp uint32) bool {
	i := sort.Search(len(r), func(i int) bool { return r[i][1] >= cp })
	return i < len(r) && r[i][0] <= cp
}

func set(index int) RangeList { return setRanges[index] }

// BinaryProperty returns the set of the binary property or general category
// with the given name, as accepted by \p{name} outside a value context.
func BinaryProperty(name string) (RangeList, bool) {
	if i, ok := binaryProps[name]; ok {
		return set(i), true
	}
	return nil, false
}

// GCValue returns the set of the general category value with the given name,
// as accepted after gc= or General_Category=.
func GCValue(name string) (RangeList, bool) {
	if i, ok := gcProps[name]; ok {
		return set(i), true
	}
	return nil, false
}

// ScriptValue returns the set of the script with the given name, as accepted
// after sc= or Script=.
func ScriptValue(name string) (RangeList, bool) {
	if i, ok := scriptProps[name]; ok {
		return set(i), true
	}
	return nil, false
}

// ScriptExtensionsValue returns the set of the script extensions of the script
// with the given name, as accepted after scx= or Script_Extensions=.
func ScriptExtensionsValue(name string) (RangeList, bool) {
	if i, ok := scxProps[name]; ok {
		return set(i), true
	}
	return nil, false
}

// IsCased reports whether cp has the Unicode Cased property.
func IsCased(cp uint32) bool {
	i, ok := binaryProps["Cased"]
	if !ok {
		return false
	}
	return set(i).Contains(cp)
}

// IsCaseIgnorable reports whether cp has the Unicode Case_Ignorable property.
func IsCaseIgnorable(cp uint32) bool {
	i, ok := binaryProps["Case_Ignorable"]
	if !ok {
		return false
	}
	return set(i).Contains(cp)
}

// ToUpper returns the full uppercase mapping of cp.
func ToUpper(cp rune) []rune {
	if r, ok := upperSingle[cp]; ok {
		return []rune{r}
	}
	if m, ok := upperMulti[cp]; ok {
		return m
	}
	return []rune{cp}
}

// ToLower returns the full lowercase mapping of cp.
func ToLower(cp rune) []rune {
	if r, ok := lowerSingle[cp]; ok {
		return []rune{r}
	}
	if m, ok := lowerMulti[cp]; ok {
		return m
	}
	return []rune{cp}
}

// FoldRepr returns the representative code point of the simple case folding
// class of cp, for case-insensitive matching with the u flag.
func FoldRepr(cp rune) rune {
	if r, ok := foldRepr[cp]; ok {
		return r
	}
	return cp
}

// CaseClassU reports the u-mode case equivalence class of cp: the code points
// that match cp under the i flag with the u flag set. The result is nil when
// the class is {cp} alone.
func CaseClassU(cp rune) []rune {
	if i, ok := canonUMembers[cp]; ok {
		return canonUSets[i]
	}
	return nil
}

// CaseClassN reports the non-u-mode case equivalence class of cp, the code
// units that match cp under the i flag without the u flag.
func CaseClassN(cp rune) []rune {
	if i, ok := canonNMembers[cp]; ok {
		return canonNSets[i]
	}
	return nil
}

// CaseClassSortedU lists every code point in a nontrivial u-mode case class.
func CaseClassSortedU() []rune { return canonUSorted[:] }

// CaseClassSortedN lists every code unit in a nontrivial non-u-mode case class.
func CaseClassSortedN() []rune { return canonNSorted[:] }

// IsIDStart reports whether cp may start an ECMAScript identifier or a
// regular expression capture group name.
func IsIDStart(cp rune) bool {
	r, _ := BinaryProperty("ID_Start")
	return r.Contains(uint32(cp))
}

// IsIDContinue reports whether cp may continue an ECMAScript identifier.
func IsIDContinue(cp rune) bool {
	r, _ := BinaryProperty("ID_Continue")
	return r.Contains(uint32(cp))
}
