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

package examples

import "testing"

func TestEbayPolicy(t *testing.T) {
	tests := []struct{ input, want string }{
		{
			`<p align="center" id="x">hi</p>`,
			`<p align="center" id="x">hi</p>`,
		},
		{
			`<p align="sideways">hi</p>`,
			`<p>hi</p>`,
		},
		{
			`<font color="red" size="3">f</font>`,
			`<font color="red" size="3">f</font>`,
		},
		{
			`<font color="chartreuse">f</font>`,
			`f`,
		},
		{
			`<a href="http://example.com/" onclick="history.go(-1)">x</a>`,
			`<a href="http://example.com/" onclick="history.go(-1)" rel="nofollow">x</a>`,
		},
		{
			`<a href="http://example.com/" onclick="alert(1)">x</a>`,
			`<a href="http://example.com/" rel="nofollow">x</a>`,
		},
		{
			`<img src="javascript:alert(1)" alt="hi">`,
			`<img alt="hi" />`,
		},
		{
			`<script>alert(1)</script>`,
			``,
		},
		{
			`<span style="color: red; expression: evil">s</span>`,
			`<span style="color:red">s</span>`,
		},
	}
	policy := EbayPolicy()
	for _, test := range tests {
		if got := policy.Sanitize(test.input); got != test.want {
			t.Errorf("Sanitize(%q) = %q, want %q", test.input, got, test.want)
		}
	}
}

func TestSlashdotPolicy(t *testing.T) {
	tests := []struct{ input, want string }{
		{
			`<p title="t" lang="en">hi</p>`,
			`<p title="t" lang="en">hi</p>`,
		},
		{
			`<p lang="not a language">hi</p>`,
			`<p>hi</p>`,
		},
		{
			`<a href="http://example.com/">x</a>`,
			`<a href="http://example.com/" rel="nofollow">x</a>`,
		},
		{
			`<quote>custom</quote><ecode>code</ecode>`,
			`<quote>custom</quote><ecode>code</ecode>`,
		},
		{
			`<p align="CENTER">c</p>`,
			`<p align="center">c</p>`,
		},
		{
			`<div onclick="alert(1)">d</div>`,
			`<div>d</div>`,
		},
	}
	policy := SlashdotPolicy()
	for _, test := range tests {
		if got := policy.Sanitize(test.input); got != test.want {
			t.Errorf("Sanitize(%q) = %q, want %q", test.input, got, test.want)
		}
	}
}

func TestURLTextPolicyAppendsDomains(t *testing.T) {
	tests := []struct{ input, want string }{
		{
			`<a href="http://example.com/path">link</a>`,
			`<a href="http://example.com/path">link</a> - example.com`,
		},
		{
			`<img src="https://images.example.com/x.png">`,
			`<img src="https://images.example.com/x.png" /> - images.example.com`,
		},
		{
			`<a href="/relative">link</a>`,
			`<a href="/relative">link</a>`,
		},
		{
			`<p>no links</p>`,
			`<p>no links</p>`,
		},
	}
	policy := URLTextPolicy()
	for _, test := range tests {
		if got := policy.Sanitize(test.input); got != test.want {
			t.Errorf("Sanitize(%q) = %q, want %q", test.input, got, test.want)
		}
	}
}

func TestDomainOf(t *testing.T) {
	tests := []struct {
		url    string
		want   string
		wantOK bool
	}{
		{"http://example.com/x", "example.com", true},
		{"//example.com/x", "example.com", true},
		{"https://example.com", "example.com", true},
		{"/relative", "", false},
		{"mailto:me@example.com", "", false},
		{"/a/b://c", "", false},
	}
	for _, test := range tests {
		got, ok := domainOf(test.url)
		if got != test.want || ok != test.wantOK {
			t.Errorf("domainOf(%q) = %q, %v, want %q, %v",
				test.url, got, ok, test.want, test.wantOK)
		}
	}
}
