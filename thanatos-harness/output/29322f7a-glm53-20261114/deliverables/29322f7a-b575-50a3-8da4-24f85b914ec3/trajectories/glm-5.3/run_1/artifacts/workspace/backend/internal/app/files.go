// SPDX-FileCopyrightText: 2023-2026 Sayantan Santra <sayantan.santra689@gmail.com>
// SPDX-License-Identifier: MIT

package app

import (
	"fmt"
	"io"
	"os"
	"path"
	"strconv"
	"strings"
	"syscall"
	"time"

	"chhoto-url/internal/httpx"
)

// httpTimeFormat is the date format used in HTTP headers.
const httpTimeFormat = "Mon, 02 Jan 2006 15:04:05 GMT"

// filesService serves files from a directory the way actix-files does: with
// ETag, Last-Modified, Range and conditional request support, and an index
// file for directory requests.
type filesService struct {
	// root is the directory to serve from.
	root string
	// indexFile, when set, is served for directory requests.
	indexFile string
}

// resolve turns the raw (percent-encoded) tail of a request path into the
// file to serve. Dot-prefixed segments are rejected, ".." pops one segment,
// and empty segments are skipped.
func (f *filesService) resolve(tail string) (string, error) {
	parts := []string{}
	for _, segment := range strings.Split(tail, "/") {
		if segment == "" {
			continue
		}
		decoded := percentDecode(segment)
		if strings.HasPrefix(decoded, ".") && decoded != ".." {
			return "", fmt.Errorf("segment started with invalid character: ('.')")
		}
		if decoded == ".." {
			// Pop one component, clamped at the mount root.
			if len(parts) > 0 {
				parts = parts[:len(parts)-1]
			}
			continue
		}
		parts = append(parts, decoded)
	}
	rel := path.Join(parts...)
	if rel == "." {
		return f.root, nil
	}
	return path.Join(f.root, rel), nil
}

// percentDecode decodes %XX escapes; sequences that are not valid escapes
// are left as written.
func percentDecode(s string) string {
	if !strings.Contains(s, "%") {
		return s
	}
	var out strings.Builder
	for i := 0; i < len(s); {
		if s[i] == '%' && i+2 < len(s) {
			hi, ok1 := hexVal(s[i+1])
			lo, ok2 := hexVal(s[i+2])
			if ok1 && ok2 {
				out.WriteByte(hi<<4 | lo)
				i += 3
				continue
			}
		}
		out.WriteByte(s[i])
		i++
	}
	return out.String()
}

func hexVal(c byte) (byte, bool) {
	switch {
	case c >= '0' && c <= '9':
		return c - '0', true
	case c >= 'a' && c <= 'f':
		return c - 'a' + 10, true
	case c >= 'A' && c <= 'F':
		return c - 'A' + 10, true
	}
	return 0, false
}

// serve handles a GET/HEAD request. The tail is the raw request path after
// the mount point. It returns nil when nothing was found; the caller then
// falls back to the 404 page.
func (f *filesService) serve(req *httpx.Request, tail string) *httpx.Response {
	target, err := f.resolve(tail)
	if err != nil {
		return httpx.ErrorText(400, err.Error())
	}

	info, statErr := os.Stat(target)
	if statErr != nil {
		return nil
	}
	if info.IsDir() {
		if f.indexFile == "" {
			return nil
		}
		index := path.Join(target, f.indexFile)
		indexInfo, err := os.Stat(index)
		if err != nil || indexInfo.IsDir() {
			return nil
		}
		info = indexInfo
		target = index
	}

	return namedFile(req, target, info)
}

// fileBody streams a section of an open file and closes it when done.
type fileBody struct {
	file   *os.File
	length int64
}

// Len implements httpx.BodyProvider.
func (b *fileBody) Len() (int64, bool) { return b.length, true }

// WriteBody implements httpx.BodyProvider.
func (b *fileBody) WriteBody(w io.Writer) error {
	_, err := io.Copy(w, io.LimitReader(b.file, b.length))
	return err
}

// Close implements io.Closer, releasing the file.
func (b *fileBody) Close() error { return b.file.Close() }

// namedFile builds the response for one file, applying conditional requests
// and range support. The returned response is nil when the file cannot be
// opened. Ownership of the file is transferred to the response body.
func namedFile(req *httpx.Request, name string, info os.FileInfo) *httpx.Response {
	file, err := os.Open(name)
	if err != nil {
		return nil
	}

	baseName := path.Base(name)
	stat := info.Sys().(*syscall.Stat_t)
	etag := fmt.Sprintf(`"%x:%x:%x:%x"`, stat.Ino, info.Size(), info.ModTime().Unix(), stat.Dev)
	contentType, isAttachment := contentTypeFor(baseName)
	disposition := "inline"
	if isAttachment {
		disposition = "attachment"
	}
	disposition += fmt.Sprintf("; filename=%q", baseName)

	header := &httpx.Header{}
	header.Add("etag", etag)
	header.Add("last-modified", info.ModTime().UTC().Format(httpTimeFormat))
	header.Add("accept-ranges", "bytes")
	header.Add("content-disposition", disposition)
	header.Add("content-type", contentType)

	// The range header is processed first: its errors win over conditionals,
	// and a valid range sets the content-range header that a later
	// not-modified response keeps.
	status := 200
	start := int64(0)
	length := info.Size()
	if rangeHeader := req.Header.Get("range"); rangeHeader != "" {
		if !isASCII(rangeHeader) {
			// The reference cannot read the header as a string and fails.
			_ = file.Close()
			return &httpx.Response{StatusCode: 400, Header: header, Body: httpx.EmptyBody()}
		}
		rng, ok := parseRange(rangeHeader, info.Size())
		if !ok {
			_ = file.Close()
			resp := &httpx.Response{StatusCode: 416, Header: header, Body: httpx.EmptyBody()}
			resp.Header.Add("content-range", fmt.Sprintf("bytes */%d", info.Size()))
			return resp
		}
		if rng == nil {
			// A range covering the whole file is not a partial response,
			// but still carries the content-range header.
			header.Add("content-range", fmt.Sprintf("bytes 0-%d/%d", info.Size()-1, info.Size()))
		} else {
			status = 206
			start = rng.start
			length = rng.length
			header.Add("content-range", fmt.Sprintf("bytes %d-%d/%d", rng.start, rng.start+rng.length-1, info.Size()))
		}
	}

	// Conditional requests: If-None-Match takes precedence over If-Modified-Since.
	notModified := false
	if ifNoneMatch := req.Header.Get("if-none-match"); ifNoneMatch != "" {
		notModified = isASCII(ifNoneMatch) && etagMatches(ifNoneMatch, etag)
	} else if ifModifiedSince := req.Header.Get("if-modified-since"); ifModifiedSince != "" {
		notModified = isASCII(ifModifiedSince) && modifiedSince(ifModifiedSince, info.ModTime())
	}
	if notModified {
		_ = file.Close()
		return httpx.NotModified(header)
	}

	if status == 206 {
		if _, err := file.Seek(start, 0); err != nil {
			_ = file.Close()
			return nil
		}
	}
	return &httpx.Response{StatusCode: status, Header: header, Body: &fileBody{file: file, length: length}}
}

// isASCII reports whether the header value is pure ASCII; the reference
// reads header values as strings and rejects the rest.
func isASCII(value string) bool {
	for i := 0; i < len(value); i++ {
		if value[i] >= 0x80 {
			return false
		}
	}
	return true
}

// etagMatches reports whether an If-None-Match header matches the ETag. The
// whole value "*" matches any entity; otherwise each item is compared weakly.
func etagMatches(header, etag string) bool {
	if header == "*" {
		return true
	}
	for _, candidate := range strings.Split(header, ",") {
		candidate = strings.TrimSpace(candidate)
		candidate = strings.TrimPrefix(candidate, "W/")
		if candidate == etag {
			return true
		}
	}
	return false
}

// modifiedSince reports whether the file was not modified after the given
// time. An unparseable date means the file is served.
func modifiedSince(header string, modTime time.Time) bool {
	when, err := parseHTTPDate(header)
	if err != nil {
		return false
	}
	return !modTime.Truncate(time.Second).After(when)
}

// byteRange is a single satisfiable byte range.
type byteRange struct {
	start  int64
	length int64
}

// parseRange parses a Range header against a file size, following the
// reference's parser: the header must start with "bytes=", every spec must be
// well formed and the first satisfiable one is used. It returns nil when the
// selected range covers the whole file, and ok=false for a malformed or
// unsatisfiable header.
func parseRange(header string, size int64) (rng *byteRange, ok bool) {
	const prefix = "bytes="
	if !strings.HasPrefix(header, prefix) {
		return nil, false
	}
	var selected *byteRange
	for _, spec := range strings.Split(strings.TrimPrefix(header, prefix), ",") {
		spec = strings.Trim(spec, " \t")
		if spec == "" {
			continue
		}
		dash := strings.IndexByte(spec, '-')
		if dash < 0 {
			return nil, false
		}
		first := strings.Trim(spec[:dash], " \t")
		last := strings.Trim(spec[dash+1:], " \t")
		if first == "" {
			// Suffix range: the last n bytes.
			if last == "" {
				return nil, false
			}
			n, err := strconv.ParseUint(last, 10, 64)
			if err != nil {
				return nil, false
			}
			if n == 0 {
				// A zero suffix selects nothing.
				continue
			}
			if n >= uint64(size) {
				if selected == nil {
					selected = &byteRange{start: 0, length: size}
				}
				continue
			}
			if selected == nil {
				selected = &byteRange{start: size - int64(n), length: int64(n)}
			}
			continue
		}
		start, err := strconv.ParseUint(first, 10, 64)
		if err != nil {
			return nil, false
		}
		if last == "" {
			if start >= uint64(size) {
				continue
			}
			if selected == nil {
				selected = &byteRange{start: int64(start), length: size - int64(start)}
			}
			continue
		}
		end, err := strconv.ParseUint(last, 10, 64)
		if err != nil {
			return nil, false
		}
		if end < start {
			return nil, false
		}
		if start >= uint64(size) {
			continue
		}
		if end >= uint64(size) {
			end = uint64(size) - 1
		}
		if selected == nil {
			selected = &byteRange{start: int64(start), length: int64(end) - int64(start) + 1}
		}
	}
	if selected == nil {
		// No spec overlapped the file.
		return nil, false
	}
	if selected.start == 0 && selected.length == size {
		// The whole file is not a partial response.
		return nil, true
	}
	return selected, true
}
