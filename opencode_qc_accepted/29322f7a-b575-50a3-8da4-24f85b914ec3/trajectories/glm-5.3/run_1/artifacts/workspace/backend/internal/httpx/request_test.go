// SPDX-FileCopyrightText: 2023-2026 Sayantan Santra <sayantan.santra689@gmail.com>
// SPDX-License-Identifier: MIT

package httpx

import "testing"

func TestParseSimpleRequest(t *testing.T) {
	buf := []byte("GET /api/whoami HTTP/1.1\r\nHost: x\r\nConnection: close\r\n\r\n")
	req, consumed, err := parseRequest(buf)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if req == nil {
		t.Fatal("expected a request")
	}
	if req.Method != "GET" || req.Path != "/api/whoami" {
		t.Errorf("got %s %s", req.Method, req.Path)
	}
	if consumed != len(buf) {
		t.Errorf("consumed %d, want %d", consumed, len(buf))
	}
}

func TestParseIncompleteRequest(t *testing.T) {
	buf := []byte("GET / HTTP/1.1\r\nHost:")
	req, _, err := parseRequest(buf)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if req != nil {
		t.Error("expected no request yet")
	}
}

func TestParseLoneLineEnding(t *testing.T) {
	buf := []byte("\r\nGET / HTTP/1.1\r\n\r\n")
	req, _, err := parseRequest(buf)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if req == nil || req.Method != "GET" {
		t.Fatal("expected a GET request")
	}
}

func TestParseBadMethod(t *testing.T) {
	buf := []byte("GE(T / HTTP/1.1\r\n\r\n")
	if _, _, err := parseRequest(buf); err == nil {
		t.Error("expected an error")
	}
}

func TestParseTooManyHeaders(t *testing.T) {
	buf := []byte("GET / HTTP/1.1\r\n")
	for i := 0; i < maxHeaders+1; i++ {
		buf = append(buf, []byte("X-Test: 1\r\n")...)
	}
	buf = append(buf, []byte("\r\n")...)
	if _, _, err := parseRequest(buf); err != errTooManyHeaders {
		t.Errorf("expected errTooManyHeaders, got %v", err)
	}
}
