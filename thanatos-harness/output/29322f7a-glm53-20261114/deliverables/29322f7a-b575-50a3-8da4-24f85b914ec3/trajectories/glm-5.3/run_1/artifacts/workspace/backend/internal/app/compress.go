// SPDX-FileCopyrightText: 2023-2026 Sayantan Santra <sayantan.santra689@gmail.com>
// SPDX-License-Identifier: MIT

package app

import (
	"bytes"
	"io"
	"strings"

	"github.com/andybalholm/brotli"
	"github.com/klauspost/compress/gzip"
	"github.com/klauspost/compress/zstd"

	"chhoto-url/internal/httpx"
)

// compressLevel is the compression level the reference's Compress
// middleware uses for every encoding.
const compressLevel = 4

// compress negotiates a content encoding for the response and applies it,
// mirroring actix's Compress middleware: it only compresses responses with
// a known length, never responses that already carry an encoding, and it
// streams the result, which switches the response to chunked encoding.
func (a *App) compress(resp *response, req *httpx.Request) {
	if resp.http.Header.Has("content-encoding") {
		return
	}
	header := req.Header.Get("accept-encoding")
	if header == "" {
		return
	}
	encoding, ok := negotiateEncoding(header)
	if !ok {
		return
	}
	length, known := resp.http.Body.Len()
	if !known || length < 1 {
		return
	}
	// Read the body, compress it, and replace it.
	var raw bytes.Buffer
	if resp.http.Body.WriteBody(&raw) != nil {
		return
	}
	var encoded bytes.Buffer
	if !encodeBody(&encoded, raw.Bytes(), encoding, int(length)) {
		return
	}
	releaseBody(resp.http.Body)
	resp.http.Header.Add("content-encoding", encoding)
	resp.http.Header.Add("vary", "accept-encoding")
	// The reference streams the compressed body, so the response loses its
	// content-length and uses chunked transfer-encoding.
	resp.http.UseChunkedBody(&encoded)
}

// encodeBody compresses data with the chosen encoding.
func encodeBody(out *bytes.Buffer, data []byte, encoding string, length int) bool {
	switch encoding {
	case "br":
		w := brotli.NewWriterOptions(out, brotli.WriterOptions{Quality: compressLevel})
		if _, err := w.Write(data); err != nil {
			return false
		}
		return w.Close() == nil
	case "gzip":
		w, err := gzip.NewWriterLevel(out, compressLevel)
		if err != nil {
			return false
		}
		if _, err := w.Write(data); err != nil {
			return false
		}
		return w.Close() == nil
	case "zstd":
		w, err := zstd.NewWriter(out, zstd.WithEncoderLevel(zstd.EncoderLevelFromZstd(compressLevel)))
		if err != nil {
			return false
		}
		if _, err := w.Write(data); err != nil {
			return false
		}
		return w.Close() == nil
	case "identity":
		return false
	}
	return false
}

// releaseBody closes a body that owns resources.
func releaseBody(body httpx.BodyProvider) {
	if closer, ok := body.(io.Closer); ok {
		_ = closer.Close()
	}
}

// negotiateEncoding picks the best encoding from an Accept-Encoding header,
// with the same precedence the reference's middleware uses: br, gzip, zstd.
func negotiateEncoding(header string) (string, bool) {
	best := ""
	for _, part := range strings.Split(header, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		name := part
		q := 1.0
		if idx := strings.IndexByte(part, ';'); idx >= 0 {
			name = strings.TrimSpace(part[:idx])
			for _, param := range strings.Split(part[idx+1:], ";") {
				param = strings.TrimSpace(param)
				if strings.HasPrefix(param, "q=") {
					q = parseQuality(param[2:])
				}
			}
		}
		if q <= 0 {
			continue
		}
		switch name {
		case "br":
			if best == "" || best == "gzip" || best == "zstd" {
				best = "br"
			}
		case "gzip":
			if best == "" || best == "zstd" {
				best = "gzip"
			}
		case "zstd":
			if best == "" {
				best = "zstd"
			}
		}
	}
	if best == "" {
		return "", false
	}
	return best, true
}

// parseQuality reads a q-value.
func parseQuality(s string) float64 {
	var value, scale float64
	var fraction float64 = 1
	seenDigit := false
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c >= '0' && c <= '9':
			seenDigit = true
			if fraction == 1 {
				value = value*10 + float64(c-'0')
			} else {
				scale = scale*10 + float64(c-'0')
				fraction *= 10
			}
		case c == '.':
			if fraction != 1 {
				return 0
			}
			fraction = 10
		default:
			return 0
		}
	}
	if !seenDigit {
		return 0
	}
	return value + scale/fraction
}
