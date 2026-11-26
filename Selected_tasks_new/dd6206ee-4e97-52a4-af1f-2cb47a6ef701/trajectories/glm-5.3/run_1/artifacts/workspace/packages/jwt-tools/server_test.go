package jwttools_test

import (
	"strings"
	"testing"

	"github.com/basitalisandhu/dev-mcp-servers/internal/jsval"
	"github.com/basitalisandhu/dev-mcp-servers/internal/mcptest"
	"github.com/basitalisandhu/dev-mcp-servers/packages/jwt-tools"
)

const now = 1700000000
const secret = "test-secret-with-enough-length"

// The RSA key pair the upstream test generates at run time; the same PEMs are
// embedded so the ported test needs no key generation.
const testPublicKey = `-----BEGIN PUBLIC KEY-----
MIIBIjANBgkqhkiG9w0BAQEFAAOCAQ8AMIIBCgKCAQEA1OSeFd3RHRonMVPeNwc3
1XObmGLys5707mTx6Yg54vh+kG7WTc+xsgEkrXrmWXrzuLtXUWoxjYct9srwVMfk
mCd5tXIBnBX5yX5PZzTU2h1AmnMQz5k7vC2vD+9LpiQrP0QH0LX3/g+MOMAaeyy8
TX8ieQwFs9X7nfGJKRxc8LExsb9LUkvCRVu1N5ZycHxwGcGF98tzNOhlSUXfgf7s
O2N2j7pE6wBMWzce9mAzLYh2aBl9PD5QBwru1WNtNtHlEU5kw1sMauRCW0BQuTOC
C+dNX0LA9CtM7mrTti+ZXH+Al83Clzwh7NXVNM2tuf9xrsZL110BG0uaIjUWVG5H
twIDAQAB
-----END PUBLIC KEY-----
`

const testPrivateKey = `-----BEGIN PRIVATE KEY-----
MIIEwAIBADANBgkqhkiG9w0BAQEFAASCBKowggSmAgEAAoIBAQDU5J4V3dEdGicx
U943BzfVc5uYYvKznvTuZPHpiDni+H6QbtZNz7GyASSteuZZevO4u1dRajGNhy32
yvBUx+SYJ3m1cgGcFfnJfk9nNNTaHUCacxDPmTu8La8P70umJCs/RAfQtff+D4w4
wBp7LLxNfyJ5DAWz1fud8YkpHFzwsTGxv0tSS8JFW7U3lnJwfHAZwYX3y3M06GVJ
Rd+B/uw7Y3aPukTrAExbNx72YDMtiHZoGX08PlAHCu7VY2020eURTmTDWwxq5EJb
QFC5M4IL501fQsD0K0zuatO2L5lcf4CXzcKXPCHs1dU0za25/3GuxkvXXQEbS5oi
NRZUbke3AgMBAAECggEBAJWTDlK0pwA4aMLqdtzYsGzCrdYx5u02SEXaHHEEag9C
ocGebej7fJBg50EPcRn7HZNz5FRqNOiHyk5zpMkcLEqOqZ9Gu0TL19SubuFHKCka
llItd+kzctmyiyW57b+L9+qaRJdp0hPpHo6cwb463w3fvfun67W/KOp+UezVZaMg
wj4cuhuTG59nzmUKvvp5A8QvEdE6I4r0YF9dMoyEtYskFjtHIqD3SdxVko8d9VJ5
G+DEcs0VNBorlOR5W7zhprD06NJuXSegd2CioaGryaB0Q8c4AR1eh9fPzkpnM+RR
GOfOSiqSTRihcakD2l1wSeJEhvB3FIkaXMLFhhszt3ECgYEA/y8TTrpZmM+GSB27
OZ3s936QX6pjqhKoLeWdjwRo9i+6JiJeWz6AKhrKuALNsY7V32tkRNblBSuIq4UB
g8stnNnjcTuPybn2esPJJEn13n4tAy8/bH2Ord0uwMpylVk6RXGxS77LU9AaVbqa
1Gdj3hXFfFTWPSM69wOlLaASrh8CgYEA1ZLq7BLh7/r+WlInZAxupRVV7uASlsL9
c+XWJlOodrX1nrwRGGoRM1Psu8oy+F/XiFZ61XqakwV0HOr4gLY6w/OXOC+ufEM/
ZEEpOVe4eCtZF6sw7H+7V/BtqTeZSXIqdDQv/Ya8sqzT511j+++tz5LOqnFf2NhO
38Uv50b1g2kCgYEAkgXgKIbeSmFGV/Ibdub1+NIFz5hzG5k9f7YLKRG+9lFtVfEI
yXHEaVOXeSCxj89Kd2S+pd3Kg+DbfjrIGSCk40KTsfIBX8/4SVvLt+ZSuZS+MTpS
MsTOZpNQ86VlWC0M+TwL1mpBc557017Kxoy7SxRuQ61QQv/r9/mwBaG5zsUCgYEA
hRgGcFGgHVYz9gNmatHYjeYK5E8dJnijS/t6Be5yeHASffZDTQykZXEygSCTvPa1
MVB7QdgixeZLIs5HSKbHXl/J6AjG2sdplMeKsiJ5YeHZpodXeLps/HNnU2HDk+Ki
lEIFeh/iLhLIB1HKwjDuBwI86ji2+0JpfMe8f4tX6qkCgYEAqi19W9S6jzTSn+ws
zbtMes9O9nRbPxn18DaKrU7MUhHWJv6eSjxtyFX77U07Ow2qNXEcIy/nVT18MxTW
JFyG/I09PAcLm0Mk/Mco2O3c0/QLVGTZB9fmxX89RSAZQh+o0OeVsvDmMzhM80GZ
GlXGvQyRtoFIsQPugoW6T9D8Lxg=
-----END PRIVATE KEY-----
`

// claims builds a claims object from JSON text, as the upstream test's object
// literals do.
func claims(t *testing.T, json string) *jsval.Obj {
	t.Helper()
	v, perr := jsval.Parse(json)
	if perr != nil {
		t.Fatalf("parse claims %q: %v", json, perr)
	}
	o, ok := v.(*jsval.Obj)
	if !ok {
		t.Fatalf("claims %q: not a JSON object", json)
	}
	return o
}

func floatPtr(f int) *float64 {
	v := float64(f)
	return &v
}

// connected starts a server the way the upstream test does.
func connected(t *testing.T) (*mcptest.Conn, func()) {
	t.Helper()
	c := mcptest.New(t, jwttools.NewServer())
	c.Initialize()
	return c, func() { c.Close() }
}

// resultOf decodes the JSON text of a successful call.
func resultOf(t *testing.T, r mcptest.CallResult) map[string]any {
	t.Helper()
	if r.IsError {
		t.Fatalf("callTool failed: %s", r.Text)
	}
	if r.JSON == nil {
		t.Fatalf("callTool: no JSON result in %q", r.Text)
	}
	return r.JSON
}

// codesOf lists the finding codes of a decode result.
func codesOf(r map[string]any) []string {
	list, _ := r["findings"].([]any)
	out := make([]string, 0, len(list))
	for _, f := range list {
		if m, ok := f.(map[string]any); ok {
			if c, ok := m["code"].(string); ok {
				out = append(out, c)
			}
		}
	}
	return out
}

func contains(list []string, want string) bool {
	for _, v := range list {
		if v == want {
			return true
		}
	}
	return false
}

func sorted(list []string) []string {
	out := append([]string{}, list...)
	for i := 1; i < len(out); i++ {
		for j := i; j > 0 && out[j] < out[j-1]; j-- {
			out[j], out[j-1] = out[j-1], out[j]
		}
	}
	return out
}

// TestListsTheThreeTools ports "lists the three tools".
func TestListsTheThreeTools(t *testing.T) {
	c, closeConn := connected(t)
	defer closeConn()
	tools := c.ListTools()
	names := make([]string, 0, len(tools))
	for _, tool := range tools {
		names = append(names, tool.Name)
	}
	if got, want := strings.Join(sorted(names), ","), "decode_jwt,sign_test_jwt,verify_jwt"; got != want {
		t.Fatalf("listTools: names = %v, want sorted [%s]", names, want)
	}
	annotations := c.ListToolAnnotations(t)
	if len(annotations) != len(names) {
		t.Fatalf("listTools: annotations for %d tools, want %d", len(annotations), len(names))
	}
	info := c.ServerInfo()
	if name, _ := info["name"].(string); name != jwttools.ServerName {
		t.Fatalf("getServerVersion: serverInfo.name = %q, want %q", name, jwttools.ServerName)
	}
}

// TestDecodeJwtNeverVerifiesAndFlagsTheDocumentedProblems ports
// "decode_jwt never verifies and flags the documented problems".
func TestDecodeJwtNeverVerifiesAndFlagsTheDocumentedProblems(t *testing.T) {
	c, closeConn := connected(t)
	defer closeConn()

	good, err := jwttools.SignJWT(claims(t, `{"sub":"u1","aud":"api","iss":"https://issuer.example","jti":"1","exp":1700000600}`),
		secret, "HS256", jwttools.SignOptions{Now: floatPtr(now)})
	if err != nil {
		t.Fatalf("signJwt: %v", err)
	}
	r := resultOf(t, c.CallTool("decode_jwt", map[string]any{"token": "Bearer " + good, "now": float64(now)}))
	if r["verified"] != false {
		t.Fatalf("decode_jwt: verified = %v, want false", r["verified"])
	}
	header, _ := r["header"].(map[string]any)
	if header["alg"] != "HS256" {
		t.Fatalf("decode_jwt: header.alg = %v, want HS256", header["alg"])
	}
	payload, _ := r["payload"].(map[string]any)
	if payload["sub"] != "u1" {
		t.Fatalf("decode_jwt: payload.sub = %v, want u1", payload["sub"])
	}
	times, _ := r["times"].(map[string]any)
	if times["exp"] != "2023-11-14T22:23:20.000Z" {
		t.Fatalf("decode_jwt: times.exp = %v, want 2023-11-14T22:23:20.000Z", times["exp"])
	}
	if got, want := strings.Join(codesOf(r), ","), "not-verified,alg-symmetric"; got != want {
		t.Fatalf("decode_jwt: findings = %v, want [%s]", codesOf(r), want)
	}

	noneToken := jwttools.Base64URLEncode([]byte(`{"alg":"none"}`)) + "." +
		jwttools.Base64URLEncode([]byte(`{"sub":"x","password":"hunter2","exp":1699999990,"iat":1696555200}`)) + "."
	bad := resultOf(t, c.CallTool("decode_jwt", map[string]any{"token": noneToken, "now": float64(now)}))
	bc := codesOf(bad)
	for _, want := range []string{"alg-none", "signature-empty", "expired", "long-ttl", "aud-missing", "iss-missing", "sensitive-claims"} {
		if !contains(bc, want) {
			t.Fatalf("decode_jwt: findings %v lack %q", bc, want)
		}
	}
	for _, f := range bad["findings"].([]any) {
		if m, ok := f.(map[string]any); ok && m["code"] == "alg-none" {
			if m["severity"] != "critical" {
				t.Fatalf("decode_jwt alg-none: severity = %v, want critical", m["severity"])
			}
		}
	}

	header2 := jwttools.Base64URLEncode([]byte(`{"alg":"RS256","jku":"https://attacker.example/keys","jwk":{"kty":"RSA"}}`))
	weird := resultOf(t, c.CallTool("decode_jwt", map[string]any{
		"token": header2 + "." + jwttools.Base64URLEncode([]byte(`{"exp":170000000000000,"nbf":1700007200}`)) + ".AAAA",
		"now":   float64(now),
	}))
	wc := codesOf(weird)
	for _, want := range []string{"header-key-url", "header-embedded-jwk", "exp-milliseconds", "not-yet-valid", "iat-missing"} {
		if !contains(wc, want) {
			t.Fatalf("decode_jwt: findings %v lack %q", wc, want)
		}
	}

	notJwt := c.CallTool("decode_jwt", map[string]any{"token": "a.b"})
	if !notJwt.IsError {
		t.Fatalf("decode_jwt(a.b): isError = false, want true (text %q)", notJwt.Text)
	}
	jwe := c.CallTool("decode_jwt", map[string]any{"token": "a.b.c.d.e"})
	if !jwe.IsError {
		t.Fatalf("decode_jwt(a.b.c.d.e): isError = false, want true (text %q)", jwe.Text)
	}
	badJSON := c.CallTool("decode_jwt", map[string]any{"token": "e30.bm90anNvbg.sig"})
	if !badJSON.IsError {
		t.Fatalf("decode_jwt(bad json): isError = false, want true (text %q)", badJSON.Text)
	}
}

// TestVerifyJwtChecksHs256AndRs256SignaturesClaimsAndRefusesAlgorithmConfusion ports
// "verify_jwt checks HS256 and RS256 signatures, claims, and refuses algorithm confusion".
func TestVerifyJwtChecksHs256AndRs256SignaturesClaimsAndRefusesAlgorithmConfusion(t *testing.T) {
	c, closeConn := connected(t)
	defer closeConn()

	hs, err := jwttools.SignJWT(claims(t, `{"sub":"u1","aud":["api","web"],"iss":"me"}`), secret, "HS256",
		jwttools.SignOptions{Now: floatPtr(now), ExpiresInSeconds: floatPtr(300)})
	if err != nil {
		t.Fatalf("signJwt: %v", err)
	}
	ok := resultOf(t, c.CallTool("verify_jwt", map[string]any{
		"token": hs, "key": secret, "algorithm": "HS256",
		"audience": "api", "issuer": "me", "now": float64(now + 10),
	}))
	if ok["valid"] != true {
		t.Fatalf("verify_jwt: valid = %v, want true", ok["valid"])
	}
	if reasons, _ := ok["reasons"].([]any); len(reasons) != 0 {
		t.Fatalf("verify_jwt: reasons = %v, want none", ok["reasons"])
	}
	wrongKey := resultOf(t, c.CallTool("verify_jwt", map[string]any{"token": hs, "key": "other", "algorithm": "HS256", "now": float64(now)}))
	if wrongKey["signature_valid"] != false {
		t.Fatalf("verify_jwt wrong key: signature_valid = %v, want false", wrongKey["signature_valid"])
	}
	if wrongKey["valid"] != false {
		t.Fatalf("verify_jwt wrong key: valid = %v, want false", wrongKey["valid"])
	}
	expired := resultOf(t, c.CallTool("verify_jwt", map[string]any{"token": hs, "key": secret, "algorithm": "HS256", "now": float64(now + 301)}))
	if expired["signature_valid"] != true {
		t.Fatalf("verify_jwt expired: signature_valid = %v, want true", expired["signature_valid"])
	}
	if expired["claims_valid"] != false {
		t.Fatalf("verify_jwt expired: claims_valid = %v, want false", expired["claims_valid"])
	}
	reasons, _ := expired["reasons"].([]any)
	if len(reasons) == 0 {
		t.Fatalf("verify_jwt expired: reasons = %v, want at least one", expired["reasons"])
	}
	if s, _ := reasons[0].(string); !strings.Contains(s, "expired") {
		t.Fatalf("verify_jwt expired: reasons[0] = %q, want a match for /expired/", s)
	}
	tolerated := resultOf(t, c.CallTool("verify_jwt", map[string]any{
		"token": hs, "key": secret, "algorithm": "HS256",
		"now": float64(now + 301), "clock_tolerance_seconds": float64(5),
	}))
	if tolerated["valid"] != true {
		t.Fatalf("verify_jwt tolerated: valid = %v, want true", tolerated["valid"])
	}
	wrongAud := resultOf(t, c.CallTool("verify_jwt", map[string]any{
		"token": hs, "key": secret, "algorithm": "HS256",
		"audience": "admin", "issuer": "you", "now": float64(now),
	}))
	if wrongReasons, _ := wrongAud["reasons"].([]any); len(wrongReasons) != 2 {
		t.Fatalf("verify_jwt wrong aud: reasons = %v, want 2 entries", wrongAud["reasons"])
	}

	rs, err := jwttools.SignJWT(claims(t, `{"sub":"u2"}`), testPrivateKey, "RS256",
		jwttools.SignOptions{Now: floatPtr(now), ExpiresInSeconds: floatPtr(60)})
	if err != nil {
		t.Fatalf("signJwt RS256: %v", err)
	}
	rsOk := resultOf(t, c.CallTool("verify_jwt", map[string]any{"token": rs, "key": testPublicKey, "algorithm": "RS256", "now": float64(now)}))
	if rsOk["valid"] != true {
		t.Fatalf("verify_jwt RS256: valid = %v, want true", rsOk["valid"])
	}
	rsPriv := resultOf(t, c.CallTool("verify_jwt", map[string]any{"token": rs, "key": testPrivateKey, "algorithm": "RS256", "now": float64(now)}))
	if rsPriv["signature_valid"] != true {
		t.Fatalf("verify_jwt RS256 with a private key: signature_valid = %v, want true", rsPriv["signature_valid"])
	}
	tampered := rs[:len(rs)-4] + "AAAA"
	rsBad := resultOf(t, c.CallTool("verify_jwt", map[string]any{"token": tampered, "key": testPublicKey, "algorithm": "RS256", "now": float64(now)}))
	if rsBad["signature_valid"] != false {
		t.Fatalf("verify_jwt tampered RS256: signature_valid = %v, want false", rsBad["signature_valid"])
	}

	// Algorithm confusion: an HS256 token signed with the public key text must
	// not verify when RS256 is expected.
	confused, err := jwttools.SignJWT(claims(t, `{"sub":"u3"}`), testPublicKey, "HS256",
		jwttools.SignOptions{Now: floatPtr(now), ExpiresInSeconds: floatPtr(60)})
	if err != nil {
		t.Fatalf("signJwt confused: %v", err)
	}
	refused := resultOf(t, c.CallTool("verify_jwt", map[string]any{
		"token": confused, "key": testPublicKey, "algorithm": "RS256", "now": float64(now),
	}))
	if refused["valid"] != false {
		t.Fatalf("verify_jwt confused: valid = %v, want false", refused["valid"])
	}
	refusedReasons, _ := refused["reasons"].([]any)
	if len(refusedReasons) == 0 {
		t.Fatalf("verify_jwt confused: reasons = %v, want one", refused["reasons"])
	}
	if s, _ := refusedReasons[0].(string); !strings.Contains(s, `header alg is "HS256" but RS256 was required`) {
		t.Fatalf("verify_jwt confused: reasons[0] = %q, want it to mention the required algorithm", s)
	}
	badKey := c.CallTool("verify_jwt", map[string]any{"token": rs, "key": "not a pem", "algorithm": "RS256"})
	if !badKey.IsError {
		t.Fatalf("verify_jwt bad key: isError = false, want true (text %q)", badKey.Text)
	}

	// The upstream test also checks the library directly for a token with no
	// exp claim.
	noExpToken, err := jwttools.SignJWT(claims(t, `{"sub":"x"}`), secret, "HS256", jwttools.SignOptions{Now: floatPtr(now)})
	if err != nil {
		t.Fatalf("signJwt no exp: %v", err)
	}
	noExp, err := jwttools.VerifyJWT(noExpToken, secret, "HS256", jwttools.VerifyOptions{Now: floatPtr(now)})
	if err != nil {
		t.Fatalf("verifyJwt no exp: %v", err)
	}
	if noExp.ClaimsValid {
		t.Fatalf("verifyJwt no exp: claims_valid = true, want false")
	}
	if len(noExp.Reasons) != 1 || noExp.Reasons[0] != "no exp claim" {
		t.Fatalf("verifyJwt no exp: reasons = %v, want [no exp claim]", noExp.Reasons)
	}
}

// TestSignTestJwtProducesTokensThatDecodeAndVerify ports
// "sign_test_jwt produces tokens that decode and verify".
func TestSignTestJwtProducesTokensThatDecodeAndVerify(t *testing.T) {
	c, closeConn := connected(t)
	defer closeConn()

	r := resultOf(t, c.CallTool("sign_test_jwt", map[string]any{
		"payload":            map[string]any{"sub": "t", "aud": "api"},
		"key":                secret,
		"algorithm":          "HS512",
		"expires_in_seconds": float64(120),
		"now":                float64(now),
	}))
	header, _ := r["header"].(map[string]any)
	if header["alg"] != "HS512" {
		t.Fatalf("sign_test_jwt: header.alg = %v, want HS512", header["alg"])
	}
	payload, _ := r["payload"].(map[string]any)
	if payload["iat"] != float64(now) {
		t.Fatalf("sign_test_jwt: payload.iat = %v, want %d", payload["iat"], now)
	}
	if payload["exp"] != float64(now+120) {
		t.Fatalf("sign_test_jwt: payload.exp = %v, want %d", payload["exp"], now+120)
	}
	token, _ := r["token"].(string)
	verify, err := jwttools.VerifyJWT(token, secret, "HS512", jwttools.VerifyOptions{Now: floatPtr(now)})
	if err != nil {
		t.Fatalf("verifyJwt: %v", err)
	}
	if !verify.Valid {
		t.Fatalf("verifyJwt: valid = false, want true (reasons %v)", verify.Reasons)
	}
	rs := resultOf(t, c.CallTool("sign_test_jwt", map[string]any{
		"payload":            map[string]any{"sub": "t"},
		"key":                testPrivateKey,
		"algorithm":          "RS384",
		"expires_in_seconds": float64(10),
		"now":                float64(now),
	}))
	rsToken, _ := rs["token"].(string)
	verifyRS, err := jwttools.VerifyJWT(rsToken, testPublicKey, "RS384", jwttools.VerifyOptions{Now: floatPtr(now)})
	if err != nil {
		t.Fatalf("verifyJwt RS384: %v", err)
	}
	if !verifyRS.Valid {
		t.Fatalf("verifyJwt RS384: valid = false, want true (reasons %v)", verifyRS.Reasons)
	}
	noKey := c.CallTool("sign_test_jwt", map[string]any{
		"payload": map[string]any{}, "key": testPublicKey, "algorithm": "RS256",
	})
	if !noKey.IsError {
		t.Fatalf("sign_test_jwt with a public key: isError = false, want true (text %q)", noKey.Text)
	}
	decoded, err := jwttools.DecodeJWT(token)
	if err != nil {
		t.Fatalf("decodeJwt: %v", err)
	}
	if decoded.SignatureBytes != 64 {
		t.Fatalf("decodeJwt: signature_bytes = %d, want 64", decoded.SignatureBytes)
	}
}

// TestStartsOnStdioWhenRunThroughASymlinkedBin ports
// "starts on stdio when run through a symlinked bin".
func TestStartsOnStdioWhenRunThroughASymlinkedBin(t *testing.T) {
	bin := mcptest.ServerBin()
	if bin == "" {
		bin = mcptest.BuildServerBinary(t, "jwt-tools")
	}
	info := mcptest.SymlinkRun(t, bin)
	if name, _ := info["name"].(string); name != jwttools.ServerName {
		t.Fatalf("initialize through symlinked bin: serverInfo.name = %q, want %q", name, jwttools.ServerName)
	}
}
