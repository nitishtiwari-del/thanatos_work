package jwttools

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"os"
	"path/filepath"
	"sort"
	"testing"

	"github.com/basitalisandhu/dev-mcp-servers/internal/jsval"
	"github.com/basitalisandhu/dev-mcp-servers/internal/mcptest"
)

const (
	now    = 1700000000
	secret = "test-secret-with-enough-length"
)

var publicPEM, privatePEM = generateKeyPair()

func generateKeyPair() (string, string) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		panic(err)
	}
	spki, err := x509.MarshalPKIXPublicKey(&key.PublicKey)
	if err != nil {
		panic(err)
	}
	pkcs8, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		panic(err)
	}
	public := pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: spki})
	private := pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: pkcs8})
	return string(public), string(private)
}

func args(pairs ...jsval.Pair) jsval.Value { return jsval.O(pairs...) }

func sign(t *testing.T, payload jsval.Value, key, algorithm string, options SignOptions) string {
	t.Helper()
	token, err := SignJwt(payload, key, algorithm, options)
	if err != nil {
		t.Fatalf("SignJwt(%s) returned error %v, want a token", algorithm, err)
	}
	return token
}

func codes(t *testing.T, result jsval.Value) []string {
	t.Helper()
	return mcptest.FieldOf(result.Get("findings"), "code")
}

func TestListsTheThreeTools(t *testing.T) {
	c := mcptest.Connect(t, NewServer())
	tools := c.ListTools()
	names := []string{}
	for _, tool := range tools {
		names = append(names, tool.Name)
		mcptest.Equal(t, "tools/list "+tool.Name+" annotations.openWorldHint", tool.Annotations.Get("openWorldHint").Bool(), false)
	}
	sort.Strings(names)
	mcptest.EqualSlice(t, "tools/list names sorted", names, []string{"decode_jwt", "sign_test_jwt", "verify_jwt"})
	mcptest.Equal(t, "initialize serverInfo.name", c.ServerName(), ServerName)
}

func TestDecodeJwtNeverVerifiesAndFlagsTheDocumentedProblems(t *testing.T) {
	c := mcptest.Connect(t, NewServer())
	good := sign(t, jsval.O(
		jsval.P("sub", jsval.S("u1")),
		jsval.P("aud", jsval.S("api")),
		jsval.P("iss", jsval.S("https://issuer.example")),
		jsval.P("jti", jsval.S("1")),
		jsval.P("exp", jsval.I(now+600)),
	), secret, "HS256", SignOptions{Now: now, HasNow: true})
	r := c.CallJSON("decode_jwt", args(jsval.P("token", jsval.S("Bearer "+good)), jsval.P("now", jsval.I(now))))
	mcptest.Equal(t, "decode_jwt verified", r.Get("verified").Bool(), false)
	mcptest.Equal(t, "decode_jwt header.alg", r.Get("header").Get("alg").Str(), "HS256")
	mcptest.Equal(t, "decode_jwt payload.sub", r.Get("payload").Get("sub").Str(), "u1")
	mcptest.Equal(t, "decode_jwt times.exp", r.Get("times").Get("exp").Str(), ISO(now+600))
	mcptest.EqualSlice(t, "decode_jwt finding codes", codes(t, r), []string{"not-verified", "alg-symmetric"})

	noneToken := Base64URLEncode([]byte(`{"alg":"none"}`)) + "." +
		Base64URLEncode([]byte(jsval.O(
			jsval.P("sub", jsval.S("x")),
			jsval.P("password", jsval.S("hunter2")),
			jsval.P("exp", jsval.I(now-10)),
			jsval.P("iat", jsval.I(now-40*86400)),
		).Stringify(0))) + "."
	bad := c.CallJSON("decode_jwt", args(jsval.P("token", jsval.S(noneToken)), jsval.P("now", jsval.I(now))))
	badCodes := codes(t, bad)
	for _, expected := range []string{"alg-none", "signature-empty", "expired", "long-ttl", "aud-missing", "iss-missing", "sensitive-claims"} {
		mcptest.AnyMatch(t, "decode_jwt finding codes for an unsigned token", badCodes, "^"+expected+"$")
	}
	for _, f := range bad.Get("findings").Items() {
		if f.Get("code").Str() == "alg-none" {
			mcptest.Equal(t, "decode_jwt alg-none severity", f.Get("severity").Str(), "critical")
		}
	}

	header := Base64URLEncode([]byte(`{"alg":"RS256","jku":"https://attacker.example/keys","jwk":{"kty":"RSA"}}`))
	payload := Base64URLEncode([]byte(jsval.O(
		jsval.P("exp", jsval.I(now*1000)),
		jsval.P("nbf", jsval.I(now+7200)),
	).Stringify(0)))
	weird := c.CallJSON("decode_jwt", args(jsval.P("token", jsval.S(header+"."+payload+".AAAA")), jsval.P("now", jsval.I(now))))
	weirdCodes := codes(t, weird)
	for _, expected := range []string{"header-key-url", "header-embedded-jwk", "exp-milliseconds", "not-yet-valid", "iat-missing"} {
		mcptest.AnyMatch(t, "decode_jwt finding codes for an odd header", weirdCodes, "^"+expected+"$")
	}

	notJwt := c.Call("decode_jwt", args(jsval.P("token", jsval.S("a.b"))))
	mcptest.True(t, `decode_jwt "a.b" isError`, notJwt.IsError)
	jwe := c.Call("decode_jwt", args(jsval.P("token", jsval.S("a.b.c.d.e"))))
	mcptest.True(t, `decode_jwt "a.b.c.d.e" isError`, jwe.IsError)
	badJSON := c.Call("decode_jwt", args(jsval.P("token", jsval.S("e30.bm90anNvbg.sig"))))
	mcptest.True(t, `decode_jwt "e30.bm90anNvbg.sig" isError`, badJSON.IsError)
}

func TestVerifyJwtChecksHS256AndRS256SignaturesClaimsAndRefusesAlgorithmConfusion(t *testing.T) {
	c := mcptest.Connect(t, NewServer())
	hs := sign(t, jsval.O(
		jsval.P("sub", jsval.S("u1")),
		jsval.P("aud", jsval.A(jsval.S("api"), jsval.S("web"))),
		jsval.P("iss", jsval.S("me")),
	), secret, "HS256", SignOptions{Now: now, HasNow: true, ExpiresInSeconds: 300, HasExpiresInSeconds: true})

	ok := c.CallJSON("verify_jwt", args(
		jsval.P("token", jsval.S(hs)), jsval.P("key", jsval.S(secret)), jsval.P("algorithm", jsval.S("HS256")),
		jsval.P("audience", jsval.S("api")), jsval.P("issuer", jsval.S("me")), jsval.P("now", jsval.I(now+10)),
	))
	mcptest.Equal(t, "verify_jwt valid", ok.Get("valid").Bool(), true)
	mcptest.EqualSlice(t, "verify_jwt reasons", mcptest.StringsOf(ok.Get("reasons")), []string{})

	wrongKey := c.CallJSON("verify_jwt", args(
		jsval.P("token", jsval.S(hs)), jsval.P("key", jsval.S("other")), jsval.P("algorithm", jsval.S("HS256")), jsval.P("now", jsval.I(now)),
	))
	mcptest.Equal(t, "verify_jwt signature_valid with the wrong key", wrongKey.Get("signature_valid").Bool(), false)
	mcptest.Equal(t, "verify_jwt valid with the wrong key", wrongKey.Get("valid").Bool(), false)

	expired := c.CallJSON("verify_jwt", args(
		jsval.P("token", jsval.S(hs)), jsval.P("key", jsval.S(secret)), jsval.P("algorithm", jsval.S("HS256")), jsval.P("now", jsval.I(now+301)),
	))
	mcptest.Equal(t, "verify_jwt signature_valid for an expired token", expired.Get("signature_valid").Bool(), true)
	mcptest.Equal(t, "verify_jwt claims_valid for an expired token", expired.Get("claims_valid").Bool(), false)
	mcptest.Match(t, "verify_jwt reasons[0] for an expired token", mcptest.StringsOf(expired.Get("reasons"))[0], "expired")

	tolerated := c.CallJSON("verify_jwt", args(
		jsval.P("token", jsval.S(hs)), jsval.P("key", jsval.S(secret)), jsval.P("algorithm", jsval.S("HS256")),
		jsval.P("now", jsval.I(now+301)), jsval.P("clock_tolerance_seconds", jsval.I(5)),
	))
	mcptest.Equal(t, "verify_jwt valid with clock tolerance", tolerated.Get("valid").Bool(), true)

	wrongAud := c.CallJSON("verify_jwt", args(
		jsval.P("token", jsval.S(hs)), jsval.P("key", jsval.S(secret)), jsval.P("algorithm", jsval.S("HS256")),
		jsval.P("audience", jsval.S("admin")), jsval.P("issuer", jsval.S("you")), jsval.P("now", jsval.I(now)),
	))
	mcptest.Equal(t, "verify_jwt reason count for a wrong aud and iss", len(wrongAud.Get("reasons").Items()), 2)

	rs := sign(t, jsval.O(jsval.P("sub", jsval.S("u2"))), privatePEM, "RS256", SignOptions{Now: now, HasNow: true, ExpiresInSeconds: 60, HasExpiresInSeconds: true})
	rsOK := c.CallJSON("verify_jwt", args(
		jsval.P("token", jsval.S(rs)), jsval.P("key", jsval.S(publicPEM)), jsval.P("algorithm", jsval.S("RS256")), jsval.P("now", jsval.I(now)),
	))
	mcptest.Equal(t, "verify_jwt valid for RS256", rsOK.Get("valid").Bool(), true)
	rsPriv := c.CallJSON("verify_jwt", args(
		jsval.P("token", jsval.S(rs)), jsval.P("key", jsval.S(privatePEM)), jsval.P("algorithm", jsval.S("RS256")), jsval.P("now", jsval.I(now)),
	))
	mcptest.Equal(t, "verify_jwt signature_valid with a private key", rsPriv.Get("signature_valid").Bool(), true)
	tampered := rs[:len(rs)-4] + "AAAA"
	rsBad := c.CallJSON("verify_jwt", args(
		jsval.P("token", jsval.S(tampered)), jsval.P("key", jsval.S(publicPEM)), jsval.P("algorithm", jsval.S("RS256")), jsval.P("now", jsval.I(now)),
	))
	mcptest.Equal(t, "verify_jwt signature_valid for a tampered token", rsBad.Get("signature_valid").Bool(), false)

	// Algorithm confusion: an HS256 token signed with the public key text must not verify as RS256.
	confused := sign(t, jsval.O(jsval.P("sub", jsval.S("u3"))), publicPEM, "HS256", SignOptions{Now: now, HasNow: true, ExpiresInSeconds: 60, HasExpiresInSeconds: true})
	refused := c.CallJSON("verify_jwt", args(
		jsval.P("token", jsval.S(confused)), jsval.P("key", jsval.S(publicPEM)), jsval.P("algorithm", jsval.S("RS256")), jsval.P("now", jsval.I(now)),
	))
	mcptest.Equal(t, "verify_jwt valid for an algorithm-confused token", refused.Get("valid").Bool(), false)
	mcptest.Match(t, "verify_jwt reasons[0] for an algorithm-confused token", mcptest.StringsOf(refused.Get("reasons"))[0],
		`header alg is "HS256" but RS256 was required`)

	badKey := c.Call("verify_jwt", args(
		jsval.P("token", jsval.S(rs)), jsval.P("key", jsval.S("not a pem")), jsval.P("algorithm", jsval.S("RS256")),
	))
	mcptest.True(t, "verify_jwt with a key that is not PEM isError", badKey.IsError)

	noExpToken := sign(t, jsval.O(jsval.P("sub", jsval.S("x"))), secret, "HS256", SignOptions{Now: now, HasNow: true})
	noExp, err := VerifyJwt(noExpToken, secret, "HS256", VerifyOptions{Now: now, HasNow: true})
	if err != nil {
		t.Fatalf("VerifyJwt of a token without exp returned error %v, want a result", err)
	}
	mcptest.Equal(t, "VerifyJwt claims_valid without exp", noExp.ClaimsValid, false)
	mcptest.EqualSlice(t, "VerifyJwt reasons without exp", noExp.Reasons, []string{"no exp claim"})
}

func TestSignTestJwtProducesTokensThatDecodeAndVerify(t *testing.T) {
	c := mcptest.Connect(t, NewServer())
	r := c.CallJSON("sign_test_jwt", args(
		jsval.P("payload", jsval.O(jsval.P("sub", jsval.S("t")), jsval.P("aud", jsval.S("api")))),
		jsval.P("key", jsval.S(secret)),
		jsval.P("algorithm", jsval.S("HS512")),
		jsval.P("expires_in_seconds", jsval.I(120)),
		jsval.P("now", jsval.I(now)),
	))
	mcptest.Equal(t, "sign_test_jwt header.alg", r.Get("header").Get("alg").Str(), "HS512")
	mcptest.Equal(t, "sign_test_jwt payload.iat", int(r.Get("payload").Get("iat").Num()), now)
	mcptest.Equal(t, "sign_test_jwt payload.exp", int(r.Get("payload").Get("exp").Num()), now+120)
	verified, err := VerifyJwt(r.Get("token").Str(), secret, "HS512", VerifyOptions{Now: now, HasNow: true})
	if err != nil {
		t.Fatalf("VerifyJwt of the signed HS512 token returned error %v, want a result", err)
	}
	mcptest.Equal(t, "VerifyJwt valid for the signed HS512 token", verified.Valid, true)

	rs := c.CallJSON("sign_test_jwt", args(
		jsval.P("payload", jsval.O(jsval.P("sub", jsval.S("t")))),
		jsval.P("key", jsval.S(privatePEM)),
		jsval.P("algorithm", jsval.S("RS384")),
		jsval.P("expires_in_seconds", jsval.I(10)),
		jsval.P("now", jsval.I(now)),
	))
	rsVerified, err := VerifyJwt(rs.Get("token").Str(), publicPEM, "RS384", VerifyOptions{Now: now, HasNow: true})
	if err != nil {
		t.Fatalf("VerifyJwt of the signed RS384 token returned error %v, want a result", err)
	}
	mcptest.Equal(t, "VerifyJwt valid for the signed RS384 token", rsVerified.Valid, true)

	noKey := c.Call("sign_test_jwt", args(
		jsval.P("payload", jsval.O()),
		jsval.P("key", jsval.S(publicPEM)),
		jsval.P("algorithm", jsval.S("RS256")),
	))
	mcptest.True(t, "sign_test_jwt with a public key isError", noKey.IsError)

	decoded, err := DecodeJwt(r.Get("token").Str())
	if err != nil {
		t.Fatalf("DecodeJwt of the signed token returned error %v, want a decoded token", err)
	}
	mcptest.Equal(t, "DecodeJwt signature_bytes for HS512", decoded.SignatureBytes, 64)
}

func TestStartsOnStdioWhenRunThroughASymlinkedBin(t *testing.T) {
	// An installed bin is a symlink to the executable; the server must still start that way.
	bin, err := filepath.Abs(mcptest.ServerBinary(t, "./cmd/mcp-jwt-tools"))
	if err != nil {
		t.Fatalf("resolving the server binary path failed: %v", err)
	}
	link := filepath.Join(t.TempDir(), "server-bin")
	if err := os.Symlink(bin, link); err != nil {
		t.Fatalf("symlinking %s to %s failed: %v", bin, link, err)
	}
	c := mcptest.ConnectVia(t, link)
	mcptest.Equal(t, "initialize serverInfo.name through a symlink", c.ServerName(), ServerName)
	mcptest.True(t, "tools/list through a symlink returns tools", len(c.ListTools()) > 0)
}
