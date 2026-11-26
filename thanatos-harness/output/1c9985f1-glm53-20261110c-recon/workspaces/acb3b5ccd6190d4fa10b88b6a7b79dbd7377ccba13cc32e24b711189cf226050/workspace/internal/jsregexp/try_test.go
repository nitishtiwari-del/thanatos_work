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

package jsregexp

import "testing"

func TestTry(t *testing.T) {
	for _, tc := range []struct {
		src   string
		flags string
		in    string
		want  bool
	}{
		{`(a)\1`, "", "aa", true},
		{`(a)\1`, "u", "aa", true},
		{`(?<a>a)\k<a>`, "", "aa", true},
		{`(?<a>a)\k<a>`, "u", "aa", true},
		{`\2(a)(b)`, "", "abab", true},
		{`\9`, "", "9", true},
		{`\k`, "", "k", true},
	} {
		re, err := New(toUnits(tc.src), tc.flags)
		if err != nil {
			t.Errorf("%q/%s: %v", tc.src, tc.flags, err)
			continue
		}
		re.SetLastIndex(0)
		if got := re.Test(toUnits(tc.in)); got != tc.want {
			t.Errorf("%q/%s on %q: got %v want %v", tc.src, tc.flags, tc.in, got, tc.want)
		}
	}
}
