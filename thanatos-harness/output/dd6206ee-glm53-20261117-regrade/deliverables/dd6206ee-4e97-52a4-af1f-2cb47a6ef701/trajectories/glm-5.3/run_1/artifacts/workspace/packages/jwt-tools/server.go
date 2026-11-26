// Package jwttools also hosts the MCP server wiring for jwt-tools: the three
// tools the TypeScript server exposes, with the same results.
package jwttools

import (
	"github.com/basitalisandhu/dev-mcp-servers/internal/jsval"
	"github.com/basitalisandhu/dev-mcp-servers/internal/mcpserver"
)

// ServerName and ServerVersion are the identity the server reports.
const (
	ServerName    = "jwt-tools"
	ServerVersion = "0.1.0"
)

const (
	maxToken = 16384
	maxKey   = 16384
)

const instructions = "Inspects JSON Web Tokens locally. decode_jwt shows the header and claims without verifying anything and lists risk findings (alg none, expired, missing exp, aud or iss, long lifetimes, key URLs in the header, sensitive claims). " +
	"verify_jwt checks the signature with a key you supply for one expected algorithm (HS256/384/512 with a shared secret, RS256/384/512 with a PEM public key) and then the time, audience and issuer claims. " +
	"sign_test_jwt mints a token for test fixtures. Nothing leaves the process."

// jsonResult renders a value like the original's JSON.stringify(value, null, 1).
func jsonResult(value jsval.Value) mcpserver.CallToolResult {
	text, err := jsval.Stringify(value, 1)
	if err != nil {
		return mcpserver.CallToolResult{Text: err.Error(), IsError: true}
	}
	return mcpserver.CallToolResult{Text: text}
}

// failResult is the original's fail() helper.
func failResult(message string) mcpserver.CallToolResult {
	return mcpserver.CallToolResult{Text: message, IsError: true}
}

func pureAnnotations(idempotent bool) *jsval.Obj {
	o := jsval.NewObj()
	o.Set("readOnlyHint", true)
	o.Set("destructiveHint", false)
	o.Set("idempotentHint", idempotent)
	o.Set("openWorldHint", false)
	return o
}

// NewServer wires the three tools, in the order the original registers them.
func NewServer() *mcpserver.Server {
	server := mcpserver.New(ServerName, ServerVersion, instructions)

	tokenSchema := mcpserver.String().Min(3).Max(maxToken).
		Describe("Compact JWS token (header.payload.signature). A leading 'Bearer ' is ignored.")
	keySchema := mcpserver.String().Min(1).Max(maxKey).
		Describe("Shared secret (HS*) or PEM-encoded key (RS*).")
	algorithmSchema := mcpserver.Enum(Algorithms...).
		Describe("The one algorithm the verifier accepts.")
	nowSchema := mcpserver.Number().Int().Min(0).MaxF(1e11).Optional().
		Describe("Unix seconds to evaluate exp and nbf against. Default: current time.")
	nowVerifySchema := mcpserver.Number().Int().Min(0).MaxF(1e11).Optional().
		Describe("Unix seconds for time checks. Default: current time.")

	server.RegisterTool(&mcpserver.Tool{
		Name:  "decode_jwt",
		Title: "Decode a JWT without verifying it",
		Description: "Base64url-decode the header and payload of a JWS compact token and report findings. The signature is NOT verified; the output says so and the claims must be " +
			"treated as unverified. Findings cover: alg none or missing, empty signature, jku/x5u/jwk in the header, expired, not yet valid, missing exp/iat/aud/iss/sub/jti, " +
			"lifetime above max_ttl_hours (default 24), timestamps given in milliseconds, and claims whose names suggest secrets. Timestamps are also returned as ISO 8601. " +
			"JWE (encrypted, five-part) tokens are rejected.",
		Schema: mcpserver.Object(
			mcpserver.Field{Name: "token", Schema: tokenSchema},
			mcpserver.Field{Name: "now", Schema: nowSchema},
			mcpserver.Field{Name: "max_ttl_hours", Schema: mcpserver.Number().MinF(0.01).MaxF(8760 * 10).Optional().
				Describe("Lifetime threshold for the long-ttl finding, in hours. Default 24.")},
		),
		Annotations: pureAnnotations(true),
		Handler: func(args *jsval.Obj) (mcpserver.CallToolResult, error) {
			token, _ := args.GetString("token")
			var now *float64
			if v, ok := args.Get("now"); ok {
				f, _ := v.(float64)
				now = &f
			}
			var maxTtlHours *float64
			if v, ok := args.Get("max_ttl_hours"); ok {
				f, _ := v.(float64)
				maxTtlHours = &f
			}
			d, err := DecodeJWT(token)
			if err != nil {
				return failResult("Cannot decode token: " + err.Error()), nil
			}
			analysis := AnalyseJWT(d, AnalysisOptions{Now: now, MaxTtlHours: maxTtlHours})
			findings := jsval.NewArr()
			for _, f := range analysis.Findings {
				o := jsval.NewObj()
				o.Set("code", f.Code)
				o.Set("severity", f.Severity)
				o.Set("message", f.Message)
				findings.Append(o)
			}
			out := jsval.NewObj()
			out.Set("verified", false)
			out.Set("header", d.Header)
			out.Set("payload", d.Payload)
			out.Set("signature_present", d.SignaturePresent)
			out.Set("signature_bytes", float64(d.SignatureBytes))
			out.Set("times", analysis.Times)
			out.Set("findings", findings)
			return jsonResult(out), nil
		},
	})

	server.RegisterTool(&mcpserver.Tool{
		Name:  "verify_jwt",
		Title: "Verify a JWT signature and claims",
		Description: "Verify the signature of a JWS compact token with the supplied key for exactly the given algorithm, then check exp (required), nbf, and optionally aud and iss. " +
			"HS256/HS384/HS512 take the shared secret as key; RS256/RS384/RS512 take a PEM public key, certificate or private key. A token whose header alg differs from " +
			"algorithm fails without any cryptographic check, which blocks algorithm-confusion attacks. Returns valid (both signature and claims), signature_valid, claims_valid and the reasons.",
		Schema: mcpserver.Object(
			mcpserver.Field{Name: "token", Schema: tokenSchema},
			mcpserver.Field{Name: "key", Schema: keySchema},
			mcpserver.Field{Name: "algorithm", Schema: algorithmSchema},
			mcpserver.Field{Name: "audience", Schema: mcpserver.String().Max(500).Optional().
				Describe("Required aud value (matches a string aud or one element of an array aud).")},
			mcpserver.Field{Name: "issuer", Schema: mcpserver.String().Max(500).Optional().
				Describe("Required iss value.")},
			mcpserver.Field{Name: "now", Schema: nowVerifySchema},
			mcpserver.Field{Name: "clock_tolerance_seconds", Schema: mcpserver.Number().Int().Min(0).Max(3600).Optional().
				Describe("Leeway for exp and nbf. Default 0.")},
		),
		Annotations: pureAnnotations(true),
		Handler: func(args *jsval.Obj) (mcpserver.CallToolResult, error) {
			token, _ := args.GetString("token")
			key, _ := args.GetString("key")
			algorithm, _ := args.GetString("algorithm")
			result, err := VerifyJWT(token, key, algorithm, VerifyOptions{
				Audience:              optionalString(args, "audience"),
				Issuer:                optionalString(args, "issuer"),
				Now:                   optionalNumber(args, "now"),
				ClockToleranceSeconds: optionalNumber(args, "clock_tolerance_seconds"),
			})
			if err != nil {
				return failResult("Cannot verify token: " + err.Error()), nil
			}
			out := jsval.NewObj()
			out.Set("valid", result.Valid)
			out.Set("signature_valid", result.SignatureValid)
			out.Set("claims_valid", result.ClaimsValid)
			out.Set("algorithm", result.Algorithm)
			reasons := jsval.NewArr()
			for _, r := range result.Reasons {
				reasons.Append(r)
			}
			out.Set("reasons", reasons)
			out.Set("payload", result.Payload)
			return jsonResult(out), nil
		},
	})

	server.RegisterTool(&mcpserver.Tool{
		Name:  "sign_test_jwt",
		Title: "Sign a JWT for test fixtures",
		Description: "Create a signed JWS compact token from a claims object for use in tests and local development. iat is set to now unless the payload supplies one; exp is set from " +
			"expires_in_seconds when given. HS* algorithms use key as the shared secret; RS* algorithms need a PEM private key. Returns the token and the final header and claims.",
		Schema: mcpserver.Object(
			mcpserver.Field{Name: "payload", Schema: mcpserver.Record(
				mcpserver.String().Max(200), mcpserver.Unknown()).
				Describe(`Claims to sign, for example {"sub":"user-1","aud":"api"}.`)},
			mcpserver.Field{Name: "key", Schema: mcpserver.String().Min(1).Max(maxKey)},
			mcpserver.Field{Name: "algorithm", Schema: mcpserver.Enum(Algorithms...)},
			mcpserver.Field{Name: "expires_in_seconds", Schema: mcpserver.Number().Int().Min(1).Max(10 * 365 * 86400).Optional()},
			mcpserver.Field{Name: "now", Schema: mcpserver.Number().Int().Min(0).MaxF(1e11).Optional().
				Describe("Unix seconds used for iat and exp. Default: current time.")},
		),
		Annotations: pureAnnotations(false),
		Handler: func(args *jsval.Obj) (mcpserver.CallToolResult, error) {
			payload, _ := args.Get("payload")
			payloadObj, _ := payload.(*jsval.Obj)
			key, _ := args.GetString("key")
			algorithm, _ := args.GetString("algorithm")
			if payloadObj != nil {
				if text, err := jsval.Stringify(payloadObj, 0); err == nil && len(text) > maxToken {
					return failResult("payload exceeds " + itoa(maxToken) + " bytes"), nil
				}
			}
			token, err := SignJWT(payloadObj, key, algorithm, SignOptions{
				ExpiresInSeconds: optionalNumber(args, "expires_in_seconds"),
				Now:              optionalNumber(args, "now"),
			})
			if err != nil {
				return failResult("Cannot sign: " + err.Error()), nil
			}
			d, err := DecodeJWT(token)
			if err != nil {
				return failResult("Cannot sign: " + err.Error()), nil
			}
			out := jsval.NewObj()
			out.Set("token", token)
			out.Set("header", d.Header)
			out.Set("payload", d.Payload)
			return jsonResult(out), nil
		},
	})

	return server
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	digits := ""
	for n > 0 {
		digits = string(rune('0'+n%10)) + digits
		n /= 10
	}
	return digits
}

func optionalString(args *jsval.Obj, key string) *string {
	if v, ok := args.Get(key); ok {
		if s, isStr := v.(string); isStr {
			return &s
		}
	}
	return nil
}

func optionalNumber(args *jsval.Obj, key string) *float64 {
	if v, ok := args.Get(key); ok {
		if f, isNum := v.(float64); isNum {
			return &f
		}
	}
	return nil
}
