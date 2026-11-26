package jwttools

import (
	"encoding/hex"
	"testing"
)

// TestBase64URLDecode pins Node's Buffer.from(padded, "base64") behaviour for
// the shapes a JWS token produces; every expectation was probed from Node.
func TestBase64URLDecode(t *testing.T) {
	cases := []struct {
		in   string
		want string // hex
	}{
		{"", ""},
		{"a", ""},
		{"ab", "69"},
		{"abc", "69b7"},
		{"abcd", "69b71d"},
		{"aGVsbG8", "68656c6c6f"},
		{"YQ", "61"},
		{"YQ=", "61"},
		{"YQ==", "61"},
		{"AAAA", "000000"},
		{"AAA", "0000"},
		{"AA", "00"},
		{"A", ""},
		{"e30", "7b7d"},
		{"eyJhbGciOiJIUzI1NiJ9", "7b22616c67223a224853323536227d"},
		{"_-_-", "ffeffe"},
		{"----", "fbefbe"},
		{"__", "ff"},
		{"--", "fb"},
	}
	for _, c := range cases {
		got := hex.EncodeToString(Base64URLDecode(c.in))
		if got != c.want {
			t.Errorf("Base64URLDecode(%q) = %s, want %s", c.in, got, c.want)
		}
	}
}

// TestDecodeJWTWellFormed checks the happy path with a token the original
// accepts.
func TestDecodeJWTWellFormed(t *testing.T) {
	token := "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiJ1MSIsImF1ZCI6ImFwaSIsImlzcyI6Imh0dHBzOi8vaXNzdWVyLmV4YW1wbGUiLCJqdGkiOiIxIiwiZXhwIjoxNzAwMDAwNjAwLCJpYXQiOjE3MDAwMDAwMDB9.c2ln"
	d, err := DecodeJWT(token)
	if err != nil {
		t.Fatalf("DecodeJWT: %v", err)
	}
	if alg, _ := d.Header.GetString("alg"); alg != "HS256" {
		t.Errorf("header alg = %q, want HS256", alg)
	}
	if sub, _ := d.Payload.GetString("sub"); sub != "u1" {
		t.Errorf("payload sub = %q, want u1", sub)
	}
	if !d.SignaturePresent || d.SignatureBytes != 3 {
		t.Errorf("signature = present:%v bytes:%d, want present 3 bytes", d.SignaturePresent, d.SignatureBytes)
	}
	if d.SigningInput != token[:len(token)-len(".c2ln")] {
		t.Errorf("signing input = %q", d.SigningInput)
	}
}
