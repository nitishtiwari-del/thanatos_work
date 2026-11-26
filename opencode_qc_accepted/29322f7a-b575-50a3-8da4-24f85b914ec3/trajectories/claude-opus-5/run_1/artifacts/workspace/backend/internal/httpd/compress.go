// SPDX-FileCopyrightText: 2023-2026 Sayantan Santra <sayantan.santra689@gmail.com>
// SPDX-License-Identifier: MIT

package httpd

import (
	"bytes"
	"compress/zlib"
	"compress/gzip"
	"strings"

	"github.com/andybalholm/brotli"
	"github.com/klauspost/compress/zstd"
)

// supportedEncodings is advertised in 406 replies, in the original's order.
const supportedEncodings = "br, gzip, deflate, zstd"

// encodingPreference is the order in which equally acceptable encodings are
// picked, from best to worst.
var encodingPreference = []string{"br", "zstd", "gzip", "deflate", "identity"}

// acceptEncoding holds the parsed accept-encoding header: quality values in
// thousandths, keyed by encoding name, plus the wildcard quality.
type acceptEncoding struct {
	items    map[string]int
	wildcard int
	hasItems bool
	hasStar  bool
}

// parseQuality parses a q-value exactly like the original server, returning
// false when the whole header item has to be discarded.
func parseQuality(s string) (int, bool) {
	if len(s) > 5 {
		return 0, false
	}
	if s == "" {
		return 0, false
	}
	intPart, frac, hasFrac := strings.Cut(s, ".")
	var q int
	switch intPart {
	case "0":
		q = 0
	case "1":
		q = 1000
	default:
		return 0, false
	}
	if hasFrac {
		if len(frac) > 3 {
			return 0, false
		}
		if frac == "" {
			return 0, false
		}
		scale := 100
		for i := 0; i < len(frac); i++ {
			c := frac[i]
			if c < '0' || c > '9' {
				return 0, false
			}
			q += int(c-'0') * scale
			scale /= 10
		}
		if q > 1000 {
			return 0, false
		}
	}
	return q, true
}

// parseAcceptEncoding parses every accept-encoding header value. Items that do
// not parse are dropped, as the original's header parsing does.
func parseAcceptEncoding(h Header) (acceptEncoding, bool) {
	values := h.All("Accept-Encoding")
	if len(values) == 0 {
		return acceptEncoding{}, false
	}
	ae := acceptEncoding{items: map[string]int{}}
	for _, v := range values {
		if !isASCII(v) {
			// a non-ASCII header value makes the whole header unusable
			return acceptEncoding{}, false
		}
		for _, raw := range strings.Split(v, ",") {
			item := strings.TrimSpace(raw)
			if item == "" {
				continue
			}
			name := item
			quality := 1000
			if i := strings.LastIndexByte(item, ';'); i >= 0 {
				params := strings.TrimSpace(item[i+1:])
				name = strings.TrimSpace(item[:i])
				if len(params) < 2 {
					continue
				}
				key, val, ok := strings.Cut(params, "=")
				if !ok || !strings.EqualFold(strings.TrimSpace(key), "q") {
					continue
				}
				q, ok := parseQuality(strings.TrimSpace(val))
				if !ok {
					continue
				}
				quality = q
			}
			if name == "*" {
				ae.hasStar = true
				ae.wildcard = quality
				continue
			}
			if !isToken(name) {
				continue
			}
			name = strings.ToLower(name)
			if _, dup := ae.items[name]; !dup {
				ae.items[name] = quality
			}
			ae.hasItems = true
		}
	}
	return ae, true
}

func isASCII(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] > 0x7F {
			return false
		}
	}
	return true
}

func isToken(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		if !isTokenChar(s[i]) {
			return false
		}
	}
	return true
}

// negotiate picks the content coding to use. It returns "identity" when the
// body must be sent as is, or "" when nothing is acceptable.
func (ae acceptEncoding) negotiate() string {
	best := ""
	bestQ := 0
	for _, enc := range encodingPreference {
		q, ok := ae.items[enc]
		if !ok || q == 0 {
			continue
		}
		if q > bestQ {
			best, bestQ = enc, q
		}
	}
	if best != "" {
		return best
	}
	if ae.hasStar && ae.wildcard > 0 {
		return "identity"
	}
	if q, ok := ae.items["identity"]; ok && q == 0 {
		return ""
	}
	if ae.hasStar && ae.wildcard == 0 {
		return ""
	}
	return "identity"
}

// isCompressibleType reports whether a response with this content type gets
// compressed. Images and videos are passed through, SVG excepted.
func isCompressibleType(contentType string) bool {
	ct := strings.TrimSpace(strings.ToLower(contentType))
	if i := strings.IndexByte(ct, ';'); i >= 0 {
		ct = strings.TrimSpace(ct[:i])
	}
	typ, sub, ok := strings.Cut(ct, "/")
	if !ok {
		return true
	}
	switch typ {
	case "image":
		return sub == "svg+xml"
	case "video":
		return false
	}
	return true
}

// Compress applies the content coding negotiated for the request, mirroring the
// original server's compression middleware.
func Compress(req *Request, next Handler) *Response {
	ae, present := parseAcceptEncoding(req.Header)
	if !present {
		return next(req)
	}
	encoding := ae.negotiate()
	if encoding == "" {
		resp := &Response{Status: 406, Body: []byte(supportedEncodings)}
		resp.Header.Add("vary", "Accept-Encoding")
		return resp
	}
	resp := next(req)
	if len(resp.Body) == 0 {
		return resp
	}
	if resp.IdentityEncoding {
		// partial content is never compressed, and says so
		resp.Header.Add("content-encoding", "identity")
		return resp
	}
	if encoding == "identity" || resp.Header.Has("content-encoding") {
		return resp
	}
	if resp.Status == 101 || resp.Status == 204 {
		return resp
	}
	if ct, ok := resp.Header.Get("content-type"); ok && !isCompressibleType(ct) {
		return resp
	}
	encoded, err := encodeBody(encoding, resp.Body)
	if err != nil {
		return resp
	}
	resp.Body = encoded
	resp.Chunked = true
	resp.NoContentLength = false
	resp.Header.Add("content-encoding", encoding)
	resp.Header.Add("vary", "accept-encoding")
	return resp
}

func encodeBody(encoding string, body []byte) ([]byte, error) {
	var buf bytes.Buffer
	switch encoding {
	case "gzip":
		w, err := gzip.NewWriterLevel(&buf, gzip.DefaultCompression)
		if err != nil {
			return nil, err
		}
		if _, err := w.Write(body); err != nil {
			return nil, err
		}
		if err := w.Close(); err != nil {
			return nil, err
		}
	case "deflate":
		// deflate means zlib-wrapped deflate on the wire
		w, err := zlib.NewWriterLevel(&buf, zlib.DefaultCompression)
		if err != nil {
			return nil, err
		}
		if _, err := w.Write(body); err != nil {
			return nil, err
		}
		if err := w.Close(); err != nil {
			return nil, err
		}
	case "br":
		w := brotli.NewWriterLevel(&buf, brotli.DefaultCompression)
		if _, err := w.Write(body); err != nil {
			return nil, err
		}
		if err := w.Close(); err != nil {
			return nil, err
		}
	case "zstd":
		w, err := zstd.NewWriter(&buf)
		if err != nil {
			return nil, err
		}
		if _, err := w.Write(body); err != nil {
			return nil, err
		}
		if err := w.Close(); err != nil {
			return nil, err
		}
	default:
		return body, nil
	}
	return buf.Bytes(), nil
}
