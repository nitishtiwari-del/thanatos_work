// SPDX-FileCopyrightText: 2023-2026 Sayantan Santra <sayantan.santra689@gmail.com>
// SPDX-License-Identifier: MIT

// Package session implements the cookie backed session store the login flow
// uses, with the same cookie name and attributes actix-session emits.
package session

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"strings"
	"time"

	"chhoto-url/internal/httpx"
)

// CookieName is the name of the session cookie.
const CookieName = "id"

// TokenKey is the entry the login stores in the session.
const TokenKey = "chhoto-url-auth"

// ttl is the session lifetime, seven days like the original.
const ttl = 7 * 24 * time.Hour

// Store signs and encrypts the session contents with a key generated at
// startup, so a restart invalidates older logins exactly like the original.
type Store struct {
	gcm cipher.AEAD
}

// New creates a store with a fresh random key.
func New() (*Store, error) {
	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		return nil, err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	return &Store{gcm: gcm}, nil
}

// Session is the per-request view of the session.
type Session struct {
	store   *Store
	entries map[string]string
	// dirty records that the contents changed and a cookie must be written.
	dirty bool
	// loaded records that the session came from a valid cookie.
	loaded bool
}

// Middleware reads the session of a request and returns a function that
// attaches the updated cookie to a response.
func (s *Store) Middleware() func(*httpx.Request) (*Session, func(*httpx.Response) *httpx.Response) {
	return func(req *httpx.Request) (*Session, func(*httpx.Response) *httpx.Response) {
		sess := s.load(req)
		finish := func(resp *httpx.Response) *httpx.Response {
			return s.finish(sess, resp)
		}
		return sess, finish
	}
}

// load extracts the session entries from the request cookie.
func (s *Store) load(req *httpx.Request) *Session {
	sess := &Session{store: s, entries: map[string]string{}}
	cookie := findCookie(req.Get("Cookie"))
	if cookie == "" {
		return sess
	}
	entries, ok := s.decode(cookie)
	if !ok {
		return sess
	}
	sess.entries = entries
	sess.loaded = true
	return sess
}

// finish writes the updated session cookie onto the response, the way the
// session middleware does on the way out. A session that changed is encoded
// again, even when it ran out of entries; a brand new session that changed but
// holds nothing stays without a cookie, which is what the original leaves a
// request that carries no session cookie at all.
func (s *Store) finish(sess *Session, resp *httpx.Response) *httpx.Response {
	if !sess.dirty {
		return resp
	}
	if len(sess.entries) == 0 && !sess.loaded {
		return resp
	}
	value, err := s.encode(sess.entries)
	if err != nil {
		return resp
	}
	resp.AddHeader("set-cookie", CookieName+"="+value+"; HttpOnly; SameSite=Strict; Path=/; Max-Age=604800")
	return resp
}

// Get returns the value of a session entry.
func (sess *Session) Get(key string) (string, bool) {
	v, ok := sess.entries[key]
	return v, ok
}

// Insert stores a value, marking the session for a cookie update.
func (sess *Session) Insert(key, value string) {
	sess.entries[key] = value
	sess.dirty = true
}

// Remove deletes an entry, returning whether it existed. Removing marks the
// session for a cookie update even when the entry was not there, the way the
// session of the original does, so the cookie is written again either way.
func (sess *Session) Remove(key string) bool {
	_, ok := sess.entries[key]
	delete(sess.entries, key)
	sess.dirty = true
	return ok
}

// findCookie extracts the value of the session cookie from a Cookie header.
func findCookie(header string) string {
	for _, part := range strings.Split(header, ";") {
		part = strings.TrimSpace(part)
		if len(part) >= len(CookieName)+1 && strings.EqualFold(part[:len(CookieName)], CookieName) && part[len(CookieName)] == '=' {
			return part[len(CookieName)+1:]
		}
	}
	return ""
}

// encode serialises, encrypts and base64s the session entries.
func (s *Store) encode(entries map[string]string) (string, error) {
	var plaintext strings.Builder
	first := true
	for k, v := range entries {
		if !first {
			plaintext.WriteByte(0x1f)
		}
		first = false
		plaintext.WriteString(k)
		plaintext.WriteByte(0x1e)
		plaintext.WriteString(v)
	}
	nonce := make([]byte, s.gcm.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return "", err
	}
	sealed := s.gcm.Seal(nonce, nonce, []byte(plaintext.String()), nil)
	return base64.StdEncoding.EncodeToString(sealed), nil
}

// decode opens a session cookie value.
func (s *Store) decode(value string) (map[string]string, bool) {
	raw, err := base64.StdEncoding.DecodeString(value)
	if err != nil {
		return nil, false
	}
	ns := s.gcm.NonceSize()
	if len(raw) < ns {
		return nil, false
	}
	plaintext, err := s.gcm.Open(nil, raw[:ns], raw[ns:], nil)
	if err != nil {
		return nil, false
	}
	entries := map[string]string{}
	for _, pair := range strings.Split(string(plaintext), "\x1f") {
		kv := strings.SplitN(pair, "\x1e", 2)
		if len(kv) == 2 {
			entries[kv[0]] = kv[1]
		}
	}
	return entries, true
}

// Now returns the current time; used to compute token expiry.
func Now() int64 {
	return time.Now().Unix()
}
