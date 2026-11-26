// SPDX-FileCopyrightText: 2023-2026 Sayantan Santra <sayantan.santra689@gmail.com>
// SPDX-License-Identifier: MIT

package httpd

import (
	"bufio"
	"errors"
	"io"
	"net"
	"strconv"
	"sync"
	"time"
)

// Handler turns a request into a response.
type Handler func(*Request) *Response

// keepAliveTimeout is how long an idle connection is kept open, matching the
// original server's default.
const keepAliveTimeout = 5 * time.Second

// Server serves HTTP/1.x on a listener.
type Server struct {
	Handler Handler
}

// Serve accepts connections until the listener is closed.
func (s *Server) Serve(ln net.Listener) error {
	for {
		conn, err := ln.Accept()
		if err != nil {
			var ne net.Error
			if errors.As(err, &ne) && ne.Timeout() {
				continue
			}
			return err
		}
		go s.serveConn(conn)
	}
}

func (s *Server) serveConn(conn net.Conn) {
	defer conn.Close()
	br := bufio.NewReaderSize(conn, 16384)
	bw := bufio.NewWriterSize(conn, 16384)
	for {
		if err := conn.SetReadDeadline(time.Now().Add(keepAliveTimeout)); err != nil {
			return
		}
		req, err := ReadRequest(br)
		if err != nil {
			var pe parseError
			if errors.As(err, &pe) {
				resp := NewResponse(pe.status)
				resp.Close = true
				writeResponse(bw, req, resp, 1)
				bw.Flush()
			}
			return
		}
		if err := conn.SetReadDeadline(time.Now().Add(keepAliveTimeout)); err != nil {
			return
		}
		if req.expect100 && req.HasBody {
			bw.WriteString("HTTP/1.1 100 Continue\r\n\r\n")
			bw.Flush()
		}
		resp := s.Handler(req)
		keepAlive := req.KeepAlive()
		if !req.BodyConsumed() {
			// the payload was left unread, so the connection cannot be reused
			resp.Close = true
			keepAlive = false
		}
		if resp.Close || resp.closeSilent {
			keepAlive = false
		}
		if !keepAlive && req.Minor == 1 && !resp.closeSilent {
			resp.Close = true
		}
		if req.Method == "CONNECT" {
			// tunnelling is not supported: the client is told that the
			// connection ends, but the socket is left to time out
			resp.Close = true
			resp.keepOpen = true
		}
		if !keepAlive && !resp.keepOpen {
			// let the client finish sending before the socket goes away
			req.Drain()
		}
		writeResponse(bw, req, resp, req.Minor)
		if err := bw.Flush(); err != nil {
			return
		}
		if resp.keepOpen {
			// no further requests are served, but the socket is left for the
			// keep-alive timeout to reap
			if err := conn.SetReadDeadline(time.Now().Add(keepAliveTimeout)); err != nil {
				return
			}
			io.Copy(io.Discard, conn)
			return
		}
		if !keepAlive {
			return
		}
	}
}

func writeResponse(bw *bufio.Writer, req *Request, resp *Response, minor int) {
	explicitKA := req != nil && minor == 0 && req.explicitKeepAlive()
	bw.Write(resp.encodeHead(minor, explicitKA))
	if req != nil && req.Method == "HEAD" {
		return
	}
	if resp.Chunked && minor == 1 {
		if len(resp.Body) > 0 {
			bw.WriteString(strconv.FormatInt(int64(len(resp.Body)), 16))
			bw.WriteString("\r\n")
			bw.Write(resp.Body)
			bw.WriteString("\r\n")
		}
		bw.WriteString("0\r\n\r\n")
		return
	}
	bw.Write(resp.Body)
}

// PayloadResponse maps a body read error to the response the original server
// sends for it.
func PayloadResponse(err error) *Response {
	switch {
	case errors.Is(err, errPayloadTooLarge):
		r := Text(413, "text/plain; charset=utf-8", errPayloadTooLarge.Error())
		r.Close = true
		r.keepOpen = true
		return r
	default:
		r := Text(400, "text/plain; charset=utf-8", errPayloadIncomplete.Error())
		r.closeSilent = true
		return r
	}
}

var (
	dateMu    sync.Mutex
	dateValue string
	dateSec   int64
)

// httpDate returns the current time formatted for the date header, caching the
// formatted value for a second.
func httpDate() string {
	now := time.Now().Unix()
	dateMu.Lock()
	defer dateMu.Unlock()
	if now != dateSec || dateValue == "" {
		dateSec = now
		dateValue = time.Unix(now, 0).UTC().Format("Mon, 02 Jan 2006 15:04:05 GMT")
	}
	return dateValue
}

// FormatHTTPDate renders a time the way HTTP date headers do.
func FormatHTTPDate(t time.Time) string {
	return t.UTC().Format("Mon, 02 Jan 2006 15:04:05 GMT")
}
