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

// Command html-sanitize sanitizes one HTML document with policies named on
// the command line or built from policy files.
//
//	html-sanitize [flags] [FILE]
//	  -p, --policy NAME        a named policy (repeatable):
//	                             formatting, blocks, styles, links, tables,
//	                             images   the prepackaged policies
//	                             ebay     the eBay example policy
//	                             slashdot the Slashdot example policy
//	                             urltext  the policy that appends the domain
//	                                      of a link to its text
//	  -f, --policy-file PFILE  a policy built from a JSON policy file
//	                           (repeatable); README.md describes the format
//	      --report             also report every change-listener event on
//	                           standard error
//	  FILE                     the HTML to sanitize, read as UTF-8 (default:
//	                           standard input)
//
// All policies, in command-line order, are combined left to right; at least
// one is required.  The sanitized HTML goes to standard output.
//
// With --report, every listener call, in call order, is one line on standard
// error: a JSON array of the method name and its string arguments.
//
// The exit status is 0 on success, 1 for a policy that the builder or a CSS
// schema rejects, and 2 for a usage error.
package main

import (
	"fmt"
	"io"
	"os"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

// run runs one command line and returns the exit status.
func run(argv []string, stdin io.Reader, stdout, stderr io.Writer) int {
	out, report, status, err := sanitize(argv, stdin)
	if err != nil {
		if _, writeErr := fmt.Fprintf(stderr, "html-sanitize: %s\n", err.Error()); writeErr != nil {
			return 1
		}
		return status
	}
	if _, err := stderr.Write(report); err != nil {
		fmt.Fprintf(stderr, "html-sanitize: %s\n", err)
		return 1
	}
	if _, err := stdout.Write(out); err != nil {
		fmt.Fprintf(stderr, "html-sanitize: %s\n", err)
		return 1
	}
	return status
}

// sanitize reads the command line and returns the sanitized document, the
// change report and the exit status.
func sanitize(argv []string, stdin io.Reader) (out, report []byte, status int, err error) {
	var sources []policySource
	wantReport := false
	file := ""
	haveFile := false
	for i := 0; i < len(argv); i++ {
		a := argv[i]
		switch a {
		case "-p", "--policy":
			value, err := flagValue(argv, i, a)
			if err != nil {
				return nil, nil, 2, err
			}
			i++
			sources = append(sources, policySource{name: value})
		case "-f", "--policy-file":
			value, err := flagValue(argv, i, a)
			if err != nil {
				return nil, nil, 2, err
			}
			i++
			sources = append(sources, policySource{path: value, isFile: true})
		case "--report":
			wantReport = true
		default:
			if len(a) > 1 && a[0] == '-' {
				return nil, nil, 2, &usageError{"unknown flag " + a}
			}
			if haveFile {
				return nil, nil, 2, &usageError{"expected at most one FILE argument"}
			}
			file, haveFile = a, true
		}
	}
	if len(sources) == 0 {
		return nil, nil, 2, &usageError{"no policy given"}
	}
	var input []byte
	if haveFile {
		input, err = os.ReadFile(file)
		if err != nil {
			return nil, nil, 2, &usageError{"cannot read " + file}
		}
	} else {
		input, err = io.ReadAll(stdin)
		if err != nil {
			return nil, nil, 2, &usageError{"cannot read standard input"}
		}
	}
	factory, err := combinedFactory(sources)
	if err != nil {
		if _, ok := err.(*usageError); ok {
			return nil, nil, 2, err
		}
		return nil, nil, 1, err
	}
	if wantReport {
		listener := &reporter{}
		sanitized := factory.SanitizeWithListener(string(input), listener, nil)
		return []byte(sanitized), listener.lines, 0, nil
	}
	return []byte(factory.Sanitize(string(input))), nil, 0, nil
}

// flagValue returns the value that follows the flag at i.
func flagValue(argv []string, i int, flag string) (string, error) {
	if i+1 >= len(argv) {
		return "", &usageError{"flag " + flag + " needs a value"}
	}
	return argv[i+1], nil
}

// usageError is a mistake in the command line or in a policy file.
type usageError struct {
	message string
}

func (e *usageError) Error() string { return e.message }
