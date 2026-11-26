// SPDX-FileCopyrightText: 2023-2026 Sayantan Santra <sayantan.santra689@gmail.com>
// SPDX-License-Identifier: MIT

package httpx

import "time"

// Protocol limits and messages, matching the reference implementation.
const (
	// maxHeaders is the maximum number of header fields per request.
	maxHeaders = 96
	// maxPayloadSize is the maximum request body size accepted by the
	// payload reader before it reports an overflow.
	maxPayloadSize = 262144
	// requestTimeout is how long the first request on a connection may
	// take to arrive.
	requestTimeout = 5 * time.Second
	// PayloadLimitError is the body of a 413 response.
	PayloadLimitError = "payload reached size limit"
	// PayloadIncompleteError is the body of the payload error returned
	// when a body ends before it is complete.
	PayloadIncompleteError = "payload reached EOF before completing: None"
	// EncodingError is the body of a 400 caused by an undecodable body.
	EncodingError = "Can not decode body"
	// SupportedEncodings is the body of a 406 response from the
	// compressor.
	SupportedEncodings = "br, gzip, deflate, zstd"
)
