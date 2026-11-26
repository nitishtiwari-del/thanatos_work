// SPDX-FileCopyrightText: 2023-2026 Sayantan Santra <sayantan.santra689@gmail.com>
// SPDX-License-Identifier: MIT

package auth

import (
	"encoding/base64"
	"errors"
	"strconv"
	"strings"

	"golang.org/x/crypto/argon2"
)

// verifyArgon2 checks a secret against a PHC formatted Argon2id hash, the way
// the argon2 crate verifies a password hash.
func verifyArgon2(phc, secret string) bool {
	params, salt, hash, err := parsePHC(phc)
	if err != nil {
		// The original unwraps the hash it cannot read with an expect, which
		// takes the whole process down; a request that checks such a hash is
		// never answered.
		panic("The provided password hash is invalid.")
	}
	derived := argon2.IDKey([]byte(secret), salt, params.time, params.memory, params.threads, uint32(len(hash)))
	if len(derived) != len(hash) {
		return false
	}
	for i := range hash {
		if derived[i] != hash[i] {
			return false
		}
	}
	return true
}

// argon2Params are the cost parameters of a PHC hash.
type argon2Params struct {
	memory  uint32
	threads uint8
	time    uint32
}

// parsePHC reads the "$argon2id$v=19$m=…,t=…,p=…$salt$hash" format.
func parsePHC(phc string) (params argon2Params, salt, hash []byte, err error) {
	parts := strings.Split(phc, "$")
	// parts[0] is empty because of the leading $.
	if len(parts) < 4 || parts[1] != "argon2id" {
		return params, nil, nil, errors.New("unsupported hash")
	}
	version := 0
	for _, field := range strings.Split(parts[2], ",") {
		key, value, found := strings.Cut(field, "=")
		if !found {
			continue
		}
		switch key {
		case "v":
			version, err = strconv.Atoi(value)
			if err != nil {
				return params, nil, nil, err
			}
		case "m", "t", "p":
			n, convErr := strconv.Atoi(value)
			if convErr != nil {
				return params, nil, nil, convErr
			}
			switch key {
			case "m":
				params.memory = uint32(n)
			case "t":
				params.time = uint32(n)
			case "p":
				params.threads = uint8(n)
			}
		}
	}
	if version != 19 {
		return params, nil, nil, errors.New("unsupported version")
	}
	salt, err = base64.RawStdEncoding.DecodeString(parts[3])
	if err != nil {
		return params, nil, nil, err
	}
	if len(parts) >= 5 {
		hash, err = base64.RawStdEncoding.DecodeString(parts[4])
		if err != nil {
			return params, nil, nil, err
		}
	}
	return params, salt, hash, nil
}
