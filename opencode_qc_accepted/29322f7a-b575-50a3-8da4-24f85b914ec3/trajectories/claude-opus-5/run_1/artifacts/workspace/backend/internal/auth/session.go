// SPDX-FileCopyrightText: 2023-2026 Sayantan Santra <sayantan.santra689@gmail.com>
// SPDX-License-Identifier: MIT

package auth

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"strings"

	"github.com/SinTan1729/chhoto-url/backend/internal/httpd"
)

// CookieName is the name of the session cookie.
const CookieName = "id"

// cookieAttributes are the attributes sent with every session cookie.
const cookieAttributes = "; HttpOnly; SameSite=Strict; Path=/; Max-Age=604800"

// SessionKeyLength is the size of the random key signing session cookies.
const SessionKeyLength = 64

// Session holds the state of one request's session. The key is generated at
// startup so that a restart invalidates older logins.
type Session struct {
	state   map[string]string
	changed bool
	loaded  bool
	key     []byte
}

// NewKey generates the signing key for session cookies.
func NewKey() []byte {
	key := make([]byte, SessionKeyLength)
	if _, err := rand.Read(key); err != nil {
		panic("Unable to generate session key")
	}
	return key
}

// Load reads the session from the request's cookies. A missing, malformed or
// tampered cookie yields an empty session.
func Load(req *httpd.Request, key []byte) *Session {
	s := &Session{state: map[string]string{}, key: key}
	for _, header := range req.Header.All("Cookie") {
		for _, pair := range strings.Split(header, ";") {
			name, value, ok := strings.Cut(strings.TrimSpace(pair), "=")
			if !ok || strings.TrimSpace(name) != CookieName {
				continue
			}
			if state, ok := decodeCookie(strings.TrimSpace(value), key); ok {
				s.state = state
				s.loaded = true
				return s
			}
		}
	}
	return s
}

// Get returns a session entry.
func (s *Session) Get(key string) (string, bool) {
	v, ok := s.state[key]
	return v, ok
}

// Insert stores a session entry and marks the session as changed.
func (s *Session) Insert(key, value string) {
	s.state[key] = value
	s.changed = true
}

// Remove drops a session entry. The session counts as changed even when the
// entry was absent, just like the original's session store.
func (s *Session) Remove(key string) bool {
	_, existed := s.state[key]
	delete(s.state, key)
	s.changed = true
	return existed
}

// Changed reports whether a new cookie has to be sent. An emptied session that
// was never loaded from a cookie needs none.
func (s *Session) Changed() bool {
	return s.changed && (s.loaded || len(s.state) > 0)
}

// CookieHeader renders the set-cookie value for the current state.
func (s *Session) CookieHeader() string {
	return CookieName + "=" + encodeCookie(s.state, s.key) + cookieAttributes
}

func encodeCookie(state map[string]string, key []byte) string {
	payload, err := json.Marshal(state)
	if err != nil {
		return ""
	}
	encoded := base64.RawURLEncoding.EncodeToString(payload)
	return encoded + "." + base64.RawURLEncoding.EncodeToString(sign(encoded, key))
}

func decodeCookie(value string, key []byte) (map[string]string, bool) {
	encoded, mac, ok := strings.Cut(value, ".")
	if !ok {
		return nil, false
	}
	want, err := base64.RawURLEncoding.DecodeString(mac)
	if err != nil || !hmac.Equal(want, sign(encoded, key)) {
		return nil, false
	}
	payload, err := base64.RawURLEncoding.DecodeString(encoded)
	if err != nil {
		return nil, false
	}
	state := map[string]string{}
	if err := json.Unmarshal(payload, &state); err != nil {
		return nil, false
	}
	return state, true
}

func sign(value string, key []byte) []byte {
	mac := hmac.New(sha256.New, key)
	mac.Write([]byte(value))
	return mac.Sum(nil)
}
