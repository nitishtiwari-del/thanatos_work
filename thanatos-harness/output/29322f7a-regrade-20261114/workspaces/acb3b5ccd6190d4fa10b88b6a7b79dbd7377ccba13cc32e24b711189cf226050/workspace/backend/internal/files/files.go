// SPDX-FileCopyrightText: 2023-2026 Sayantan Santra <sayantan.santra689@gmail.com>
// SPDX-License-Identifier: MIT

// Package files serves static files the way the original does through
// actix-files: it resolves the request tail below a mount point, appends the
// index file to directory requests, and writes the headers, the conditional
// replies and the ranges exactly as NamedFile does.
package files

import (
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	"chhoto-url/internal/httpx"
)

// NotFoundHandler produces the reply for a request the file service cannot
// serve; in the original it is the application's default service, which sees
// the same request.
type NotFoundHandler func(*httpx.Request) *httpx.Response

// Service serves one directory under its mount point, which the router hands
// it the tail of the request path for.
type Service struct {
	root     string // the directory the mount point is served from
	index    string // appended to a directory request, "" for none
	notFound NotFoundHandler
}

// New creates a service for a directory, serving index as a directory index.
func New(root, index string, notFound NotFoundHandler) *Service {
	return &Service{root: root, index: index, notFound: notFound}
}

// Serve resolves the tail of the request path and writes the reply for the file
// it names.
func (s *Service) Serve(req *httpx.Request) *httpx.Response {
	// A request the file service cannot serve by its method is answered before
	// the file is even looked for, the way actix-files does.
	if req.Method != "GET" && req.Method != "HEAD" {
		return httpx.NewPlain(405, "Request did not meet this resource's requirements.")
	}
	target, bad := s.resolve(req.Tail)
	if bad != "" {
		return httpx.NewPlain(400, bad)
	}
	info, err := os.Stat(target)
	if err == nil && info.IsDir() {
		// A directory is answered with its index file, but only when the request
		// path ends with a slash; without one the request falls through to the
		// fallback, even if the index file exists.
		if s.index == "" || !strings.HasSuffix(req.Path, "/") {
			return s.notFound(req)
		}
		target = filepath.Join(target, s.index)
		info, err = os.Stat(target)
	}
	if err != nil {
		// Every failure, including an unreadable file, is handed to the
		// fallback, which is what actix-files does.
		return s.notFound(req)
	}
	if info.IsDir() {
		return s.notFound(req)
	}
	return serveFile(req, target, 200, s.notFound)
}

// resolve turns the tail below the mount point into a path inside the root
// directory. The raw tail is split on its slashes and each segment is decoded
// on its own, which is why an encoded slash inside a segment is rejected while
// an encoded dot-dot is still popped.
func (s *Service) resolve(tail string) (string, string) {
	var segments []string
	for _, raw := range strings.Split(tail, "/") {
		segment := percentDecode(raw)
		switch {
		case segment == "":
			continue
		case segment == "..":
			if len(segments) > 0 {
				segments = segments[:len(segments)-1]
			}
		case strings.Contains(segment, "/"):
			return "", "segment contained invalid character ('/')"
		case strings.HasPrefix(segment, "."):
			return "", "segment started with invalid character: ('.')"
		case strings.HasPrefix(segment, "*"):
			return "", "segment started with invalid character: ('*')"
		default:
			segments = append(segments, segment)
		}
	}
	if len(segments) == 0 {
		return s.root, ""
	}
	return filepath.Join(append([]string{s.root}, segments...)...), ""
}

// percentDecode decodes percent escapes, leaving invalid ones as they are.
func percentDecode(s string) string {
	if !strings.Contains(s, "%") {
		return s
	}
	var sb strings.Builder
	sb.Grow(len(s))
	for i := 0; i < len(s); {
		if s[i] == '%' && i+2 < len(s) && isHex(s[i+1]) && isHex(s[i+2]) {
			sb.WriteByte(hexVal(s[i+1])<<4 | hexVal(s[i+2]))
			i += 3
			continue
		}
		sb.WriteByte(s[i])
		i++
	}
	return sb.String()
}

// isHex reports whether c is a hexadecimal digit.
func isHex(c byte) bool {
	return c >= '0' && c <= '9' || c >= 'a' && c <= 'f' || c >= 'A' && c <= 'F'
}

// hexVal returns the value of a hexadecimal digit.
func hexVal(c byte) byte {
	switch {
	case c >= '0' && c <= '9':
		return c - '0'
	case c >= 'a' && c <= 'f':
		return c - 'a' + 10
	default:
		return c - 'A' + 10
	}
}

// file holds everything a reply is built from, like actix-files' NamedFile.
type file struct {
	name        string
	size        int64
	modTime     time.Time
	mtimeSec    int64
	mtimeNsec   int64
	inode       uint64
	contentType string
	content     []byte
	// unreadable marks a file whose content could not be read, like a
	// directory, which the original answers with headers only.
	unreadable bool
}

// openFile reads a file and gathers what a reply needs.
func openFile(path string) (*file, error) {
	f := &file{name: path[strings.LastIndexByte(path, '/')+1:], contentType: mimeOf(path)}
	data, err := os.ReadFile(path)
	if err != nil {
		var errno syscall.Errno
		if errors.As(err, &errno) && errno == syscall.EISDIR {
			// A directory opens but cannot be read.
			info, statErr := os.Stat(path)
			if statErr == nil {
				f.fill(info)
				f.unreadable = true
				return f, nil
			}
		}
		return nil, err
	}
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	f.fill(info)
	f.content = data
	return f, nil
}

// fill records the metadata of the file.
func (f *file) fill(info os.FileInfo) {
	f.size = info.Size()
	f.modTime = info.ModTime()
	f.mtimeSec = info.ModTime().Unix()
	f.mtimeNsec = int64(info.ModTime().Nanosecond())
	if st, ok := info.Sys().(*syscall.Stat_t); ok {
		f.inode = st.Ino
		f.mtimeSec = st.Mtim.Sec
		f.mtimeNsec = st.Mtim.Nsec
	}
}

// serveFile writes the reply for a file, with the status the caller asks for.
// A file that cannot be opened at all is answered by the fallback, which is
// what the default service of the original does.
func serveFile(req *httpx.Request, path string, status int, notFound NotFoundHandler) *httpx.Response {
	f, err := openFile(path)
	if err != nil {
		if notFound != nil {
			return notFound(req)
		}
		return openError(err)
	}
	return f.respond(req, status)
}

// ServeNamedFile writes the reply for a file with the status the caller asks
// for, applying conditional requests and ranges to it the way the original's
// default service does: the file reply is built first and the caller's status
// replaces whatever the file itself chose, so a ranged or conditional request
// still answers with the caller's status.
func ServeNamedFile(req *httpx.Request, path string, status int) *httpx.Response {
	f, err := openFile(path)
	if err != nil {
		return openError(err)
	}
	resp := f.respond(req, 200)
	resp.Status = status
	resp.Reason = httpx.Reason(status)
	return resp
}

// openError renders the error of opening a file as a reply.
func openError(err error) *httpx.Response {
	var errno syscall.Errno
	if errors.As(err, &errno) {
		switch errno {
		case syscall.ENOENT:
			return httpx.NewPlain(404, "No such file or directory (os error 2)")
		case syscall.EACCES:
			return httpx.NewPlain(403, "Permission denied (os error 13)")
		}
	}
	return httpx.NewPlain(500, err.Error())
}

// dispositionValue renders the content-disposition header value.
func (f *file) dispositionValue() string {
	kind := "attachment"
	if dispositionKind(f.contentType) == "inline" {
		kind = "inline"
	}
	return kind + `; filename="` + strings.ReplaceAll(f.name, `"`, `\"`) + `"`
}

// etagValue renders the etag the original derives from the file.
func (f *file) etagValue() string {
	return `"` + strconv.FormatUint(f.inode, 16) + ":" +
		strconv.FormatInt(f.size, 16) + ":" +
		strconv.FormatInt(f.mtimeSec, 16) + ":" +
		strconv.FormatInt(f.mtimeNsec, 16) + `"`
}

// respond writes the reply for the file.
func (f *file) respond(req *httpx.Request, status int) *httpx.Response {
	resp := httpx.NewResponse(status, nil)
	resp.SetHeader("etag", f.etagValue())
	resp.AddHeader("last-modified", httpx.Time(f.modTime))
	resp.AddHeader("accept-ranges", "bytes")
	resp.AddHeader("content-type", f.contentType)
	resp.AddHeader("content-disposition", f.dispositionValue())

	// A failing If-Match answers the request before anything else, with the
	// file's headers and no body at all.
	if f.preconditionFailed(req) {
		resp.Status = 412
		resp.Reason = httpx.Reason(412)
		resp.SetHeader("content-length", "0")
		return resp
	}

	if !req.Has("Range") {
		if f.notModified(req) {
			return f.replyNotModified(resp)
		}
		resp.SetHeader("content-length", strconv.FormatInt(f.size, 10))
		if f.unreadable {
			resp.Truncated = true
			return resp
		}
		resp.Body = f.content
		return resp
	}
	rng, hasRange := parseRange(req.Get("Range"), f.size)
	if !hasRange {
		resp.Status = 416
		resp.Reason = httpx.Reason(416)
		resp.SetHeader("content-length", "0")
		resp.AddHeader("content-range", "bytes */"+strconv.FormatInt(f.size, 10))
		if f.notModified(req) {
			return f.replyNotModified(resp)
		}
		if f.unreadable {
			resp.Truncated = true
		}
		return resp
	}
	resp.SetHeader("content-length", strconv.FormatUint(rng.length, 10))
	resp.AddHeader("content-range", "bytes "+strconv.FormatUint(rng.start, 10)+"-"+
		strconv.FormatUint(rng.start+rng.length-1, 10)+"/"+strconv.FormatInt(f.size, 10))
	if rng.start != 0 || rng.length != uint64(f.size) {
		resp.Status = 206
		resp.Reason = httpx.Reason(206)
	}
	// A reply for a range is never re-compressed; the original marks the
	// encoding it used when the client offered any.
	if req.Get("Accept-Encoding") != "" {
		resp.AddHeader("content-encoding", "identity")
	}
	if f.notModified(req) {
		return f.replyNotModified(resp)
	}
	if f.unreadable {
		resp.Truncated = true
		return resp
	}
	resp.Body = f.content[rng.start : rng.start+rng.length]
	return resp
}

// replyNotModified turns the reply into a 304, keeping the range header the
// original already added but dropping the length and the encoding; a 304 never
// carries a content-length at all.
func (f *file) replyNotModified(resp *httpx.Response) *httpx.Response {
	resp.Status = 304
	resp.Reason = httpx.Reason(304)
	resp.UnsetHeader("content-length")
	resp.UnsetHeader("content-encoding")
	resp.DropContentLength()
	if f.unreadable {
		resp.Truncated = true
	}
	return resp
}

// notModified decides whether the request may be answered with 304. A present
// If-None-Match header decides on its own, comparing its etags weakly; without
// one, the modification time and an If-Modified-Since header are compared.
func (f *file) notModified(req *httpx.Request) bool {
	if inm := req.Get("If-None-Match"); inm != "" {
		if strings.TrimSpace(inm) == "*" {
			return true
		}
		return etagListed(inm, f.etagValue(), true)
	}
	ims := req.Get("If-Modified-Since")
	if ims == "" {
		return false
	}
	if t, ok := httpx.ParseTime(ims); ok {
		return !f.modTime.Truncate(time.Second).After(t)
	}
	return false
}

// preconditionFailed decides whether the request fails its If-Match, which the
// original compares strongly: a list without the file's etag fails, and so does
// a weak etag and an empty header.
func (f *file) preconditionFailed(req *httpx.Request) bool {
	if !req.Has("If-Match") {
		return false
	}
	im := req.Get("If-Match")
	if strings.TrimSpace(im) == "*" {
		return false
	}
	return !etagListed(im, f.etagValue(), false)
}

// etagListed reports whether the etag appears in a comma separated list of
// etags. The weak comparison accepts the W/ form of the file's etag, the strong
// one does not; a header that holds nothing that parses never matches.
func etagListed(header, etag string, weak bool) bool {
	for _, candidate := range strings.Split(header, ",") {
		candidate = strings.TrimSpace(candidate)
		if weak && strings.HasPrefix(candidate, "W/") {
			candidate = strings.TrimSpace(candidate[2:])
		}
		if candidate == etag {
			return true
		}
	}
	return false
}

// rangeSpec is one parsed range.
type rangeSpec struct {
	start       uint64
	length      uint64
	satisfiable bool
}

// parseRange parses the first range of a Range header for a file of the given
// size. The second result reports whether a range applies at all: the original
// answers a header it cannot read a range from, including an empty one, with
// 416, so anything that is not a usable range is invalid. A list of ranges
// holds the first one that is inside the file; specs that are empty, and
// ranges that name no byte of the file, are skipped instead of invalidating
// the list, while a spec that does not parse at all invalidates all of it.
func parseRange(header string, size int64) (rng rangeSpec, ok bool) {
	header = strings.TrimSpace(header)
	if header == "" {
		return rangeSpec{}, false
	}
	const prefix = "bytes="
	if !strings.HasPrefix(header, prefix) {
		return rangeSpec{}, false
	}
	// Every spec must parse, even the ones after the range that is served: a
	// single spec that does not parse invalidates the whole list.
	var first rangeSpec
	for _, raw := range strings.Split(header[len(prefix):], ",") {
		if strings.TrimSpace(raw) == "" {
			continue
		}
		r, valid := parseRangeSpec(raw, size)
		if !valid {
			return rangeSpec{}, false
		}
		if !r.satisfiable {
			continue
		}
		if !first.satisfiable {
			first = r
		}
	}
	if !first.satisfiable {
		return rangeSpec{}, false
	}
	return first, true
}

// parseRangeSpec parses one range of a Range header. The second result is
// false when the spec does not parse at all, which makes the whole header
// invalid; a spec that parses but lies outside the file is still a range, only
// an unsatisfiable one.
func parseRangeSpec(raw string, size int64) (rangeSpec, bool) {
	dash := strings.IndexByte(raw, '-')
	if dash < 0 {
		return rangeSpec{}, false
	}
	first, last := strings.TrimSpace(raw[:dash]), strings.TrimSpace(raw[dash+1:])
	if first == "" {
		// A range counted from the end: an empty file, or a length of zero,
		// names no byte of it.
		n, err := strconv.ParseUint(last, 10, 64)
		if err != nil {
			return rangeSpec{}, false
		}
		if n == 0 || size == 0 {
			return rangeSpec{satisfiable: false}, true
		}
		start, length := uint64(0), uint64(size)
		if n < length {
			start, length = length-n, n
		}
		return rangeSpec{start: start, length: length, satisfiable: true}, true
	}
	start, err := strconv.ParseUint(first, 10, 64)
	if err != nil {
		return rangeSpec{}, false
	}
	if start >= uint64(size) {
		return rangeSpec{satisfiable: false}, true
	}
	if last == "" {
		return rangeSpec{start: start, length: uint64(size) - start, satisfiable: true}, true
	}
	end, err := strconv.ParseUint(last, 10, 64)
	if err != nil {
		return rangeSpec{}, false
	}
	// An inverted range does not parse: it invalidates the whole list.
	if end < start {
		return rangeSpec{}, false
	}
	if end >= uint64(size) {
		end = uint64(size) - 1
	}
	return rangeSpec{start: start, length: end - start + 1, satisfiable: true}, true
}
