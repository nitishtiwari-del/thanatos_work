// SPDX-FileCopyrightText: 2023-2026 Sayantan Santra <sayantan.santra689@gmail.com>
// SPDX-License-Identifier: MIT

package config

import (
	"crypto/rand"
	"math/big"
	"strings"
)

const keyAlphabet = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

// GenKey generates a strong API key to suggest in the logs when the configured
// one is weak.
func GenKey() string {
	var sb strings.Builder
	sb.Grow(128)
	max := big.NewInt(int64(len(keyAlphabet)))
	for sb.Len() < 128 {
		n, err := rand.Int(rand.Reader, max)
		if err != nil {
			// a failing system RNG leaves no safe key to suggest
			panic("Unable to generate a secure API key")
		}
		sb.WriteByte(keyAlphabet[n.Int64()])
	}
	return sb.String()
}

// isSecureKey estimates whether an API key is strong enough to be used without
// a warning. It mirrors the intent of the original's strength scoring: long
// keys built from several character classes pass, everything else does not.
func isSecureKey(key string) bool {
	var lower, upper, digit, other int
	for _, r := range key {
		switch {
		case r >= 'a' && r <= 'z':
			lower++
		case r >= 'A' && r <= 'Z':
			upper++
		case r >= '0' && r <= '9':
			digit++
		default:
			other++
		}
	}
	classes := 0
	for _, n := range []int{lower, upper, digit, other} {
		if n > 0 {
			classes++
		}
	}
	return len([]rune(key)) >= 24 && classes >= 3
}
