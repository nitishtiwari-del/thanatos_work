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
// LIMITED TO, THE IMPLIED WARRANTIES OF MERCHANTABILITY AND FITNESS FOR
// A PARTICULAR PURPOSE ARE DISCLAIMED.  IN NO EVENT SHALL THE COPYRIGHT
// OWNER OR CONTRIBUTORS BE LIABLE FOR ANY DIRECT, INDIRECT, INCIDENTAL,
// SPECIAL, EXEMPLARY, OR CONSEQUENTIAL DAMAGES (INCLUDING, BUT NOT
// LIMITED TO, PROCUREMENT OF SUBSTITUTE GOODS OR SERVICES; LOSS OF USE,
// DATA, OR PROFITS; OR BUSINESS INTERRUPTION) HOWEVER CAUSED AND ON ANY
// THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT LIABILITY, OR TORT
// (INCLUDING NEGLIGENCE OR OTHERWISE) ARISING IN ANY WAY OUT OF THE USE
// OF THIS SOFTWARE, EVEN IF ADVISED OF THE POSSIBILITY OF SUCH DAMAGE.

package htmlsanitizer

import (
	"strconv"
	"strings"
	"testing"
)

// TestIntVectorRemoveAndGet exercises add, remove and get against a plain
// slice, as the original does against an ArrayList with a seeded random
// sequence.  This port walks a deterministic sequence of operations instead,
// so a failure is reproducible without the seed.
func TestIntVectorRemoveAndGet(t *testing.T) {
	var iv intVector
	var model []int
	// A deterministic pseudo-random sequence, so the walk hits removals and
	// reads at many positions.
	next := 1
	nextInt := func(n int) int {
		next = next*1103515245 + 12345
		if next < 0 {
			next = -next
		}
		return (next >> 16) % n
	}
	for step := 0; step < 1000; step++ {
		switch nextInt(4) {
		case 0:
			el := nextInt(1000)
			model = append(model, el)
			iv.add(el)
		case 1:
			if iv.isEmpty() {
				if !iv.isEmpty() || len(model) != 0 {
					t.Fatal("the vector and the model disagree on emptiness")
				}
			} else {
				ix := nextInt(iv.size())
				el0 := iv.remove(ix)
				el1 := model[ix]
				model = append(model[:ix], model[ix+1:]...)
				if el0 != el1 {
					t.Fatalf("remove(%d) = %d, want %d", ix, el0, el1)
				}
			}
		case 2, 3:
			if !iv.isEmpty() {
				ix := nextInt(iv.size())
				if iv.get(ix) != model[ix] {
					t.Fatalf("get(%d) = %d, want %d", ix, iv.get(ix), model[ix])
				}
			}
		}
		if iv.size() != len(model) {
			t.Fatalf("size = %d, want %d", iv.size(), len(model))
		}
	}
	var want []string
	for _, el := range model {
		want = append(want, strconv.Itoa(el))
	}
	if got, wantStr := intVectorString(&iv), "["+strings.Join(want, ", ")+"]"; got != wantStr {
		t.Errorf("contents = %q, want %q", got, wantStr)
	}
}

// intVectorString renders a vector's contents as the original's toString does,
// so a mismatch names the value that differs.
func intVectorString(v *intVector) string {
	parts := make([]string, 0, len(v.contents))
	for _, el := range v.contents {
		parts = append(parts, strconv.Itoa(el))
	}
	return "[" + strings.Join(parts, ", ") + "]"
}

func TestIntVectorLastIndexOf(t *testing.T) {
	var v intVector
	for i := 0; i < 30; i++ {
		v.add(i)
	}
	for i := 0; i < 10; i++ {
		v.remove(0)
	}
	for i := 0; i < 11; i++ {
		v.add(i)
	}

	// State should now be [10 .. 29, 0 .. 10]
	// for indices         [0 .. 19, 20 .. 30]
	if v.size() != 31 {
		t.Fatalf("size = %d, want 31", v.size())
	}
	contentsLastOrNeg1 := []int{
		-1, // 10 appears at end too
		11, 12, 13, 14, 15, 16, 17, 18, 19, 20,
		21, 22, 23, 24, 25, 26, 27, 28, 29, 0,
		1, 2, 3, 4, 5, 6, 7, 8, 9, 10,
	}
	for i, val := range contentsLastOrNeg1 {
		if val == -1 {
			continue
		}
		if got := v.lastIndexOf(val); got != i {
			t.Errorf("lastIndexOf(%d) = %d, want %d", val, got, i)
		}
	}
}
