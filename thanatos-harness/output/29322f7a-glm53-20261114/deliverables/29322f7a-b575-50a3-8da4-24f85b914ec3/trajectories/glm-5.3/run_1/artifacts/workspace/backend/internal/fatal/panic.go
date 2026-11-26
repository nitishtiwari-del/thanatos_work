// SPDX-FileCopyrightText: 2023-2026 Sayantan Santra <sayantan.santra689@gmail.com>
// SPDX-License-Identifier: MIT

// Package fatal reproduces the original's aborting panics: a message is
// written to stderr and the process terminates with SIGABRT semantics
// (exit code 134), exactly like panic = "abort" in the original build.
package fatal

import (
	"fmt"
	"os"
)

// Panic prints a Rust-style panic message and terminates the process.
func Panic(location, format string, args ...any) {
	fmt.Fprintf(os.Stderr, "panicked at %s:\n", location)
	fmt.Fprintf(os.Stderr, format+"\n", args...)
	fmt.Fprintln(os.Stderr, "note: run with `RUST_BACKTRACE=1` environment variable to display a backtrace")
	os.Exit(134)
}
