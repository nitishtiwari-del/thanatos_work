// SPDX-FileCopyrightText: 2023-2026 Sayantan Santra <sayantan.santra689@gmail.com>
// SPDX-License-Identifier: MIT

// Package static serves files from a directory the way the original server's
// file service does.
package static

import (
	"errors"
	"fmt"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/SinTan1729/chhoto-url/backend/internal/httpd"
)

// methodNotAllowedBody is the reply to a method the file service rejects.
const methodNotAllowedBody = "Request did not meet this resource's requirements."

// Files serves a directory under a mount path.
type Files struct {
	// Prefix is the mount path without its trailing slash.
	Prefix string
	// Dir is the directory served, canonicalised at startup.
	Dir string
	// IndexFile is served for directory requests.
	IndexFile string
}

// NewFiles mounts dir under prefix, canonicalising the directory like the
// original server does on startup.
func NewFiles(prefix, dir, indexFile string) *Files {
	canonical, err := filepath.Abs(dir)
	if err == nil {
		if resolved, err := filepath.EvalSymlinks(canonical); err == nil {
			canonical = resolved
		} else {
			log.Printf("ERROR Specified path is not a directory: %q", dir)
			canonical = dir
		}
	} else {
		canonical = dir
	}
	return &Files{
		Prefix:    strings.TrimRight(prefix, "/"),
		Dir:       canonical,
		IndexFile: indexFile,
	}
}

// Match reports whether path is served by this mount, returning the remaining
// path after the mount point.
func (f *Files) Match(path string) (string, bool) {
	if f.Prefix == "" {
		// the root mount also matches the empty path of an authority-form
		// request target
		return strings.TrimPrefix(path, "/"), path == "" || strings.HasPrefix(path, "/")
	}
	if !strings.HasPrefix(path, f.Prefix) {
		return "", false
	}
	rest := path[len(f.Prefix):]
	if rest == "" {
		return "", true
	}
	if rest[0] != '/' {
		return "", false
	}
	return rest[1:], true
}

// segmentError is the reply to a path the file service refuses to look up.
type segmentError struct {
	message string
}

func (e segmentError) Error() string { return e.message }

// parsePath turns a request path into a relative file system path, applying the
// original's segment rules.
func parsePath(path string) (string, error) {
	var segments []string
	for _, raw := range strings.Split(strings.TrimPrefix(path, "/"), "/") {
		segment := percentDecode(raw)
		switch {
		case strings.ContainsRune(segment, '/'):
			return "", badChar('/')
		case segment == "..":
			if len(segments) > 0 {
				segments = segments[:len(segments)-1]
			}
		case strings.HasPrefix(segment, "."):
			return "", badStart('.')
		case strings.HasPrefix(segment, "*"):
			return "", badStart('*')
		case strings.HasSuffix(segment, ":"):
			return "", badEnd(':')
		case strings.HasSuffix(segment, ">"):
			return "", badEnd('>')
		case strings.HasSuffix(segment, "<"):
			return "", badEnd('<')
		case segment == "":
			continue
		default:
			segments = append(segments, segment)
		}
	}
	return filepath.Join(segments...), nil
}

func badStart(c rune) error {
	return segmentError{fmt.Sprintf("segment started with invalid character: ('%c')", c)}
}

func badEnd(c rune) error {
	return segmentError{fmt.Sprintf("segment ended with invalid character: ('%c')", c)}
}

func badChar(c rune) error {
	return segmentError{fmt.Sprintf("segment contained invalid character ('%c')", c)}
}

// percentDecode decodes the percent escapes left in a path segment.
func percentDecode(segment string) string {
	if !strings.Contains(segment, "%") {
		return segment
	}
	var out []byte
	for i := 0; i < len(segment); i++ {
		if segment[i] != '%' || i+2 >= len(segment) {
			out = append(out, segment[i])
			continue
		}
		hi, ok1 := hexValue(segment[i+1])
		lo, ok2 := hexValue(segment[i+2])
		if !ok1 || !ok2 {
			out = append(out, segment[i])
			continue
		}
		out = append(out, hi<<4|lo)
		i += 2
	}
	return string(out)
}

func hexValue(c byte) (byte, bool) {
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

// Serve answers a request for a file below the mount point. A nil response
// means the request has to be handed to the default service.
func (f *Files) Serve(req *httpd.Request, tail string) *httpd.Response {
	if req.Method != "GET" && req.Method != "HEAD" {
		return httpd.Text(405, "text/plain; charset=utf-8", methodNotAllowedBody)
	}
	relative, err := parsePath(tail)
	if err != nil {
		return httpd.Text(400, "text/plain; charset=utf-8", err.Error())
	}
	path := filepath.Join(f.Dir, relative)
	info, err := os.Stat(path)
	if err != nil {
		return nil
	}
	if info.IsDir() {
		if f.IndexFile == "" {
			return nil
		}
		path = filepath.Join(path, f.IndexFile)
		info, err = os.Stat(path)
		if err != nil || info.IsDir() {
			return nil
		}
	}
	resp, err := ServeFile(req, path, info)
	if err != nil {
		return nil
	}
	return resp
}

// ServeFile builds the response for a single file, handling conditional
// requests and byte ranges.
func ServeFile(req *httpd.Request, path string, info fs.FileInfo) (*httpd.Response, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	size := int64(len(data))
	contentType := preferUTF8(contentType(path))
	filename := filepath.Base(path)

	resp := httpd.NewResponse(200)
	resp.Header.Add("content-type", contentType)
	resp.Header.Add("content-disposition", contentDisposition(contentType, filename))
	lastModified := info.ModTime()
	resp.Header.Add("last-modified", httpd.FormatHTTPDate(lastModified))
	tag := etag(info, size)
	resp.Header.Add("etag", tag)
	resp.Header.Add("accept-ranges", "bytes")

	preconditionFailed := false
	switch {
	case !anyMatch(tag, req):
		preconditionFailed = true
	case req.Header.Has("If-Match"):
		// an entity tag decided it, so the date is not looked at
	default:
		if since, ok := parseHTTPDate(req.Header.Value("If-Unmodified-Since")); ok {
			preconditionFailed = lastModified.Unix() > since.Unix()
		}
	}
	notModified := false
	switch {
	case !noneMatch(tag, req):
		notModified = true
	case req.Header.Has("If-None-Match"):
		// an entity tag decided it, so the date is not looked at
	default:
		if since, ok := parseHTTPDate(req.Header.Value("If-Modified-Since")); ok {
			notModified = lastModified.Unix() <= since.Unix()
		}
	}

	offset, length := int64(0), size
	if rangeHeader, ok := req.Header.Get("Range"); ok {
		ranges, err := parseRange(rangeHeader, size)
		if err != nil || len(ranges) == 0 {
			resp.Status = 416
			resp.Header.Add("content-range", fmt.Sprintf("bytes */%d", size))
			resp.Body = nil
			return resp, nil
		}
		offset, length = ranges[0].start, ranges[0].length
		// partial content must not be touched by the compression middleware
		resp.IdentityEncoding = true
		resp.Header.Add("content-range",
			fmt.Sprintf("bytes %d-%d/%d", offset, offset+length-1, size))
	}

	switch {
	case preconditionFailed:
		resp.Status = 412
		resp.Body = nil
		return resp, nil
	case notModified:
		resp.Status = 304
		resp.Body = nil
		resp.NoContentLength = true
		return resp, nil
	}

	resp.Body = data[offset : offset+length]
	if offset != 0 || length != size {
		resp.Status = 206
	}
	return resp, nil
}

// NotFoundError builds the reply used when a file cannot be opened at all.
func NotFoundError(err error) *httpd.Response {
	message := "No such file or directory (os error 2)"
	var errno syscall.Errno
	if errors.As(err, &errno) && !errors.Is(err, os.ErrNotExist) {
		message = fmt.Sprintf("%s (os error %d)", capitalise(errno.Error()), int(errno))
	}
	return httpd.Text(404, "text/plain; charset=utf-8", message)
}

func capitalise(s string) string {
	if s == "" {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}

// etag renders the entity tag for a file: inode, size and modification time.
func etag(info fs.FileInfo, size int64) string {
	var ino uint64
	if stat, ok := info.Sys().(*syscall.Stat_t); ok {
		ino = uint64(stat.Ino)
	}
	mtime := info.ModTime()
	return fmt.Sprintf("\"%x:%x:%x:%x\"", ino, size, mtime.Unix(), mtime.Nanosecond())
}

// contentDisposition renders the content-disposition header for a file name.
func contentDisposition(contentType, filename string) string {
	var sb strings.Builder
	sb.WriteString(dispositionType(contentType))
	sb.WriteString("; filename=\"")
	sb.WriteString(strings.ReplaceAll(strings.ReplaceAll(filename, "\\", "\\\\"), "\"", "\\\""))
	sb.WriteString("\"")
	if !isASCII(filename) {
		sb.WriteString("; filename*=UTF-8''")
		sb.WriteString(encodeExtendedValue(filename))
	}
	return sb.String()
}

func isASCII(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] > 0x7F {
			return false
		}
	}
	return true
}

// encodeExtendedValue percent-encodes a file name for the filename* parameter.
func encodeExtendedValue(s string) string {
	const unreserved = "!#$&+.^_`|~"
	var sb strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c >= 'a' && c <= 'z', c >= 'A' && c <= 'Z', c >= '0' && c <= '9',
			strings.IndexByte(unreserved, c) >= 0:
			sb.WriteByte(c)
		default:
			sb.WriteString(fmt.Sprintf("%%%02X", c))
		}
	}
	return sb.String()
}

// entityTagItems splits an if-match or if-none-match header into tags,
// silently dropping the items that do not parse.
func entityTagItems(value string) []string {
	var items []string
	for _, raw := range strings.Split(value, ",") {
		item := strings.TrimSpace(raw)
		if item == "" {
			continue
		}
		body := strings.TrimPrefix(item, "W/")
		if len(body) < 2 || !strings.HasPrefix(body, "\"") || !strings.HasSuffix(body, "\"") {
			continue
		}
		items = append(items, item)
	}
	return items
}

// anyMatch implements the if-match check.
func anyMatch(tag string, req *httpd.Request) bool {
	value, ok := req.Header.Get("If-Match")
	if !ok {
		return true
	}
	if strings.TrimSpace(value) == "*" {
		return true
	}
	for _, item := range entityTagItems(value) {
		// if-match uses strong comparison, so weak tags never match
		if !strings.HasPrefix(item, "W/") && item == tag {
			return true
		}
	}
	return false
}

// noneMatch implements the if-none-match check.
func noneMatch(tag string, req *httpd.Request) bool {
	value, ok := req.Header.Get("If-None-Match")
	if !ok {
		return true
	}
	if strings.TrimSpace(value) == "*" {
		return false
	}
	for _, item := range entityTagItems(value) {
		// if-none-match uses weak comparison
		if strings.TrimPrefix(item, "W/") == strings.TrimPrefix(tag, "W/") {
			return false
		}
	}
	return true
}

// parseHTTPDate parses the three date formats HTTP allows, as strictly as the
// original server does: the weekday has to match the date.
func parseHTTPDate(value string) (time.Time, bool) {
	if value == "" {
		return time.Time{}, false
	}
	for _, layout := range []string{
		"Mon, 02 Jan 2006 15:04:05 GMT",
		"Monday, 02-Jan-06 15:04:05 GMT",
		"Mon Jan _2 15:04:05 2006",
	} {
		parsed, err := time.Parse(layout, value)
		if err != nil {
			continue
		}
		if !strings.HasPrefix(value, parsed.Format("Mon")) &&
			!strings.HasPrefix(value, parsed.Format("Monday")) {
			continue
		}
		return parsed, true
	}
	return time.Time{}, false
}

type byteRange struct {
	start  int64
	length int64
}

// parseRange parses a range header against the resource size.
func parseRange(header string, size int64) ([]byteRange, error) {
	const prefix = "bytes="
	if header == "" {
		return nil, nil
	}
	if !strings.HasPrefix(header, prefix) {
		return nil, errors.New("invalid range header")
	}
	noOverlap := false
	var ranges []byteRange
	for _, raw := range strings.Split(header[len(prefix):], ",") {
		spec := strings.TrimSpace(raw)
		if spec == "" {
			continue
		}
		startStr, endStr, ok := strings.Cut(spec, "-")
		if !ok {
			return nil, errors.New("invalid range spec")
		}
		startStr = strings.TrimSpace(startStr)
		endStr = strings.TrimSpace(endStr)
		if startStr == "" {
			length, err := strconv.ParseInt(endStr, 10, 64)
			if err != nil || length <= 0 {
				return nil, errors.New("invalid suffix range")
			}
			if length > size {
				length = size
			}
			ranges = append(ranges, byteRange{start: size - length, length: length})
			continue
		}
		start, err := strconv.ParseInt(startStr, 10, 64)
		if err != nil || start < 0 {
			return nil, errors.New("invalid range start")
		}
		if start >= size {
			noOverlap = true
			continue
		}
		length := size - start
		if endStr != "" {
			end, err := strconv.ParseInt(endStr, 10, 64)
			if err != nil || end < 0 {
				return nil, errors.New("invalid range end")
			}
			if end >= size {
				end = size - 1
			}
			length = end - start + 1
		}
		if length <= 0 {
			return nil, errors.New("empty range")
		}
		ranges = append(ranges, byteRange{start: start, length: length})
	}
	if noOverlap && len(ranges) == 0 {
		return nil, errors.New("no overlapping range")
	}
	return ranges, nil
}
