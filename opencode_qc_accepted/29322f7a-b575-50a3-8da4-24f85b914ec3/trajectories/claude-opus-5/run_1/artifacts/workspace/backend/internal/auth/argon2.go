// SPDX-FileCopyrightText: 2023-2026 Sayantan Santra <sayantan.santra689@gmail.com>
// SPDX-License-Identifier: MIT

package auth

import (
	"crypto/subtle"
	"encoding/base64"
	"strconv"
	"strings"

	"golang.org/x/crypto/argon2"
)

// VerifyArgon2 checks a secret against an Argon2 PHC hash string such as
// $argon2id$v=19$m=65536,t=3,p=4$<salt>$<hash>.
func VerifyArgon2(phc, secret string) bool {
	parts := strings.Split(phc, "$")
	if len(parts) != 6 || parts[0] != "" {
		return false
	}
	variant := parts[1]
	if parts[2] != "v=19" {
		return false
	}
	var memory, iterations uint32
	var parallelism uint8
	for _, param := range strings.Split(parts[3], ",") {
		name, value, ok := strings.Cut(param, "=")
		if !ok {
			return false
		}
		n, err := strconv.ParseUint(value, 10, 32)
		if err != nil {
			return false
		}
		switch name {
		case "m":
			memory = uint32(n)
		case "t":
			iterations = uint32(n)
		case "p":
			if n == 0 || n > 255 {
				return false
			}
			parallelism = uint8(n)
		default:
			return false
		}
	}
	if memory == 0 || iterations == 0 || parallelism == 0 {
		return false
	}
	salt, err := base64.RawStdEncoding.DecodeString(parts[4])
	if err != nil {
		return false
	}
	want, err := base64.RawStdEncoding.DecodeString(parts[5])
	if err != nil || len(want) == 0 {
		return false
	}

	var got []byte
	switch variant {
	case "argon2id":
		got = argon2.IDKey([]byte(secret), salt, iterations, memory, parallelism, uint32(len(want)))
	case "argon2i":
		got = argon2.Key([]byte(secret), salt, iterations, memory, parallelism, uint32(len(want)))
	default:
		return false
	}
	return subtle.ConstantTimeCompare(got, want) == 1
}
