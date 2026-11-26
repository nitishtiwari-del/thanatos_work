// SPDX-FileCopyrightText: 2023-2026 Sayantan Santra <sayantan.santra689@gmail.com>
// SPDX-License-Identifier: MIT

package app

import (
	"encoding/base64"
	"fmt"
	"strconv"
	"strings"

	"golang.org/x/crypto/argon2"
)

// verifyArgon2 checks a password against a PHC-formatted Argon2 hash, the
// way the reference's PasswordHash::new + Argon2::verify_password pair
// does. A malformed hash panics the process, exactly like the original's
// expect on PasswordHash::new.
func verifyArgon2(encoded, password string) bool {
	params, salt, hash, err := parsePHC(encoded)
	if err != nil {
		// The reference panics when the configured hash is invalid.
		panicHashInvalid(err)
	}
	key := argon2.IDKey([]byte(password), salt, params.time, params.memory, params.threads, uint32(len(hash)))
	return constantTimeEqual(key, hash)
}

// argon2Params holds the parameters of a PHC hash.
type argon2Params struct {
	time    uint32
	memory  uint32
	threads uint8
}

// parsePHC parses "$argon2id$v=19$m=65536,t=3,p=4$<salt>$<hash>".
func parsePHC(encoded string) (params argon2Params, salt, hash []byte, err error) {
	parts := strings.Split(encoded, "$")
	// parts[0] must be empty (the string starts with $).
	if len(parts) < 4 || parts[0] != "" {
		return params, nil, nil, fmt.Errorf("invalid hash")
	}
	if !strings.HasPrefix(parts[1], "argon2") {
		return params, nil, nil, fmt.Errorf("invalid algorithm")
	}
	for _, part := range parts[2:] {
		if strings.HasPrefix(part, "v=") {
			if _, e := strconv.Atoi(part[2:]); e != nil {
				return params, nil, nil, fmt.Errorf("invalid version")
			}
			continue
		}
		if strings.HasPrefix(part, "m=") {
			v, e := strconv.ParseUint(part[2:], 10, 32)
			if e != nil {
				return params, nil, nil, fmt.Errorf("invalid m")
			}
			params.memory = uint32(v)
			continue
		}
		if strings.HasPrefix(part, "t=") {
			v, e := strconv.ParseUint(part[2:], 10, 32)
			if e != nil {
				return params, nil, nil, fmt.Errorf("invalid t")
			}
			params.time = uint32(v)
			continue
		}
		if strings.HasPrefix(part, "p=") {
			v, e := strconv.ParseUint(part[2:], 10, 8)
			if e != nil {
				return params, nil, nil, fmt.Errorf("invalid p")
			}
			params.threads = uint8(v)
			continue
		}
		// Unrecognised parameter sets are rejected.
		return params, nil, nil, fmt.Errorf("invalid parameter")
	}
	if len(parts) < 5 {
		return params, nil, nil, fmt.Errorf("missing salt")
	}
	salt, err = base64.RawStdEncoding.DecodeString(parts[len(parts)-2])
	if err != nil {
		return params, nil, nil, fmt.Errorf("invalid salt")
	}
	hash, err = base64.RawStdEncoding.DecodeString(parts[len(parts)-1])
	if err != nil {
		return params, nil, nil, fmt.Errorf("invalid hash")
	}
	if params.memory == 0 || params.time == 0 || params.threads == 0 {
		// Defaults of Argon2::default(): 19 MiB, t=2, p=1.
		if params.memory == 0 {
			params.memory = 19 * 1024
		}
		if params.time == 0 {
			params.time = 2
		}
		if params.threads == 0 {
			params.threads = 1
		}
	}
	return params, salt, hash, nil
}

// constantTimeEqual compares two slices in constant time.
func constantTimeEqual(a, b []byte) bool {
	if len(a) != len(b) {
		return false
	}
	var diff byte
	for i := range a {
		diff |= a[i] ^ b[i]
	}
	return diff == 0
}
