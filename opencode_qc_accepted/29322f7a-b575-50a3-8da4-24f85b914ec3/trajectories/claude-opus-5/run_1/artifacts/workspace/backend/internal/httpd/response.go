// SPDX-FileCopyrightText: 2023-2026 Sayantan Santra <sayantan.santra689@gmail.com>
// SPDX-License-Identifier: MIT

package httpd

import (
	"strconv"
	"strings"
)

// Response is a complete HTTP response, built in memory.
type Response struct {
	Status int
	Header Header
	Body   []byte

	// NoContentLength omits the content-length header (304 responses).
	NoContentLength bool
	// Chunked sends the body with chunked transfer coding instead of a
	// content-length header.
	Chunked bool
	// IdentityEncoding marks a body that must not be compressed and whose
	// content coding is reported as identity.
	IdentityEncoding bool
	// Close adds a "connection: close" header and closes the connection.
	Close bool
	// closeSilent closes the connection without announcing it.
	closeSilent bool
	// keepOpen announces a close but leaves the socket to time out, which is
	// what the original server does when it gives up on a payload.
	keepOpen bool
}

// NewResponse builds a response with the given status and no headers.
func NewResponse(status int) *Response {
	return &Response{Status: status}
}

// Text builds a response with a body and an explicit content type. An empty
// content type means no content-type header is sent, matching the original
// server's responses that pass a body without a type.
func Text(status int, contentType, body string) *Response {
	r := &Response{Status: status, Body: []byte(body)}
	if contentType != "" {
		r.Header.Add("content-type", contentType)
	}
	return r
}

// JSON builds an application/json response from already encoded bytes.
func JSON(status int, body []byte) *Response {
	r := &Response{Status: status, Body: body}
	r.Header.Add("content-type", "application/json")
	return r
}

// reasonPhrases are the canonical reason phrases used by the original server.
var reasonPhrases = map[int]string{
	100: "Continue",
	200: "OK",
	201: "Created",
	204: "No Content",
	206: "Partial Content",
	301: "Moved Permanently",
	302: "Found",
	303: "See Other",
	304: "Not Modified",
	307: "Temporary Redirect",
	308: "Permanent Redirect",
	400: "Bad Request",
	401: "Unauthorized",
	403: "Forbidden",
	404: "Not Found",
	405: "Method Not Allowed",
	406: "Not Acceptable",
	409: "Conflict",
	412: "Precondition Failed",
	413: "Payload Too Large",
	416: "Range Not Satisfiable",
	431: "Request Header Fields Too Large",
	500: "Internal Server Error",
	501: "Not Implemented",
}

func reason(status int) string {
	if r, ok := reasonPhrases[status]; ok {
		return r
	}
	return "<unknown status code>"
}

// encodeHead serialises the status line and headers. minor is the HTTP minor
// version to use in the status line.
func (r *Response) encodeHead(minor int, keepAlive bool) []byte {
	var b strings.Builder
	b.WriteString("HTTP/1.")
	b.WriteString(strconv.Itoa(minor))
	b.WriteString(" ")
	b.WriteString(strconv.Itoa(r.Status))
	b.WriteString(" ")
	b.WriteString(reason(r.Status))
	b.WriteString("\r\n")
	if r.Chunked {
		b.WriteString("transfer-encoding: chunked\r\n")
	} else if !r.NoContentLength {
		b.WriteString("content-length: ")
		b.WriteString(strconv.Itoa(len(r.Body)))
		b.WriteString("\r\n")
	}
	if r.Close {
		b.WriteString("connection: close\r\n")
	} else if minor == 0 && keepAlive {
		b.WriteString("connection: keep-alive\r\n")
	}
	for _, f := range r.Header {
		b.WriteString(strings.ToLower(f.Name))
		b.WriteString(": ")
		b.WriteString(f.Value)
		b.WriteString("\r\n")
	}
	b.WriteString("date: ")
	b.WriteString(httpDate())
	b.WriteString("\r\n\r\n")
	return []byte(b.String())
}
