// SPDX-FileCopyrightText: 2023-2026 Sayantan Santra <sayantan.santra689@gmail.com>
// SPDX-License-Identifier: MIT

package httpx

import (
	"bytes"
	"strings"

	"github.com/andybalholm/brotli"
	"github.com/klauspost/compress/gzip"
	"github.com/klauspost/compress/zlib"
	"github.com/klauspost/compress/zstd"
)

// compressible is the list of content encodings the server can produce, in the
// order ties are resolved.
var compressible = []string{"br", "zstd", "gzip", "deflate"}

// supportedEncodings is the list the 406 reply advertises, byte for byte the
// same as actix produces.
const supportedEncodings = "br, gzip, deflate, zstd"

// fullQuality is the quality of an unqualified coding.
const fullQuality = 1000

// negotiateEncoding picks the content encoding for the request, mirroring the
// negotiation of actix's Compress middleware. The boolean is false when the
// client accepts no encoding at all, which yields a 406 reply.
func negotiateEncoding(req *Request) (string, bool) {
	values := req.GetAll("Accept-Encoding")
	if len(values) == 0 {
		return "identity", true
	}
	entries := parseAcceptEncoding(strings.Join(values, ", "))

	// Pick the compressible coding with the highest quality; ties are broken
	// by the order of compressible.
	bestName := ""
	bestQ := -1
	for _, name := range compressible {
		if q, ok := entries[name]; ok && q > 0 && q > bestQ {
			bestName, bestQ = name, q
		}
	}
	// Identity competes with the best compressible coding whenever the client
	// expressed a preference for it, explicitly or through the wildcard.
	identityQ := 0
	identityNamed := false
	if q, ok := entries["identity"]; ok {
		identityQ, identityNamed = q, true
	} else if q, ok := entries["*"]; ok {
		identityQ, identityNamed = q, true
	}
	if !identityNamed {
		// An unnamed identity never blocks a compressible coding, no matter
		// how small its quality is.
		if bestQ >= 0 {
			return bestName, true
		}
		return "identity", true
	}
	if bestQ < 0 {
		if identityQ > 0 {
			return "identity", true
		}
		return "", false
	}
	if identityQ > bestQ {
		return "identity", true
	}
	return bestName, true
}

// parseAcceptEncoding parses an Accept-Encoding value into the quality of
// every coding it names. Entries that carry an invalid parameter are dropped,
// exactly like the quality parser actix uses.
func parseAcceptEncoding(value string) map[string]int {
	out := map[string]int{}
	for _, part := range strings.Split(value, ",") {
		fields := strings.Split(part, ";")
		name := strings.TrimSpace(fields[0])
		if name == "" {
			continue
		}
		q := fullQuality
		valid := true
		for _, param := range fields[1:] {
			parsed, ok := parseQuality(strings.TrimSpace(param))
			if !ok {
				valid = false
				break
			}
			q = parsed
		}
		if !valid {
			continue
		}
		out[strings.ToLower(name)] = q
	}
	return out
}

// parseQuality parses a "q=<value>" parameter, returning the quality on the
// thousand point scale the wire format allows.
func parseQuality(param string) (int, bool) {
	if !strings.HasPrefix(param, "q=") {
		return 0, false
	}
	return parseQualityValue(param[2:])
}

// parseQualityValue parses a quality value: an optional plus, an integer part
// of at most 1, and up to three fraction digits.
func parseQualityValue(v string) (int, bool) {
	if v == "" {
		return 0, false
	}
	if v[0] == '+' {
		v = v[1:]
	}
	dot := strings.IndexByte(v, '.')
	intPart, fracPart := v, ""
	if dot >= 0 {
		intPart, fracPart = v[:dot], v[dot+1:]
		if intPart == "" {
			intPart = "0"
		}
	}
	if intPart == "" {
		return 0, false
	}
	// Multi digit integer parts are only valid when they denote zero or one,
	// and a fraction is only valid behind a single digit integer part.
	if len(intPart) > 1 {
		if dot >= 0 {
			return 0, false
		}
	}
	n, digitOk := digitsValue(intPart)
	if !digitOk {
		return 0, false
	}
	if len(intPart) > 1 && n != 0 && intPart[0] != '0' && !(intPart[0] == '1' && onlyZeros(intPart[1:])) {
		return 0, false
	}
	if n > 1 {
		return 0, false
	}
	frac := 0
	for i := 0; i < len(fracPart); i++ {
		d := int(fracPart[i])
		if d < '0' || d > '9' {
			return 0, false
		}
		frac = frac*10 + d - '0'
	}
	// The integer part keeps the full quality of one, and the fraction scales
	// down by as many digits as it has.
	fracScale := fullQuality
	for i := 0; i < len(fracPart); i++ {
		fracScale /= 10
	}
	return n*fullQuality + frac*fracScale, true
}

// digitsValue parses a run of digits, rejecting anything else.
func digitsValue(s string) (int, bool) {
	if s == "" {
		return 0, false
	}
	n := 0
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return 0, false
		}
		n = n*10 + int(s[i]-'0')
	}
	return n, true
}

// onlyZeros reports whether s consists of the digit zero only.
func onlyZeros(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] != '0' {
			return false
		}
	}
	return true
}

// compressBody encodes data with the given content encoding.
func compressBody(name string, data []byte) ([]byte, bool) {
	var buf bytes.Buffer
	switch name {
	case "br":
		w := brotli.NewWriterLevel(&buf, 3)
		if _, err := w.Write(data); err != nil {
			return nil, false
		}
		if err := w.Close(); err != nil {
			return nil, false
		}
	case "gzip":
		w, err := gzip.NewWriterLevel(&buf, gzip.BestSpeed)
		if err != nil {
			return nil, false
		}
		if _, err := w.Write(data); err != nil {
			return nil, false
		}
		if err := w.Close(); err != nil {
			return nil, false
		}
	case "deflate":
		// The deflate coding the original emits carries the zlib wrapper.
		w, err := zlib.NewWriterLevel(&buf, zlib.BestSpeed)
		if err != nil {
			return nil, false
		}
		if _, err := w.Write(data); err != nil {
			return nil, false
		}
		if err := w.Close(); err != nil {
			return nil, false
		}
	case "zstd":
		w, err := zstd.NewWriter(&buf, zstd.WithEncoderLevel(zstd.SpeedFastest+1))
		if err != nil {
			return nil, false
		}
		if _, err := w.Write(data); err != nil {
			return nil, false
		}
		if err := w.Close(); err != nil {
			return nil, false
		}
	default:
		return nil, false
	}
	return buf.Bytes(), true
}

// ApplyCompression runs the negotiation for the request and rewrites the
// response the way the Compress middleware of actix does: responses without a
// body or with an existing content-encoding are left alone, the chosen
// encoding is applied, and nothing acceptable yields a 406 reply.
func ApplyCompression(req *Request, resp *Response) *Response {
	encoding, ok := negotiateEncoding(req)
	if !ok {
		out := NewResponse(406, []byte(supportedEncodings))
		out.SetHeader("vary", "Accept-Encoding")
		return out
	}
	if encoding == "identity" {
		return resp
	}
	if len(resp.Body) == 0 {
		return resp
	}
	if resp.HasHeader("content-encoding") {
		return resp
	}
	compressed, ok := compressBody(encoding, resp.Body)
	if !ok {
		return resp
	}
	resp.SetHeader("content-encoding", encoding)
	resp.SetHeader("vary", "accept-encoding")
	resp.SetHeader("transfer-encoding", "chunked")
	resp.Body = compressed
	return resp
}
