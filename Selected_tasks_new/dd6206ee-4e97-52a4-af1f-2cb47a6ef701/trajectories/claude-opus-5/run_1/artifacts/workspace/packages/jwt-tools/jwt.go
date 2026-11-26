// Package jwttools decodes, analyses, verifies and signs JSON Web Tokens with the Go
// standard library only. Keys stay in process memory for the duration of a call.
package jwttools

import (
	"crypto"
	"crypto/hmac"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/sha512"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"fmt"
	"hash"
	"math"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/basitalisandhu/dev-mcp-servers/internal/jsval"
)

// Algorithm groups the signature algorithms the tools accept.
var (
	HMACAlgorithms = []string{"HS256", "HS384", "HS512"}
	RSAAlgorithms  = []string{"RS256", "RS384", "RS512"}
	Algorithms     = append(append([]string{}, HMACAlgorithms...), RSAAlgorithms...)
)

var hashOf = map[string]crypto.Hash{
	"HS256": crypto.SHA256, "HS384": crypto.SHA384, "HS512": crypto.SHA512,
	"RS256": crypto.SHA256, "RS384": crypto.SHA384, "RS512": crypto.SHA512,
}

func newHash(algorithm string) hash.Hash {
	switch hashOf[algorithm] {
	case crypto.SHA384:
		return sha512.New384()
	case crypto.SHA512:
		return sha512.New()
	default:
		return sha256.New()
	}
}

func digest(algorithm string, data []byte) []byte {
	h := newHash(algorithm)
	h.Write(data)
	return h.Sum(nil)
}

// Decoded is a token split into its parts.
type Decoded struct {
	Header           jsval.Value
	Payload          jsval.Value
	SignaturePresent bool
	SignatureBytes   int
	SigningInput     string
	Signature        []byte
}

// Finding is one risk the analyser reports.
type Finding struct {
	Code     string
	Severity string
	Message  string
}

var (
	bearerPrefix    = regexp.MustCompile(`(?i)^Bearer\s+`)
	base64urlOnly   = regexp.MustCompile(`^[A-Za-z0-9_-]*$`)
	esPsEdDSA       = regexp.MustCompile(`^(ES(256|384|512)|PS(256|384|512)|EdDSA)$`)
	suspiciousKid   = regexp.MustCompile(`[/\\'"` + "`" + `;]`)
	sensitiveClaim  = regexp.MustCompile(`(?i)(password|passwd|secret|ssn|social.?security|credit.?card|card.?number|cvv|private.?key|api.?key)`)
	hsAlgorithmName = regexp.MustCompile(`^HS`)
)

// Base64URLDecode decodes base64url text the way Buffer.from(text, "base64") does:
// a trailing group of one character is dropped rather than rejected.
func Base64URLDecode(s string) []byte {
	replaced := strings.NewReplacer("-", "+", "_", "/").Replace(s)
	usable := len(replaced) - len(replaced)%4
	if len(replaced)%4 != 1 {
		usable = len(replaced)
	}
	trimmed := replaced[:usable]
	if pad := len(trimmed) % 4; pad != 0 {
		trimmed += strings.Repeat("=", 4-pad)
	}
	out, err := base64.StdEncoding.DecodeString(trimmed)
	if err != nil {
		// Buffer.from stops at the first character it cannot use.
		out = out[:0]
		for i := 0; i+4 <= len(trimmed); i += 4 {
			chunk, chunkErr := base64.StdEncoding.DecodeString(trimmed[i : i+4])
			if chunkErr != nil {
				break
			}
			out = append(out, chunk...)
		}
	}
	return out
}

// Base64URLEncode encodes bytes as unpadded base64url.
func Base64URLEncode(b []byte) string {
	return base64.RawURLEncoding.EncodeToString(b)
}

// DecodeJwt splits a compact JWS token and parses its header and payload.
func DecodeJwt(token string) (*Decoded, error) {
	trimmed := bearerPrefix.ReplaceAllString(strings.TrimSpace(token), "")
	parts := strings.Split(trimmed, ".")
	if len(parts) != 3 {
		return nil, fmt.Errorf("a JWS compact token has three dot-separated parts; this one has %d", len(parts))
	}
	h, p, s := parts[0], parts[1], parts[2]
	if !base64urlOnly.MatchString(h) || !base64urlOnly.MatchString(p) || !base64urlOnly.MatchString(s) {
		return nil, fmt.Errorf("token parts must be base64url (letters, digits, - and _)")
	}
	header, err := jsval.Parse(string(Base64URLDecode(h)))
	if err != nil {
		return nil, fmt.Errorf("header is not base64url-encoded JSON")
	}
	payload, err := jsval.Parse(string(Base64URLDecode(p)))
	if err != nil {
		return nil, fmt.Errorf("payload is not base64url-encoded JSON (encrypted JWE tokens cannot be decoded here)")
	}
	if !header.IsObject() {
		return nil, fmt.Errorf("header is not a JSON object")
	}
	if !payload.IsObject() {
		return nil, fmt.Errorf("payload is not a JSON object")
	}
	signature := Base64URLDecode(s)
	return &Decoded{
		Header:           header,
		Payload:          payload,
		SignaturePresent: len(s) > 0,
		SignatureBytes:   len(signature),
		SigningInput:     h + "." + p,
		Signature:        signature,
	}, nil
}

func asSeconds(v jsval.Value) (float64, bool) {
	if v.IsNumber() && !math.IsNaN(v.Num()) && !math.IsInf(v.Num(), 0) {
		return v.Num(), true
	}
	return 0, false
}

// ISO renders Unix seconds the way new Date(seconds * 1000).toISOString() does.
func ISO(seconds float64) string {
	ms := int64(math.Trunc(seconds * 1000))
	t := time.UnixMilli(ms).UTC()
	return fmt.Sprintf("%04d-%02d-%02dT%02d:%02d:%02d.%03dZ",
		t.Year(), int(t.Month()), t.Day(), t.Hour(), t.Minute(), t.Second(), t.Nanosecond()/1e6)
}

// toFixed formats a float with the requested number of decimals, rounding halves away
// from zero as Number.prototype.toFixed does.
func toFixed(f float64, decimals int) string {
	if math.IsNaN(f) || math.IsInf(f, 0) {
		return jsval.NumberString(f)
	}
	sign := ""
	if f < 0 {
		sign = "-"
		f = -f
	}
	exact := strconv.FormatFloat(f, 'f', 25, 64)
	dot := strings.IndexByte(exact, '.')
	digits := []byte(exact[:dot] + exact[dot+1:])
	cut := dot + decimals
	roundUp := cut < len(digits) && digits[cut] >= '5'
	kept := append([]byte{}, digits[:cut]...)
	if roundUp {
		i := len(kept) - 1
		for ; i >= 0; i-- {
			if kept[i] == '9' {
				kept[i] = '0'
				continue
			}
			kept[i]++
			break
		}
		if i < 0 {
			kept = append([]byte{'1'}, kept...)
			dot++
		}
	}
	intPart := strings.TrimLeft(string(kept[:dot]), "0")
	if intPart == "" {
		intPart = "0"
	}
	if decimals == 0 {
		return sign + intPart
	}
	return sign + intPart + "." + string(kept[dot:])
}

func humanDuration(seconds float64) string {
	abs := math.Abs(seconds)
	switch {
	case abs < 60:
		return fmt.Sprintf("%s s", jsval.NumberString(math.Floor(abs+0.5)))
	case abs < 3600:
		return fmt.Sprintf("%s min", jsval.NumberString(math.Floor(abs/60+0.5)))
	case abs < 86400:
		return fmt.Sprintf("%s h", toFixed(abs/3600, 1))
	default:
		return fmt.Sprintf("%s days", toFixed(abs/86400, 1))
	}
}

// AnalysisOptions are the thresholds decode_jwt applies.
type AnalysisOptions struct {
	Now         float64
	HasNow      bool
	MaxTTLHours float64
	HasMaxTTL   bool
}

// AnalyseJwt lists the risks of a decoded token and the timestamps it carries.
func AnalyseJwt(d *Decoded, options AnalysisOptions) ([]Finding, []jsval.Pair) {
	now := float64(time.Now().UnixMilli() / 1000)
	if options.HasNow {
		now = options.Now
	}
	maxTTLHours := 24.0
	if options.HasMaxTTL {
		maxTTLHours = options.MaxTTLHours
	}
	maxTTL := maxTTLHours * 3600
	findings := []Finding{}
	times := []jsval.Pair{}
	alg := ""
	hasAlg := false
	if d.Header.Get("alg").IsString() {
		alg = d.Header.Get("alg").Str()
		hasAlg = true
	}

	findings = append(findings, Finding{"not-verified", "info", "Decoded only. The signature was not checked; nothing in the payload can be trusted until verify_jwt succeeds with the expected key and algorithm."})

	switch {
	case !hasAlg:
		findings = append(findings, Finding{"alg-missing", "high", "Header has no alg. Libraries may reject it or fall back to an unsafe default."})
	case strings.ToLower(alg) == "none":
		findings = append(findings, Finding{"alg-none", "critical", "alg is none: the token is unsigned. Any verifier that accepts none accepts forged tokens."})
	case !containsString(Algorithms, alg) && !esPsEdDSA.MatchString(alg):
		findings = append(findings, Finding{"alg-unknown", "medium", fmt.Sprintf("alg %s is not a registered JWS algorithm.", jsval.Quote(alg))})
	}
	if hasAlg && hsAlgorithmName.MatchString(alg) {
		findings = append(findings, Finding{"alg-symmetric", "info", fmt.Sprintf("%s is symmetric: every party that can verify the token can also mint one.", alg)})
	}
	if !d.SignaturePresent {
		severity := "critical"
		if hasAlg && strings.ToLower(alg) == "none" {
			severity = "info"
		}
		findings = append(findings, Finding{"signature-empty", severity, "The signature part is empty."})
	}

	if !d.Header.Get("jku").IsUndefined() || !d.Header.Get("x5u").IsUndefined() {
		findings = append(findings, Finding{"header-key-url", "high", "Header carries jku or x5u, a URL the verifier may fetch keys from. Verifiers must pin allowed key URLs or ignore these fields."})
	}
	if !d.Header.Get("jwk").IsUndefined() {
		findings = append(findings, Finding{"header-embedded-jwk", "high", "Header embeds a jwk. A verifier that trusts it accepts a key chosen by the token's author."})
	}
	if kid := d.Header.Get("kid"); !kid.IsUndefined() && kid.IsString() && suspiciousKid.MatchString(kid.Str()) {
		findings = append(findings, Finding{"kid-suspicious", "medium", "kid contains path or quote characters; verifiers that use kid in file paths or SQL are at risk."})
	}
	if typ := d.Header.Get("typ"); !typ.IsUndefined() && strings.ToUpper(stringOf(typ)) != "JWT" && !strings.Contains(stringOf(typ), "+") {
		findings = append(findings, Finding{"typ-unusual", "info", fmt.Sprintf("typ is %s rather than JWT.", stringifyValue(typ))})
	}

	exp, hasExp := asSeconds(d.Payload.Get("exp"))
	iat, hasIat := asSeconds(d.Payload.Get("iat"))
	nbf, hasNbf := asSeconds(d.Payload.Get("nbf"))
	for _, entry := range []struct {
		name  string
		value float64
		ok    bool
	}{{"exp", exp, hasExp}, {"iat", iat, hasIat}, {"nbf", nbf, hasNbf}} {
		switch {
		case entry.ok && entry.value > 1e11:
			findings = append(findings, Finding{entry.name + "-milliseconds", "medium",
				fmt.Sprintf("%s=%s looks like milliseconds; JWT timestamps are seconds since the epoch.", entry.name, jsval.NumberString(entry.value))})
		case entry.ok:
			times = append(times, jsval.P(entry.name, jsval.S(ISO(entry.value))))
		}
	}
	switch {
	case !hasExp:
		findings = append(findings, Finding{"exp-missing", "high", "No exp claim: the token never expires."})
	case exp <= 1e11:
		if exp <= now {
			findings = append(findings, Finding{"expired", "high", fmt.Sprintf("Expired %s ago (exp %s).", humanDuration(now-exp), ISO(exp))})
		}
		start, hasStart := iat, hasIat
		if !hasStart {
			start, hasStart = nbf, hasNbf
		}
		if hasStart && start <= 1e11 {
			ttl := exp - start
			if ttl > maxTTL {
				severity := "medium"
				if ttl > 365*86400 {
					severity = "high"
				}
				findings = append(findings, Finding{"long-ttl", severity,
					fmt.Sprintf("Lifetime is %s (iat/nbf to exp), above the %s h threshold. Long-lived bearer tokens widen the window after a leak.",
						humanDuration(ttl), jsval.NumberString(maxTTLHours))})
			}
		} else if exp-now > maxTTL {
			findings = append(findings, Finding{"long-ttl", "medium",
				fmt.Sprintf("Expires in %s, above the %s h threshold, and there is no iat to measure the full lifetime.",
					humanDuration(exp-now), jsval.NumberString(maxTTLHours))})
		}
	}
	if hasNbf && nbf <= 1e11 && nbf > now+300 {
		findings = append(findings, Finding{"not-yet-valid", "medium", fmt.Sprintf("nbf is %s in the future (%s).", humanDuration(nbf-now), ISO(nbf))})
	}
	if hasIat && iat <= 1e11 && iat > now+300 {
		findings = append(findings, Finding{"iat-future", "medium", fmt.Sprintf("iat is %s in the future; clocks disagree or the token is forged.", humanDuration(iat-now))})
	}
	if !hasIat {
		findings = append(findings, Finding{"iat-missing", "low", "No iat claim, so the token's age cannot be measured."})
	}
	if d.Payload.Get("aud").IsUndefined() {
		findings = append(findings, Finding{"aud-missing", "medium", "No aud claim: the token can be replayed against any service that shares the key."})
	}
	if d.Payload.Get("iss").IsUndefined() {
		findings = append(findings, Finding{"iss-missing", "medium", "No iss claim: verifiers cannot pin the issuer."})
	}
	if d.Payload.Get("sub").IsUndefined() {
		findings = append(findings, Finding{"sub-missing", "low", "No sub claim."})
	}
	if d.Payload.Get("jti").IsUndefined() {
		findings = append(findings, Finding{"jti-missing", "info", "No jti claim, so individual tokens cannot be revoked or deduplicated."})
	}
	sensitive := []string{}
	for _, key := range d.Payload.Keys() {
		if sensitiveClaim.MatchString(key) {
			sensitive = append(sensitive, key)
		}
	}
	if len(sensitive) > 0 {
		findings = append(findings, Finding{"sensitive-claims", "high",
			fmt.Sprintf("Payload contains %s. JWS payloads are only base64url-encoded, not encrypted; anyone holding the token can read them.", strings.Join(sensitive, ", "))})
	}
	return findings, times
}

// key is a parsed signing or verification key.
type key struct {
	secret  []byte
	public  *rsa.PublicKey
	private *rsa.PrivateKey
	kind    string
}

// KeyFor parses the supplied key material for an algorithm and usage.
func KeyFor(algorithm, material, usage string) (*key, error) {
	if strings.HasPrefix(algorithm, "HS") {
		if len(material) == 0 {
			return nil, fmt.Errorf("an HMAC key must not be empty")
		}
		return &key{secret: []byte(material), kind: "hmac"}, nil
	}
	parsed, err := parsePEM(material, usage)
	if err != nil {
		label := "public (or private)"
		if usage == "sign" {
			label = "private"
		}
		return nil, fmt.Errorf("key is not a PEM %s key: %s", label, err)
	}
	return parsed, nil
}

func parsePEM(material, usage string) (*key, error) {
	block, _ := pem.Decode([]byte(material))
	if block == nil {
		return nil, fmt.Errorf("no PEM block found")
	}
	switch block.Type {
	case "PRIVATE KEY":
		parsed, err := x509.ParsePKCS8PrivateKey(block.Bytes)
		if err != nil {
			return nil, err
		}
		return fromPrivate(parsed, usage)
	case "RSA PRIVATE KEY":
		parsed, err := x509.ParsePKCS1PrivateKey(block.Bytes)
		if err != nil {
			return nil, err
		}
		return fromPrivate(parsed, usage)
	case "PUBLIC KEY":
		if usage == "sign" {
			return nil, fmt.Errorf("a public key cannot sign")
		}
		parsed, err := x509.ParsePKIXPublicKey(block.Bytes)
		if err != nil {
			return nil, err
		}
		return fromPublic(parsed)
	case "RSA PUBLIC KEY":
		if usage == "sign" {
			return nil, fmt.Errorf("a public key cannot sign")
		}
		parsed, err := x509.ParsePKCS1PublicKey(block.Bytes)
		if err != nil {
			return nil, err
		}
		return &key{public: parsed, kind: "rsa"}, nil
	case "CERTIFICATE":
		if usage == "sign" {
			return nil, fmt.Errorf("a certificate cannot sign")
		}
		cert, err := x509.ParseCertificate(block.Bytes)
		if err != nil {
			return nil, err
		}
		return fromPublic(cert.PublicKey)
	default:
		return nil, fmt.Errorf("unsupported PEM block %q", block.Type)
	}
}

func fromPrivate(parsed any, usage string) (*key, error) {
	private, ok := parsed.(*rsa.PrivateKey)
	if !ok {
		return &key{kind: keyKindOf(parsed)}, nil
	}
	if usage == "sign" {
		return &key{private: private, kind: "rsa"}, nil
	}
	return &key{public: &private.PublicKey, private: private, kind: "rsa"}, nil
}

func fromPublic(parsed any) (*key, error) {
	public, ok := parsed.(*rsa.PublicKey)
	if !ok {
		return &key{kind: keyKindOf(parsed)}, nil
	}
	return &key{public: public, kind: "rsa"}, nil
}

// keyKindOf names a key type the way KeyObject.asymmetricKeyType does.
func keyKindOf(parsed any) string {
	switch parsed.(type) {
	case *rsa.PrivateKey, *rsa.PublicKey:
		return "rsa"
	default:
		return fmt.Sprintf("%T", parsed)
	}
}

// ComputeSignature signs the signing input with the key.
func ComputeSignature(algorithm, signingInput string, k *key) ([]byte, error) {
	if strings.HasPrefix(algorithm, "HS") {
		mac := hmac.New(func() hash.Hash { return newHash(algorithm) }, k.secret)
		mac.Write([]byte(signingInput))
		return mac.Sum(nil), nil
	}
	if k.kind != "rsa" || k.private == nil {
		return nil, fmt.Errorf("%s needs an RSA key, got %s", algorithm, k.kind)
	}
	return rsa.SignPKCS1v15(rand.Reader, k.private, hashOf[algorithm], digest(algorithm, []byte(signingInput)))
}

// VerifyOptions are the claim checks verify_jwt applies.
type VerifyOptions struct {
	Audience       string
	HasAudience    bool
	Issuer         string
	HasIssuer      bool
	Now            float64
	HasNow         bool
	ClockTolerance float64
}

// VerifyResult is the outcome of verify_jwt.
type VerifyResult struct {
	Valid          bool
	SignatureValid bool
	ClaimsValid    bool
	Algorithm      string
	Reasons        []string
	Payload        jsval.Value
}

// VerifyJwt checks a token's signature with the supplied key and then its claims.
func VerifyJwt(token, material, algorithm string, options VerifyOptions) (*VerifyResult, error) {
	d, err := DecodeJwt(token)
	if err != nil {
		return nil, err
	}
	reasons := []string{}
	alg := d.Header.Get("alg")
	if !alg.IsString() || alg.Str() != algorithm {
		return &VerifyResult{
			Valid: false, SignatureValid: false, ClaimsValid: false, Algorithm: algorithm,
			Reasons: []string{fmt.Sprintf("header alg is %s but %s was required; refusing to verify with a different algorithm than expected",
				stringifyValue(alg), algorithm)},
			Payload: d.Payload,
		}, nil
	}
	k, err := KeyFor(algorithm, material, "verify")
	if err != nil {
		return nil, err
	}
	signatureValid := false
	if strings.HasPrefix(algorithm, "HS") {
		expected, sigErr := ComputeSignature(algorithm, d.SigningInput, k)
		if sigErr != nil {
			return nil, sigErr
		}
		signatureValid = len(expected) == len(d.Signature) && hmac.Equal(expected, d.Signature)
	} else if k.kind != "rsa" || k.public == nil {
		reasons = append(reasons, fmt.Sprintf("%s needs an RSA key, got %s", algorithm, k.kind))
	} else {
		signatureValid = rsa.VerifyPKCS1v15(k.public, hashOf[algorithm], digest(algorithm, []byte(d.SigningInput)), d.Signature) == nil
	}
	if !signatureValid && len(reasons) == 0 {
		reasons = append(reasons, "signature does not match the supplied key")
	}

	now := float64(time.Now().UnixMilli() / 1000)
	if options.HasNow {
		now = options.Now
	}
	tol := options.ClockTolerance
	claimsValid := true
	exp, hasExp := asSeconds(d.Payload.Get("exp"))
	nbf, hasNbf := asSeconds(d.Payload.Get("nbf"))
	switch {
	case !hasExp:
		claimsValid = false
		reasons = append(reasons, "no exp claim")
	case exp+tol <= now:
		claimsValid = false
		reasons = append(reasons, fmt.Sprintf("expired at %s", ISO(exp)))
	}
	if hasNbf && nbf-tol > now {
		claimsValid = false
		reasons = append(reasons, fmt.Sprintf("not valid before %s", ISO(nbf)))
	}
	if options.HasAudience {
		aud := d.Payload.Get("aud")
		list := []jsval.Value{}
		switch {
		case aud.IsArray():
			list = aud.Items()
		case !aud.IsUndefined():
			list = []jsval.Value{aud}
		}
		found := false
		for _, item := range list {
			if item.IsString() && item.Str() == options.Audience {
				found = true
				break
			}
		}
		if !found {
			claimsValid = false
			reasons = append(reasons, fmt.Sprintf("aud %s does not include %s", stringifyValue(nullish(aud)), jsval.Quote(options.Audience)))
		}
	}
	if options.HasIssuer {
		iss := d.Payload.Get("iss")
		if !iss.IsString() || iss.Str() != options.Issuer {
			claimsValid = false
			reasons = append(reasons, fmt.Sprintf("iss %s is not %s", stringifyValue(nullish(iss)), jsval.Quote(options.Issuer)))
		}
	}
	return &VerifyResult{
		Valid: signatureValid && claimsValid, SignatureValid: signatureValid, ClaimsValid: claimsValid,
		Algorithm: algorithm, Reasons: reasons, Payload: d.Payload,
	}, nil
}

// SignOptions configure SignJwt.
type SignOptions struct {
	ExpiresInSeconds    float64
	HasExpiresInSeconds bool
	Now                 float64
	HasNow              bool
}

// SignJwt mints a token for test fixtures.
func SignJwt(payload jsval.Value, material, algorithm string, options SignOptions) (string, error) {
	now := math.Floor(float64(time.Now().UnixMilli()) / 1000)
	if options.HasNow {
		now = options.Now
	}
	claims := jsval.NewObj()
	claims.Set("iat", jsval.N(now))
	for _, k := range payload.Keys() {
		claims.Set(k, payload.Get(k))
	}
	if options.HasExpiresInSeconds {
		claims.Set("exp", jsval.N(now+options.ExpiresInSeconds))
	}
	header := jsval.O(
		jsval.P("alg", jsval.S(algorithm)),
		jsval.P("typ", jsval.S("JWT")),
	)
	signingInput := Base64URLEncode([]byte(header.Stringify(0))) + "." + Base64URLEncode([]byte(claims.Value().Stringify(0)))
	k, err := KeyFor(algorithm, material, "sign")
	if err != nil {
		return "", err
	}
	signature, err := ComputeSignature(algorithm, signingInput, k)
	if err != nil {
		return "", err
	}
	return signingInput + "." + Base64URLEncode(signature), nil
}

func containsString(list []string, value string) bool {
	for _, item := range list {
		if item == value {
			return true
		}
	}
	return false
}

func stringOf(v jsval.Value) string {
	switch v.Kind() {
	case jsval.String:
		return v.Str()
	case jsval.Number:
		return jsval.NumberString(v.Num())
	case jsval.Bool:
		if v.Bool() {
			return "true"
		}
		return "false"
	case jsval.Null:
		return "null"
	case jsval.Undefined:
		return "undefined"
	case jsval.Array:
		parts := make([]string, 0, len(v.Items()))
		for _, item := range v.Items() {
			if item.IsNull() || item.IsUndefined() {
				parts = append(parts, "")
				continue
			}
			parts = append(parts, stringOf(item))
		}
		return strings.Join(parts, ",")
	default:
		return "[object Object]"
	}
}

func stringifyValue(v jsval.Value) string {
	if v.IsUndefined() {
		return "undefined"
	}
	return v.Stringify(0)
}

func nullish(v jsval.Value) jsval.Value {
	if v.IsUndefined() || v.IsNull() {
		return jsval.NullValue()
	}
	return v
}
