// SPDX-FileCopyrightText: 2023-2026 Sayantan Santra <sayantan.santra689@gmail.com>
// SPDX-License-Identifier: MIT

package app

import (
	"fmt"
	"os"
)

// panicHashInvalid aborts like the original's expect on an unusable password
// hash, writing the error first.
func panicHashInvalid(err error) {
	fmt.Fprintln(os.Stderr, "ERROR invalid password hash:", err)
	os.Exit(134)
}
