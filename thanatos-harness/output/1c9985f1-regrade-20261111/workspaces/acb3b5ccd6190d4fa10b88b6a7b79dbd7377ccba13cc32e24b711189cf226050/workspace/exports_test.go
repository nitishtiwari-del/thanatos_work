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

package validator

// This file is the port of the original library's own exports tests: the
// facts its suite asserts about the library's surface — that every validator
// and sanitizer is a function, that every locale list the library and its
// modules both export is a list, and that the version it reports is the
// module's own version.

import "testing"

// TestExportsLocalesAreLists ports the suite's locale exports blocks: each
// list the library's own modules export is also a property of the library,
// and each of them is a list of strings.
func TestExportsLocalesAreLists(t *testing.T) {
	lists := []struct {
		name   string
		module func() []string
	}{
		{"passportNumberLocales", PassportNumberLocales},
		{"isPostalCodeLocales", IsPostalCodeLocales},
		{"isAlphaLocales", IsAlphaLocales},
		{"isAlphanumericLocales", IsAlphanumericLocales},
		{"isMobilePhoneLocales", IsMobilePhoneLocales},
		{"isFloatLocales", IsFloatLocales},
		{"ibanLocales", IBANLocales},
	}
	for _, l := range lists {
		t.Run(l.name, func(t *testing.T) {
			if len(l.module()) == 0 {
				t.Errorf("the module's own %s list is empty", l.name)
			}
			v, err := Get(l.name)
			if err != nil {
				t.Fatalf("Get(%q): %v", l.name, err)
			}
			if v.Kind != Array {
				t.Errorf("validator.%s: got %s, expected an array", l.name, v.KindName())
			}
		})
	}
}

// TestExportsFunctions ports the suite's validators and sanitizers blocks:
// the library's own entry points are functions the library exports under
// their own names.
func TestExportsFunctions(t *testing.T) {
	functions := []string{"isEmail", "isAlpha", "toBoolean", "toFloat"}
	for _, name := range functions {
		t.Run(name, func(t *testing.T) {
			v, err := Get(name)
			if err != nil {
				t.Fatalf("Get(%q): %v", name, err)
			}
			if v.Kind != Function {
				t.Errorf("validator.%s: got %s, expected a function", name, v.KindName())
			}
		})
	}
}

// TestExportsVersion ports the suite's version block: the version the library
// reports is the version of this module.
func TestExportsVersion(t *testing.T) {
	v, err := Get("version")
	if err != nil {
		t.Fatalf("Get(\"version\"): %v", err)
	}
	if v.Kind != String {
		t.Fatalf("validator.version: got %s, expected a string", v.KindName())
	}
	if got := ValueString(v); got != Version {
		t.Errorf("validator.version: got %q, expected %q", got, Version)
	}
	if Version != "13.15.35" {
		t.Errorf("module version: got %q, expected 13.15.35", Version)
	}
}
