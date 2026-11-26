package jwttools

import (
	"github.com/basitalisandhu/dev-mcp-servers/internal/jsval"
	"github.com/basitalisandhu/dev-mcp-servers/internal/mcp"
)

// ServerName and ServerVersion identify this server to clients.
const (
	ServerName    = "jwt-tools"
	ServerVersion = "0.1.0"
)

// Size limits on the arguments.
const (
	MaxToken = 16384
	MaxKey   = 16384
)

var pure = mcp.Annotations{ReadOnly: true, Destructive: false, Idempotent: true, OpenWorld: false}

func tokenParam() *mcp.Param {
	return mcp.Str("token").Len(3, MaxToken).Desc("Compact JWS token (header.payload.signature). A leading 'Bearer ' is ignored.")
}

// NewServer builds the jwt-tools MCP server.
func NewServer() *mcp.Server {
	return &mcp.Server{
		Name:    ServerName,
		Version: ServerVersion,
		Instructions: "Inspects JSON Web Tokens locally. decode_jwt shows the header and claims without verifying anything and lists risk findings (alg none, expired, missing exp, aud or iss, long lifetimes, key URLs in the header, sensitive claims). " +
			"verify_jwt checks the signature with a key you supply for one expected algorithm (HS256/384/512 with a shared secret, RS256/384/512 with a PEM public key) and then the time, audience and issuer claims. " +
			"sign_test_jwt mints a token for test fixtures. Nothing leaves the process.",
		Tools: []*mcp.Tool{
			{
				Name:  "decode_jwt",
				Title: "Decode a JWT without verifying it",
				Description: "Base64url-decode the header and payload of a JWS compact token and report findings. The signature is NOT verified; the output says so and the claims must be " +
					"treated as unverified. Findings cover: alg none or missing, empty signature, jku/x5u/jwk in the header, expired, not yet valid, missing exp/iat/aud/iss/sub/jti, " +
					"lifetime above max_ttl_hours (default 24), timestamps given in milliseconds, and claims whose names suggest secrets. Timestamps are also returned as ISO 8601. " +
					"JWE (encrypted, five-part) tokens are rejected.",
				Params: []*mcp.Param{
					tokenParam(),
					mcp.Int("now").Range(0, 1e11).Optional().Desc("Unix seconds to evaluate exp and nbf against. Default: current time."),
					mcp.Num("max_ttl_hours").Range(0.01, 8760*10).Optional().Desc("Lifetime threshold for the long-ttl finding, in hours. Default 24."),
				},
				Annotations: pure,
				Handler:     decodeTool,
			},
			{
				Name:  "verify_jwt",
				Title: "Verify a JWT signature and claims",
				Description: "Verify the signature of a JWS compact token with the supplied key for exactly the given algorithm, then check exp (required), nbf, and optionally aud and iss. " +
					"HS256/HS384/HS512 take the shared secret as key; RS256/RS384/RS512 take a PEM public key, certificate or private key. A token whose header alg differs from " +
					"algorithm fails without any cryptographic check, which blocks algorithm-confusion attacks. Returns valid (both signature and claims), signature_valid, claims_valid and the reasons.",
				Params: []*mcp.Param{
					tokenParam(),
					mcp.Str("key").Len(1, MaxKey).Desc("Shared secret (HS*) or PEM-encoded key (RS*)."),
					mcp.Enum("algorithm", Algorithms...).Desc("The one algorithm the verifier accepts."),
					mcp.Str("audience").MaxLen(500).Optional().Desc("Required aud value (matches a string aud or one element of an array aud)."),
					mcp.Str("issuer").MaxLen(500).Optional().Desc("Required iss value."),
					mcp.Int("now").Range(0, 1e11).Optional().Desc("Unix seconds for time checks. Default: current time."),
					mcp.Int("clock_tolerance_seconds").Range(0, 3600).Optional().Desc("Leeway for exp and nbf. Default 0."),
				},
				Annotations: pure,
				Handler:     verifyTool,
			},
			{
				Name:  "sign_test_jwt",
				Title: "Sign a JWT for test fixtures",
				Description: "Create a signed JWS compact token from a claims object for use in tests and local development. iat is set to now unless the payload supplies one; exp is set from " +
					"expires_in_seconds when given. HS* algorithms use key as the shared secret; RS* algorithms need a PEM private key. Returns the token and the final header and claims.",
				Params: []*mcp.Param{
					mcp.Record("payload", 200, mcp.Any("")).Desc(`Claims to sign, for example {"sub":"user-1","aud":"api"}.`),
					mcp.Str("key").Len(1, MaxKey),
					mcp.Enum("algorithm", Algorithms...),
					mcp.Int("expires_in_seconds").Range(1, 10*365*86400).Optional(),
					mcp.Int("now").Range(0, 1e11).Optional().Desc("Unix seconds used for iat and exp. Default: current time."),
				},
				Annotations: mcp.Annotations{ReadOnly: true, Destructive: false, Idempotent: false, OpenWorld: false},
				Handler:     signTool,
			},
		},
	}
}

func findingsValue(findings []Finding) jsval.Value {
	items := make([]jsval.Value, 0, len(findings))
	for _, f := range findings {
		items = append(items, jsval.O(
			jsval.P("code", jsval.S(f.Code)),
			jsval.P("severity", jsval.S(f.Severity)),
			jsval.P("message", jsval.S(f.Message)),
		))
	}
	return jsval.A(items...)
}

func decodeTool(args mcp.Args) mcp.Result {
	d, err := DecodeJwt(args.Str("token"))
	if err != nil {
		return mcp.Failf("Cannot decode token: %s", err)
	}
	options := AnalysisOptions{}
	if args.Has("now") {
		options.Now, options.HasNow = args.Float("now", 0), true
	}
	if args.Has("max_ttl_hours") {
		options.MaxTTLHours, options.HasMaxTTL = args.Float("max_ttl_hours", 24), true
	}
	findings, times := AnalyseJwt(d, options)
	return mcp.JSONResult(jsval.O(
		jsval.P("verified", jsval.B(false)),
		jsval.P("header", d.Header),
		jsval.P("payload", d.Payload),
		jsval.P("signature_present", jsval.B(d.SignaturePresent)),
		jsval.P("signature_bytes", jsval.I(d.SignatureBytes)),
		jsval.P("times", jsval.O(times...)),
		jsval.P("findings", findingsValue(findings)),
	))
}

func verifyTool(args mcp.Args) mcp.Result {
	options := VerifyOptions{ClockTolerance: args.Float("clock_tolerance_seconds", 0)}
	if args.Has("audience") {
		options.Audience, options.HasAudience = args.Str("audience"), true
	}
	if args.Has("issuer") {
		options.Issuer, options.HasIssuer = args.Str("issuer"), true
	}
	if args.Has("now") {
		options.Now, options.HasNow = args.Float("now", 0), true
	}
	result, err := VerifyJwt(args.Str("token"), args.Str("key"), args.Str("algorithm"), options)
	if err != nil {
		return mcp.Failf("Cannot verify token: %s", err)
	}
	return mcp.JSONResult(jsval.O(
		jsval.P("valid", jsval.B(result.Valid)),
		jsval.P("signature_valid", jsval.B(result.SignatureValid)),
		jsval.P("claims_valid", jsval.B(result.ClaimsValid)),
		jsval.P("algorithm", jsval.S(result.Algorithm)),
		jsval.P("reasons", jsval.Strings(result.Reasons)),
		jsval.P("payload", result.Payload),
	))
}

func signTool(args mcp.Args) mcp.Result {
	payload := args.Value("payload")
	if len(payload.Stringify(0)) > MaxToken {
		return mcp.Failf("payload exceeds %d bytes", MaxToken)
	}
	options := SignOptions{}
	if args.Has("expires_in_seconds") {
		options.ExpiresInSeconds, options.HasExpiresInSeconds = args.Float("expires_in_seconds", 0), true
	}
	if args.Has("now") {
		options.Now, options.HasNow = args.Float("now", 0), true
	}
	token, err := SignJwt(payload, args.Str("key"), args.Str("algorithm"), options)
	if err != nil {
		return mcp.Failf("Cannot sign: %s", err)
	}
	d, err := DecodeJwt(token)
	if err != nil {
		return mcp.Failf("Cannot sign: %s", err)
	}
	return mcp.JSONResult(jsval.O(
		jsval.P("token", jsval.S(token)),
		jsval.P("header", d.Header),
		jsval.P("payload", d.Payload),
	))
}
