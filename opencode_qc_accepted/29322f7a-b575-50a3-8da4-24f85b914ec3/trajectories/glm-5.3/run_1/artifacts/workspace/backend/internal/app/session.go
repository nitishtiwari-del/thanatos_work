// SPDX-FileCopyrightText: 2023-2026 Sayantan Santra <sayantan.santra689@gmail.com>
// SPDX-License-Identifier: MIT

package app

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"strings"
	"time"
)

// sessionCookieName is the name of the session cookie, matching the
// reference's default.
const sessionCookieName = "id"

// sessionTTL is the cookie lifetime (7 days), matching the reference.
const sessionTTL = 7 * 24 * time.Hour

// sessionStore signs and verifies session cookies. The key is generated at
// startup, so restarting invalidates older logins, exactly like the
// original.
type sessionStore struct {
	key []byte
}

func newSessionStore() *sessionStore {
	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		panic("unable to generate the session key")
	}
	return &sessionStore{key: key}
}

// session is the per-request session state.
type session struct {
	store   *sessionStore
	values  map[string]string
	dirty   bool
	removed bool
}

// get returns the value for a key.
func (s *session) get(key string) (string, bool) {
	v, ok := s.values[key]
	return v, ok
}

// insert stores a value, marking the session for a new cookie.
func (s *session) insert(key, value string) {
	s.values[key] = value
	s.dirty = true
}

// remove drops a value; it reports whether the key was present. The removal
// also marks the session for a new cookie.
func (s *session) remove(key string) bool {
	if _, ok := s.values[key]; !ok {
		return false
	}
	delete(s.values, key)
	s.dirty = true
	s.removed = true
	return true
}

// encode serialises the session values into a signed cookie value.
func (st *sessionStore) encode(values map[string]string) string {
	data, err := json.Marshal(values)
	if err != nil {
		data = []byte("{}")
	}
	mac := hmac.New(sha256.New, st.key)
	mac.Write(data)
	payload := base64.RawStdEncoding.EncodeToString(data)
	signature := base64.RawStdEncoding.EncodeToString(mac.Sum(nil))
	return payload + "." + signature
}

// decode parses a cookie value back into session values, returning nil when
// the signature is invalid.
func (st *sessionStore) decode(value string) map[string]string {
	dot := strings.IndexByte(value, '.')
	if dot < 0 {
		return nil
	}
	payload, err := base64.RawStdEncoding.DecodeString(value[:dot])
	if err != nil {
		return nil
	}
	signature, err := base64.RawStdEncoding.DecodeString(value[dot+1:])
	if err != nil {
		return nil
	}
	mac := hmac.New(sha256.New, st.key)
	mac.Write(payload)
	if !hmac.Equal(signature, mac.Sum(nil)) {
		return nil
	}
	values := map[string]string{}
	if err := json.Unmarshal(payload, &values); err != nil {
		return nil
	}
	return values
}

// loadSession reads the session for a request.
func (a *App) loadSession(req *request) *session {
	s := &session{store: a.sessions, values: map[string]string{}}
	cookie := firstCookie(req.http.Header.Get("cookie"), sessionCookieName)
	if cookie == "" {
		return s
	}
	if values := a.sessions.decode(cookie); values != nil {
		s.values = values
	}
	return s
}

// applySession adds the Set-Cookie header to a response when the session was
// modified.
func (a *App) applySession(resp *response, s *session) {
	if !s.dirty {
		return
	}
	value := s.store.encode(s.values)
	if s.removed && len(s.values) == 0 {
		// A cleared session still gets a fresh cookie, matching the
		// original's logout behaviour.
		value = ""
	}
	cookie := &http.Cookie{
		Name:     sessionCookieName,
		Value:    value,
		Path:     "/",
		MaxAge:   int(sessionTTL / time.Second),
		HttpOnly: true,
		SameSite: http.SameSiteStrictMode,
	}
	resp.http.Header.Add("set-cookie", cookie.String())
}

// firstCookie returns the value of the first cookie with the given name, the
// way the reference parses the Cookie header.
func firstCookie(header, name string) string {
	for _, part := range strings.Split(header, ";") {
		part = strings.TrimSpace(part)
		if eq := strings.IndexByte(part, '='); eq >= 0 {
			key := strings.TrimSpace(part[:eq])
			if key == name {
				return part[eq+1:]
			}
		}
	}
	return ""
}

// genTokenText creates the session token stored for a logged-in user.
func genTokenText() string {
	return "chhoto-url-auth;" + itoa(time.Now().Unix()+int64(sessionTTL/time.Second))
}

// isTokenValid checks a session token: the text must match and the expiry
// must be in the future.
func isTokenValid(token string) bool {
	parts := strings.Split(token, ";")
	if len(parts) < 2 {
		return false
	}
	text := parts[0]
	expiry, ok := parseInt(parts[1])
	if !ok {
		return false
	}
	return text == "chhoto-url-auth" && time.Now().Unix() < expiry
}
