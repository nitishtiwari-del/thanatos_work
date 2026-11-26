// Package jwttools implements JWT decoding, analysis, verification and test
// signing with the Go standard library only, matching the original jwt.ts.
package jwttools

import (
	"crypto"
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/hmac"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"fmt"
	"math"
	"math/big"
	"strings"
	"time"

	"github.com/basitalisandhu/dev-mcp-servers/internal/jsdate"
	"github.com/basitalisandhu/dev-mcp-servers/internal/jsval"
)

// The algorithms the server accepts, in the original's order.
var (
	HMACAlgorithms = []string{"HS256", "HS384", "HS512"}
	RSAAlgorithms  = []string{"RS256", "RS384", "RS512"}
	Algorithms     = append(append([]string{}, HMACAlgorithms...), RSAAlgorithms...)
)

// hashFor maps an algorithm to its digest, as the original's HASH table does.
func hashFor(algorithm string) crypto.Hash {
	switch algorithm {
	case "HS256", "RS256":
		return crypto.SHA256
	case "HS384", "RS384":
		return crypto.SHA384
	case "HS512", "RS512":
		return crypto.SHA512
	}
	return crypto.SHA256
}

// Decoded is the result of decodeJwt.
type Decoded struct {
	Header           *jsval.Obj
	Payload          *jsval.Obj
	SignaturePresent bool
	SignatureBytes   int
	SigningInput     string
	Signature        []byte
}

// Finding is one analysis result.
type Finding struct {
	Code     string
	Severity string
	Message  string
}

// Analysis is the result of analyseJwt.
type Analysis struct {
	Findings []Finding
	Times    *jsval.Obj
}

// Base64URLDecode decodes base64url the way Node's Buffer.from(padded,
// "base64") does for the shapes a JWS token can produce.
func Base64URLDecode(s string) []byte {
	padded := strings.NewReplacer("-", "+", "_", "/").Replace(s)
	padded += strings.Repeat("=", (4-len(s)%4)%4)
	return decodeBase64Padded(padded)
}

// decodeBase64Padded decodes groups of four characters, dropping data that a
// group with fewer than two characters would carry, as Node's decoder does.
func decodeBase64Padded(s string) []byte {
	var out []byte
	for i := 0; i+3 < len(s)+0 || i < len(s); i += 4 {
		group := s[i:]
		if len(group) > 4 {
			group = group[:4]
		}
		// Count the data characters before the first padding sign.
		n := 0
		for _, c := range group {
			if c == '=' {
				break
			}
			if !isBase64Char(byte(c)) {
				// Node ignores characters outside the alphabet.
				continue
			}
			n++
		}
		if n >= 2 {
			// Decode the group's data characters.
			acc := 0
			count := 0
			for _, c := range group {
				if c == '=' || !isBase64Char(byte(c)) {
					continue
				}
				acc = acc<<6 | base64Value(byte(c))
				count++
			}
			switch {
			case count >= 4:
				out = append(out, byte(acc>>16), byte(acc>>8), byte(acc))
			case count == 3:
				out = append(out, byte(acc>>10), byte(acc>>2))
			case count == 2:
				out = append(out, byte(acc>>4))
			}
		}
		if len(group) < 4 {
			break
		}
	}
	return out
}

func isBase64Char(c byte) bool {
	return c >= 'A' && c <= 'Z' || c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '+' || c == '/'
}

func base64Value(c byte) int {
	switch {
	case c >= 'A' && c <= 'Z':
		return int(c - 'A')
	case c >= 'a' && c <= 'z':
		return int(c-'a') + 26
	case c >= '0' && c <= '9':
		return int(c-'0') + 52
	case c == '+':
		return 62
	default:
		return 63
	}
}

// Base64URLEncode encodes bytes the way the original's base64urlEncode does.
func Base64URLEncode(b []byte) string {
	const alphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/"
	var out strings.Builder
	for i := 0; i+3 <= len(b); i += 3 {
		v := int(b[i])<<16 | int(b[i+1])<<8 | int(b[i+2])
		out.WriteByte(alphabet[v>>18&0x3f])
		out.WriteByte(alphabet[v>>12&0x3f])
		out.WriteByte(alphabet[v>>6&0x3f])
		out.WriteByte(alphabet[v&0x3f])
	}
	rem := len(b) % 3
	switch rem {
	case 1:
		v := int(b[len(b)-1]) << 16
		out.WriteByte(alphabet[v>>18&0x3f])
		out.WriteByte(alphabet[v>>12&0x3f])
		out.WriteString("==")
	case 2:
		v := int(b[len(b)-2])<<16 | int(b[len(b)-1])<<8
		out.WriteByte(alphabet[v>>18&0x3f])
		out.WriteByte(alphabet[v>>12&0x3f])
		out.WriteByte(alphabet[v>>6&0x3f])
		out.WriteString("=")
	}
	return strings.NewReplacer("+", "-", "/", "_", "=", "").Replace(out.String())
}

// DecodeJWT decodes a compact JWS token without verifying anything.
func DecodeJWT(token string) (*Decoded, error) {
	trimmed := strings.TrimLeft(token, " \t\n\v\f\r\x00\u00a0\ufeff") // token.trim()
	trimmed = trimSuffixBearer(trimmed)
	trimmed = strings.TrimRight(trimmed, " \t\n\v\f\r\x00\u00a0\ufeff")
	parts := strings.Split(trimmed, ".")
	if len(parts) != 3 {
		return nil, fmt.Errorf("a JWS compact token has three dot-separated parts; this one has %d", len(parts))
	}
	h, p, s := parts[0], parts[1], parts[2]
	if !isBase64URLChars(h) || !isBase64URLChars(p) || !isBase64URLChars(s) {
		return nil, errors.New("token parts must be base64url (letters, digits, - and _)")
	}
	header, err := decodePartJSON(h)
	if err != nil {
		return nil, errors.New("header is not base64url-encoded JSON")
	}
	payload, err := decodePartJSON(p)
	if err != nil {
		return nil, errors.New("payload is not base64url-encoded JSON (encrypted JWE tokens cannot be decoded here)")
	}
	if !isJSONObject(header) {
		return nil, errors.New("header is not a JSON object")
	}
	if !isJSONObject(payload) {
		return nil, errors.New("payload is not a JSON object")
	}
	signature := Base64URLDecode(s)
	headerObj, _ := header.(*jsval.Obj)
	payloadObj, _ := payload.(*jsval.Obj)
	return &Decoded{
		Header:           headerObj,
		Payload:          payloadObj,
		SignaturePresent: len(s) > 0,
		SignatureBytes:   len(signature),
		SigningInput:     h + "." + p,
		Signature:        signature,
	}, nil
}

// trimSuffixBearer removes a leading "Bearer " as /^Bearer\s+/i does: the word
// Bearer, then one or more whitespace characters.
func trimSuffixBearer(s string) string {
	if len(s) < 6 || !strings.EqualFold(s[:6], "bearer") {
		return s
	}
	i := 6
	for i < len(s) && isJSWhitespace(s[i]) {
		i++
	}
	if i == 6 {
		return s
	}
	return s[i:]
}

func isJSWhitespace(c byte) bool {
	switch c {
	case ' ', '\t', '\n', '\v', '\f', '\r':
		return true
	}
	return false
}

func isBase64URLChars(s string) bool {
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c >= 'A' && c <= 'Z' || c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '-' || c == '_' {
			continue
		}
		return false
	}
	return true
}

func decodePartJSON(part string) (jsval.Value, error) {
	raw := Base64URLDecode(part)
	v, perr := jsval.ParseBytes(raw)
	if perr != nil {
		return nil, perr
	}
	return v, nil
}

func isJSONObject(v jsval.Value) bool {
	if v == nil {
		return false
	}
	_, ok := v.(*jsval.Obj)
	return ok
}

// ISO renders seconds the way new Date(seconds * 1000).toISOString() does.
func ISO(seconds float64) string {
	return jsdate.ToISOString(int64(seconds * 1000))
}

// humanDuration is the original's humanDuration, with Math.round and
// toFixed(1) semantics.
func humanDuration(seconds float64) string {
	abs := math.Abs(seconds)
	if abs < 60 {
		return fmt.Sprintf("%d s", jsRound(abs))
	}
	if abs < 3600 {
		return fmt.Sprintf("%d min", jsRound(abs/60))
	}
	if abs < 86400 {
		return toFixed1(abs/3600) + " h"
	}
	return toFixed1(abs/86400) + " days"
}

// jsRound is Math.round: ties go to +Infinity.
func jsRound(f float64) int64 {
	return int64(math.Floor(f + 0.5))
}

// toFixed1 formats f with one decimal place, the way Number.toFixed(1) does:
// the closest decimal tenth of the exact binary value, with ties going to the
// larger value.
func toFixed1(f float64) string {
	scaled := new(big.Float).SetPrec(256).SetFloat64(f)
	scaled.Mul(scaled, big.NewFloat(10))
	n, _ := scaled.Int(nil) // truncates toward zero
	frac := new(big.Float).SetPrec(256).Sub(scaled, new(big.Float).SetInt(n))
	half := big.NewFloat(0.5)
	switch c := frac.Cmp(half); {
	case c >= 0:
		// Round up: away from zero for positives, and the larger value on a
		// positive tie.
		n.Add(n, big.NewInt(1))
	case c < 0 && frac.Cmp(new(big.Float).Neg(half)) < 0:
		// Beyond half a unit away in the negative direction.
		n.Sub(n, big.NewInt(1))
	}
	return formatTenths(n)
}

func formatTenths(n *big.Int) string {
	neg := n.Sign() < 0
	whole := new(big.Int).Abs(n)
	whole.Div(whole, big.NewInt(10))
	tenths := new(big.Int).Abs(n)
	tenths.Mod(tenths, big.NewInt(10))
	s := whole.String() + "." + tenths.String()
	if neg {
		return "-" + s
	}
	return s
}

// sensitiveClaimKey reports whether a payload key matches the original's
// sensitive-claim pattern:
// /(password|passwd|secret|ssn|social.?security|credit.?card|card.?number|cvv|private.?key|api.?key)/i
func sensitiveClaimKey(key string) bool {
	lower := strings.ToLower(key)
	words := []string{"password", "passwd", "secret", "ssn", "social", "credit", "card", "cvv", "private", "api"}
	// The pattern allows one optional non-newline character between the parts of
	// the compound words; check each compound and the plain words.
	if strings.Contains(lower, "password") || strings.Contains(lower, "passwd") ||
		strings.Contains(lower, "secret") || strings.Contains(lower, "ssn") ||
		strings.Contains(lower, "cvv") {
		return true
	}
	return matchCompound(lower, words)
}

// matchCompound matches the compound patterns: social.?security,
// credit.?card, card.?number, private.?key and api.?key, where ? allows any
// single character between the two parts.
func matchCompound(lower string, _ []string) bool {
	type pair struct{ a, b string }
	for _, p := range []pair{
		{"social", "security"}, {"credit", "card"}, {"card", "number"},
		{"private", "key"}, {"api", "key"},
	} {
		if i := strings.Index(lower, p.a); i >= 0 {
			rest := lower[i+len(p.a):]
			// Skip at most one character, then the second part.
			for j := 0; j <= 1 && j <= len(rest); j++ {
				if strings.HasPrefix(rest[j:], p.b) {
					return true
				}
			}
		}
	}
	return false
}

// AnalysisOptions mirrors the original's AnalysisOptions.
type AnalysisOptions struct {
	Now         *float64
	MaxTtlHours *float64
}

// AnalyseJWT inspects a decoded token and reports findings.
func AnalyseJWT(d *Decoded, options AnalysisOptions) Analysis {
	now := jsNow(options.Now)
	maxTtl := 24.0 * 3600
	if options.MaxTtlHours != nil {
		maxTtl = *options.MaxTtlHours * 3600
	}
	var findings []Finding
	times := jsval.NewObj()
	alg, _ := d.Header.GetString("alg")

	findings = append(findings, Finding{Code: "not-verified", Severity: "info",
		Message: "Decoded only. The signature was not checked; nothing in the payload can be trusted until verify_jwt succeeds with the expected key and algorithm."})

	if alg == "" {
		if _, present := d.Header.Get("alg"); !present {
			findings = append(findings, Finding{Code: "alg-missing", Severity: "high",
				Message: "Header has no alg. Libraries may reject it or fall back to an unsafe default."})
		}
	}
	if alg != "" && strings.EqualFold(alg, "none") {
		findings = append(findings, Finding{Code: "alg-none", Severity: "critical",
			Message: "alg is none: the token is unsigned. Any verifier that accepts none accepts forged tokens."})
	} else if alg != "" && !containsString(Algorithms, alg) && !registeredJWS(alg) {
		findings = append(findings, Finding{Code: "alg-unknown", Severity: "medium",
			Message: fmt.Sprintf("alg %s is not a registered JWS algorithm.", jsval.Quote(alg))})
	}
	if strings.HasPrefix(alg, "HS") {
		findings = append(findings, Finding{Code: "alg-symmetric", Severity: "info",
			Message: alg + " is symmetric: every party that can verify the token can also mint one."})
	}
	if !d.SignaturePresent {
		severity := "critical"
		if strings.EqualFold(alg, "none") {
			severity = "info"
		}
		findings = append(findings, Finding{Code: "signature-empty", Severity: severity,
			Message: "The signature part is empty."})
	}

	if _, ok := d.Header.Get("jku"); ok {
		findings = append(findings, Finding{Code: "header-key-url", Severity: "high",
			Message: "Header carries jku or x5u, a URL the verifier may fetch keys from. Verifiers must pin allowed key URLs or ignore these fields."})
	} else if _, ok := d.Header.Get("x5u"); ok {
		findings = append(findings, Finding{Code: "header-key-url", Severity: "high",
			Message: "Header carries jku or x5u, a URL the verifier may fetch keys from. Verifiers must pin allowed key URLs or ignore these fields."})
	}
	if _, ok := d.Header.Get("jwk"); ok {
		findings = append(findings, Finding{Code: "header-embedded-jwk", Severity: "high",
			Message: "Header embeds a jwk. A verifier that trusts it accepts a key chosen by the token's author."})
	}
	if kid, ok := d.Header.GetString("kid"); ok && containsAnyOf(kid, `\/'"`+"`;") {
		findings = append(findings, Finding{Code: "kid-suspicious", Severity: "medium",
			Message: "kid contains path or quote characters; verifiers that use kid in file paths or SQL are at risk."})
	}
	if typ, ok := d.Header.Get("typ"); ok {
		s := jsToString(typ)
		if !strings.EqualFold(s, "jwt") && !strings.Contains(s, "+") {
			findings = append(findings, Finding{Code: "typ-unusual", Severity: "info",
				Message: fmt.Sprintf("typ is %s rather than JWT.", stringifyValue(typ))})
		}
	}

	exp := secondsOf(d.Payload, "exp")
	iat := secondsOf(d.Payload, "iat")
	nbf := secondsOf(d.Payload, "nbf")
	for _, tc := range []struct {
		name  string
		value *float64
	}{
		{"exp", exp}, {"iat", iat}, {"nbf", nbf},
	} {
		if tc.value != nil && *tc.value > 1e11 {
			findings = append(findings, Finding{Code: tc.name + "-milliseconds", Severity: "medium",
				Message: fmt.Sprintf("%s=%s looks like milliseconds; JWT timestamps are seconds since the epoch.", tc.name, jsNumber(*tc.value))})
		} else if tc.value != nil {
			times.Set(tc.name, ISO(*tc.value))
		}
	}
	if exp == nil {
		findings = append(findings, Finding{Code: "exp-missing", Severity: "high",
			Message: "No exp claim: the token never expires."})
	} else if *exp <= 1e11 {
		if *exp <= now {
			findings = append(findings, Finding{Code: "expired", Severity: "high",
				Message: fmt.Sprintf("Expired %s ago (exp %s).", humanDuration(now-*exp), ISO(*exp))})
		}
		start := iat
		if start == nil {
			start = nbf
		}
		if start != nil && *start <= 1e11 {
			ttl := *exp - *start
			if ttl > maxTtl {
				severity := "medium"
				if ttl > 365*86400 {
					severity = "high"
				}
				hours := 24.0
				if options.MaxTtlHours != nil {
					hours = *options.MaxTtlHours
				}
				findings = append(findings, Finding{Code: "long-ttl", Severity: severity,
					Message: fmt.Sprintf("Lifetime is %s (iat/nbf to exp), above the %s h threshold. Long-lived bearer tokens widen the window after a leak.", humanDuration(ttl), jsNumber(hours))})
			}
		} else if *exp-now > maxTtl {
			hours := 24.0
			if options.MaxTtlHours != nil {
				hours = *options.MaxTtlHours
			}
			findings = append(findings, Finding{Code: "long-ttl", Severity: "medium",
				Message: fmt.Sprintf("Expires in %s, above the %s h threshold, and there is no iat to measure the full lifetime.", humanDuration(*exp-now), jsNumber(hours))})
		}
	}
	if nbf != nil && *nbf <= 1e11 && *nbf > now+300 {
		findings = append(findings, Finding{Code: "not-yet-valid", Severity: "medium",
			Message: fmt.Sprintf("nbf is %s in the future (%s).", humanDuration(*nbf-now), ISO(*nbf))})
	}
	if iat != nil && *iat <= 1e11 && *iat > now+300 {
		findings = append(findings, Finding{Code: "iat-future", Severity: "medium",
			Message: fmt.Sprintf("iat is %s in the future; clocks disagree or the token is forged.", humanDuration(*iat-now))})
	}
	if iat == nil {
		findings = append(findings, Finding{Code: "iat-missing", Severity: "low",
			Message: "No iat claim, so the token's age cannot be measured."})
	}
	if _, ok := d.Payload.Get("aud"); !ok {
		findings = append(findings, Finding{Code: "aud-missing", Severity: "medium",
			Message: "No aud claim: the token can be replayed against any service that shares the key."})
	}
	if _, ok := d.Payload.Get("iss"); !ok {
		findings = append(findings, Finding{Code: "iss-missing", Severity: "medium",
			Message: "No iss claim: verifiers cannot pin the issuer."})
	}
	if _, ok := d.Payload.Get("sub"); !ok {
		findings = append(findings, Finding{Code: "sub-missing", Severity: "low",
			Message: "No sub claim."})
	}
	if _, ok := d.Payload.Get("jti"); !ok {
		findings = append(findings, Finding{Code: "jti-missing", Severity: "info",
			Message: "No jti claim, so individual tokens cannot be revoked or deduplicated."})
	}
	var sensitive []string
	for _, k := range d.Payload.Keys() {
		if sensitiveClaimKey(k) {
			sensitive = append(sensitive, k)
		}
	}
	if len(sensitive) > 0 {
		findings = append(findings, Finding{Code: "sensitive-claims", Severity: "high",
			Message: fmt.Sprintf("Payload contains %s. JWS payloads are only base64url-encoded, not encrypted; anyone holding the token can read them.", strings.Join(sensitive, ", "))})
	}
	return Analysis{Findings: findings, Times: times}
}

// --- key handling ---

// keyKind classifies a parsed PEM key the way createPrivateKey and
// createPublicKey report through asymmetricKeyType.
type parsedKey struct {
	rsa  *rsa.PrivateKey
	pub  *rsa.PublicKey
	kind string
}

// KeyObjectFor mirrors keyObjectFor: HS algorithms use the raw string as the
// secret; RS algorithms need a PEM key.
func KeyObjectFor(algorithm, key, usage string) (*parsedKey, []byte, error) {
	if strings.HasPrefix(algorithm, "HS") {
		if len(key) == 0 {
			return nil, nil, errors.New("an HMAC key must not be empty")
		}
		return nil, []byte(key), nil
	}
	parsed, err := parsePEMKey(key, usage)
	if err != nil {
		word := "private"
		if usage == "verify" {
			word = "public (or private)"
		}
		return nil, nil, fmt.Errorf("key is not a PEM %s key: %s", word, err.Error())
	}
	return parsed, nil, nil
}

const decoderError = "error:1E08010C:DECODER routines::unsupported"

// parsePEMKey parses the PEM shapes Node accepts, reporting Node's decoder
// error for anything else.
func parsePEMKey(key, usage string) (*parsedKey, error) {
	block, _ := pem.Decode([]byte(key))
	if block == nil {
		return nil, errors.New(decoderError)
	}
	switch usage {
	case "sign":
		switch block.Type {
		case "PRIVATE KEY":
			anyKey, err := x509.ParsePKCS8PrivateKey(block.Bytes)
			if err != nil {
				return nil, errors.New(decoderError)
			}
			return keyFromAny(anyKey)
		case "RSA PRIVATE KEY":
			k, err := x509.ParsePKCS1PrivateKey(block.Bytes)
			if err != nil {
				return nil, errors.New(decoderError)
			}
			return &parsedKey{rsa: k, kind: "rsa"}, nil
		case "EC PRIVATE KEY":
			k, err := x509.ParseECPrivateKey(block.Bytes)
			if err != nil {
				return nil, errors.New(decoderError)
			}
			return keyFromAny(k)
		default:
			return nil, errors.New(decoderError)
		}
	default:
		switch block.Type {
		case "PUBLIC KEY":
			anyKey, err := x509.ParsePKIXPublicKey(block.Bytes)
			if err != nil {
				return nil, errors.New(decoderError)
			}
			return pubKeyFromAny(anyKey)
		case "RSA PUBLIC KEY":
			k, err := x509.ParsePKCS1PublicKey(block.Bytes)
			if err != nil {
				return nil, errors.New(decoderError)
			}
			return &parsedKey{pub: k, kind: "rsa"}, nil
		case "CERTIFICATE":
			cert, err := x509.ParseCertificate(block.Bytes)
			if err != nil {
				return nil, errors.New(decoderError)
			}
			return pubKeyFromAny(cert.PublicKey)
		case "PRIVATE KEY", "RSA PRIVATE KEY":
			var anyKey any
			var err error
			if block.Type == "PRIVATE KEY" {
				anyKey, err = x509.ParsePKCS8PrivateKey(block.Bytes)
			} else {
				anyKey, err = x509.ParsePKCS1PrivateKey(block.Bytes)
			}
			if err != nil {
				return nil, errors.New(decoderError)
			}
			return keyFromAny(anyKey)
		default:
			return nil, errors.New(decoderError)
		}
	}
}

func keyFromAny(k any) (*parsedKey, error) {
	switch t := k.(type) {
	case *rsa.PrivateKey:
		return &parsedKey{rsa: t, kind: "rsa"}, nil
	case *ecdsa.PrivateKey:
		return &parsedKey{kind: "ec"}, nil
	case ed25519.PrivateKey:
		return &parsedKey{kind: "ed25519"}, nil
	default:
		return nil, errors.New(decoderError)
	}
}

func pubKeyFromAny(k any) (*parsedKey, error) {
	switch t := k.(type) {
	case *rsa.PublicKey:
		return &parsedKey{pub: t, kind: "rsa"}, nil
	case *ecdsa.PublicKey:
		return &parsedKey{kind: "ec"}, nil
	case ed25519.PublicKey:
		return &parsedKey{kind: "ed25519"}, nil
	default:
		return nil, errors.New(decoderError)
	}
}

// ComputeSignature signs the signing input with the key for the algorithm.
func ComputeSignature(algorithm, signingInput string, parsed *parsedKey, secret []byte) ([]byte, error) {
	if strings.HasPrefix(algorithm, "HS") {
		mac := hmac.New(hashFor(algorithm).New, secret)
		mac.Write([]byte(signingInput))
		return mac.Sum(nil), nil
	}
	if parsed == nil || parsed.kind != "rsa" {
		kind := "unknown"
		if parsed != nil {
			kind = parsed.kind
		}
		return nil, fmt.Errorf("%s needs an RSA key, got %s", algorithm, kind)
	}
	hash := hashFor(algorithm).New()
	hash.Write([]byte(signingInput))
	if parsed.rsa != nil {
		return rsa.SignPKCS1v15(rand.Reader, parsed.rsa, hashFor(algorithm), hash.Sum(nil))
	}
	return nil, fmt.Errorf("%s needs an RSA key, got %s", algorithm, "unknown")
}

// VerifyResult mirrors VerifyResult.
type VerifyResult struct {
	Valid          bool
	SignatureValid bool
	ClaimsValid    bool
	Algorithm      string
	Reasons        []string
	Payload        *jsval.Obj
}

// VerifyOptions mirrors VerifyOptions.
type VerifyOptions struct {
	Audience              *string
	Issuer                *string
	Now                   *float64
	ClockToleranceSeconds *float64
}

// VerifyJWT verifies a token's signature and claims.
func VerifyJWT(token, key, algorithm string, options VerifyOptions) (*VerifyResult, error) {
	d, err := DecodeJWT(token)
	if err != nil {
		return nil, err
	}
	var reasons []string
	alg, _ := d.Header.GetString("alg")
	if alg != algorithm {
		return &VerifyResult{
			Valid: false, SignatureValid: false, ClaimsValid: false, Algorithm: algorithm,
			Reasons: []string{fmt.Sprintf("header alg is %s but %s was required; refusing to verify with a different algorithm than expected", stringifyValue(alg), algorithm)},
			Payload: d.Payload,
		}, nil
	}
	parsed, secret, err := KeyObjectFor(algorithm, key, "verify")
	if err != nil {
		return nil, err
	}
	signatureValid := false
	if strings.HasPrefix(algorithm, "HS") {
		expected, err := ComputeSignature(algorithm, d.SigningInput, parsed, secret)
		if err != nil {
			return nil, err
		}
		signatureValid = len(expected) == len(d.Signature) && hmac.Equal(expected, d.Signature)
	} else {
		if parsed == nil || parsed.kind != "rsa" {
			reasons = append(reasons, fmt.Sprintf("%s needs an RSA key, got %s", algorithm, keyKindOrUnknown(parsed)))
		} else {
			var pub *rsa.PublicKey
			if parsed.pub != nil {
				pub = parsed.pub
			} else if parsed.rsa != nil {
				pub = &parsed.rsa.PublicKey
			}
			if pub != nil {
				hash := hashFor(algorithm).New()
				hash.Write([]byte(d.SigningInput))
				signatureValid = rsa.VerifyPKCS1v15(pub, hashFor(algorithm), hash.Sum(nil), d.Signature) == nil
			}
		}
	}
	if !signatureValid && len(reasons) == 0 {
		reasons = append(reasons, "signature does not match the supplied key")
	}

	now := jsNow(options.Now)
	tol := 0.0
	if options.ClockToleranceSeconds != nil {
		tol = *options.ClockToleranceSeconds
	}
	claimsValid := true
	exp := secondsOf(d.Payload, "exp")
	nbf := secondsOf(d.Payload, "nbf")
	if exp == nil {
		claimsValid = false
		reasons = append(reasons, "no exp claim")
	} else if *exp+tol <= now {
		claimsValid = false
		reasons = append(reasons, fmt.Sprintf("expired at %s", ISO(*exp)))
	}
	if nbf != nil && *nbf-tol > now {
		claimsValid = false
		reasons = append(reasons, fmt.Sprintf("not valid before %s", ISO(*nbf)))
	}
	if options.Audience != nil {
		aud, _ := d.Payload.Get("aud")
		var list []jsval.Value
		if arr, ok := aud.(*jsval.Arr); ok {
			for i := 0; i < arr.Len(); i++ {
				list = append(list, arr.Get(i))
			}
		} else if aud != nil {
			list = []jsval.Value{aud}
		}
		found := false
		for _, v := range list {
			if s, ok := v.(string); ok && s == *options.Audience {
				found = true
				break
			}
		}
		if !found {
			claimsValid = false
			reasons = append(reasons, fmt.Sprintf("aud %s does not include %s", stringifyValue(aud), jsval.Quote(*options.Audience)))
		}
	}
	if options.Issuer != nil {
		iss, _ := d.Payload.Get("iss")
		if s, ok := iss.(string); !ok || s != *options.Issuer {
			claimsValid = false
			reasons = append(reasons, fmt.Sprintf("iss %s is not %s", stringifyValue(iss), jsval.Quote(*options.Issuer)))
		}
	}
	return &VerifyResult{
		Valid:          signatureValid && claimsValid,
		SignatureValid: signatureValid,
		ClaimsValid:    claimsValid,
		Algorithm:      algorithm,
		Reasons:        reasons,
		Payload:        d.Payload,
	}, nil
}

func keyKindOrUnknown(p *parsedKey) string {
	if p == nil {
		return "unknown"
	}
	return p.kind
}

// SignOptions mirrors SignOptions.
type SignOptions struct {
	ExpiresInSeconds *float64
	Now              *float64
	Header           *jsval.Obj
}

// SignJWT signs a claims object into a compact token.
func SignJWT(payload *jsval.Obj, key, algorithm string, options SignOptions) (string, error) {
	now := jsNow(options.Now)
	claims := jsval.NewObj()
	claims.Set("iat", now)
	for _, e := range payload.Entries() {
		claims.Set(e.Key, e.Val)
	}
	if options.ExpiresInSeconds != nil {
		claims.Set("exp", now+*options.ExpiresInSeconds)
	}
	header := jsval.NewObj()
	if options.Header != nil {
		header.SetObj(options.Header)
	}
	header.Set("alg", algorithm)
	header.Set("typ", "JWT")
	headerJSON, err := jsval.Stringify(header, 0)
	if err != nil {
		return "", err
	}
	claimsJSON, err := jsval.Stringify(claims, 0)
	if err != nil {
		return "", err
	}
	signingInput := Base64URLEncode([]byte(headerJSON)) + "." + Base64URLEncode([]byte(claimsJSON))
	parsed, secret, err := KeyObjectFor(algorithm, key, "sign")
	if err != nil {
		return "", err
	}
	sig, err := ComputeSignature(algorithm, signingInput, parsed, secret)
	if err != nil {
		return "", err
	}
	return signingInput + "." + Base64URLEncode(sig), nil
}

// --- helpers ---

// jsNow returns the option's now or the wall clock in Unix seconds.
func jsNow(opt *float64) float64 {
	if opt != nil {
		return *opt
	}
	return float64(nowSeconds())
}

func nowSeconds() int64 { return time.Now().Unix() }

// secondsOf extracts a finite number claim.
func secondsOf(o *jsval.Obj, key string) *float64 {
	v, ok := o.Get(key)
	if !ok {
		return nil
	}
	f, isNum := v.(float64)
	if !isNum || math.IsNaN(f) || math.IsInf(f, 0) {
		return nil
	}
	return &f
}

func containsString(list []string, s string) bool {
	for _, v := range list {
		if v == s {
			return true
		}
	}
	return false
}

// registeredJWS matches /^(ES(256|384|512)|PS(256|384|512)|EdDSA)$/.
func registeredJWS(alg string) bool {
	switch alg {
	case "ES256", "ES384", "ES512", "PS256", "PS384", "PS512", "EdDSA":
		return true
	}
	return false
}

// containsAnyOf reports whether s contains any of the characters in chars.
func containsAnyOf(s, chars string) bool {
	for _, c := range s {
		if strings.ContainsRune(chars, c) {
			return true
		}
	}
	return false
}

// jsToString is String(value) for the typ check.
func jsToString(v jsval.Value) string {
	switch t := v.(type) {
	case nil:
		return "null"
	case string:
		return t
	case bool:
		if t {
			return "true"
		}
		return "false"
	case float64:
		return jsNumber(t)
	default:
		b, err := jsval.Stringify(v, 0)
		if err != nil {
			return ""
		}
		return b
	}
}

// stringifyValue is JSON.stringify for a value in a message, with null for
// undefined and JS number rendering.
func stringifyValue(v jsval.Value) string {
	if v == nil {
		return "null"
	}
	s, err := jsval.Stringify(v, 0)
	if err != nil {
		return "null"
	}
	return s
}

// jsNumber renders a number the way String(number) does.
func jsNumber(f float64) string {
	return jsval.NumberToString(f)
}
