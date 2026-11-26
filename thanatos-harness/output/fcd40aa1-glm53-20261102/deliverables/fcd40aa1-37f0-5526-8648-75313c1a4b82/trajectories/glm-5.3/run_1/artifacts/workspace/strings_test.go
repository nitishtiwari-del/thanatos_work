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

import "testing"

func TestSkipValidFloatingPointNumber(t *testing.T) {
	for _, c := range []struct {
		value string
		start int
		want  int
	}{
		{"", 0, -1},
		{"123", 0, 3},
		{"123.456", 0, 7},
		{"123.456f", 0, 7},
		{" 123.456 ", 1, 8},
		{"1e", 0, -1},
		{"1.", 0, -1},
		{"1e+", 0, -1},
		{"1e+e", 0, -1},
		{" 1E-1", 1, 5},
		{" 1E+2 ", 1, 5},
		{" 1E+2,", 1, 5},
	} {
		if got := skipValidFloatingPointNumber(c.value, c.start); got != c.want {
			t.Errorf("skipValidFloatingPointNumber(%q, %d) = %d, want %d",
				c.value, c.start, got, c.want)
		}
	}
}
