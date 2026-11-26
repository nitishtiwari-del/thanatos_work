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
// HOLDER OR CONTRIBUTORS BE LIABLE FOR ANY DIRECT, INDIRECT, INCIDENTAL,
// SPECIAL, EXEMPLARY, OR CONSEQUENTIAL DAMAGES (INCLUDING, BUT NOT
// LIMITED TO, PROCUREMENT OF SUBSTITUTE GOODS OR SERVICES; LOSS OF USE,
// DATA, OR PROFITS; OR BUSINESS INTERRUPTION) HOWEVER CAUSED AND ON ANY
// THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT LIABILITY, OR TORT
// (INCLUDING NEGLIGENCE OR OTHERWISE) ARISING IN ANY WAY OUT OF THE USE
// OF THIS SOFTWARE, EVEN IF ADVISED OF THE POSSIBILITY OF SUCH DAMAGE.

// The example policies' run entry points, carried over from the original's
// examples module.

package htmlsanitizer

import (
	"errors"
	"io"
	"strings"
)

// EbayPolicyExampleRun sanitizes the HTML read from in through the eBay policy,
// writing the result to out.  It returns an error for input the original cannot
// make sense of, or for a failure to read or write.
func EbayPolicyExampleRun(in io.Reader, out io.Writer) error {
	return policyExampleRunFactory(EbayPolicyDefinition(), in, out)
}

// SlashdotPolicyExampleRun sanitizes the HTML read from in through the Slashdot
// policy, writing the result to out.  It returns an error for input the
// original cannot make sense of, or for a failure to read or write.
func SlashdotPolicyExampleRun(in io.Reader, out io.Writer) error {
	return policyExampleRunFactory(SlashdotPolicyDefinition(), in, out)
}

// policyExampleRunFactory is the body the examples' run entry points share:
// fetch the HTML to sanitize, render it through the policy, and forward the
// result.
func policyExampleRunFactory(policy *PolicyFactory, in io.Reader, out io.Writer) error {
	// Fetch the HTML to sanitize.
	html, err := readJoinedLines(in)
	if err != nil {
		return err
	}
	// Set up an output channel to receive the sanitized HTML.
	var rendered strings.Builder
	// Our HTML parser is very lenient, but this receives notifications on
	// truly bizarre inputs.
	var bizarre string
	renderer := newHtmlStreamRenderer(&rendered, func(x string) { bizarre = x })
	// Use the policy defined above to sanitize the HTML.
	sanitize(html, policy.Apply(renderer))
	if bizarre != "" {
		return errors.New(bizarre)
	}
	_, err = io.WriteString(out, rendered.String())
	return err
}

// readJoinedLines reads all of in, joining its lines with "\n" as the original's
// BufferedReader.lines().collect(Collectors.joining("\n")) does: a line ends at
// a line feed, a carriage return, or the pair, and the terminators are dropped.
func readJoinedLines(in io.Reader) (string, error) {
	data, err := io.ReadAll(in)
	if err != nil {
		return "", err
	}
	var lines []string
	for len(data) > 0 {
		// Find the next line terminator: \n, \r\n or \r.
		nl := -1
		cr := -1
		for i, b := range data {
			if b == '\n' {
				nl = i
				break
			}
		}
		for i, b := range data {
			if b == '\r' {
				cr = i
				break
			}
		}
		var end, next int
		switch {
		case nl < 0 && cr < 0:
			end, next = len(data), len(data)
		case nl < 0 || (cr >= 0 && cr < nl):
			// A carriage return terminates the line, and swallows a following
			// line feed.
			end = cr
			next = cr + 1
			if next < len(data) && data[next] == '\n' {
				next++
			}
		default:
			end, next = nl, nl+1
		}
		lines = append(lines, string(data[:end]))
		data = data[next:]
	}
	return strings.Join(lines, "\n"), nil
}

// UrlTextExampleRun sanitizes inputs, joined with "\n", writing the result to
// out, as the original's UrlTextExample.run does.
func UrlTextExampleRun(out io.Writer, inputs ...string) error {
	policy := UrlTextPolicyDefinition()
	html := strings.Join(inputs, "\n")
	_, err := io.WriteString(out, policy.Sanitize(html))
	return err
}
