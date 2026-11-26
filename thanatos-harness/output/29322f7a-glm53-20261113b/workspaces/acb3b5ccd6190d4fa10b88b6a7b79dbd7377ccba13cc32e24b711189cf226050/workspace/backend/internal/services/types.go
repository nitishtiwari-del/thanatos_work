// SPDX-FileCopyrightText: 2023-2026 Sayantan Santra <sayantan.santra689@gmail.com>
// SPDX-License-Identifier: MIT

package services

import (
	"strconv"

	"chhoto-url/internal/database"
	"chhoto-url/internal/jsonx"
)

// dbRow wraps one row of the database for serialisation, mirroring the DBRow
// struct of the original.
type dbRow struct {
	shortlink string
	longlink  string
	hits      int64
	expiry    int64
	notes     string
}

// fromDBRow converts a database row, applying the defaults the original uses
// when a column is null.
func fromDBRow(r database.DBRow) dbRow {
	return dbRow{
		shortlink: r.Shortlink,
		longlink:  r.Longlink,
		hits:      r.Hits,
		expiry:    r.ExpiryOrDefault(),
		notes:     r.NotesOrDefault(),
	}
}

// marshal renders the row the way serde serialises it.
func (r dbRow) marshal() string {
	var sb builder
	sb.raw(`{"shortlink":`)
	sb.raw(jsonx.Quote(r.shortlink))
	sb.raw(`,"longlink":`)
	sb.raw(jsonx.Quote(r.longlink))
	sb.raw(`,"hits":`)
	sb.raw(strconv.FormatInt(r.hits, 10))
	sb.raw(`,"expiry_time":`)
	sb.raw(strconv.FormatInt(r.expiry, 10))
	sb.raw(`,"notes":`)
	sb.raw(jsonx.Quote(r.notes))
	sb.raw("}")
	return sb.String()
}

// chhotoError carries the distinction the original's error enum makes.
type chhotoError struct {
	Client bool
	Reason string
}

// clientError builds an error the client is responsible for.
func clientError(reason string) *chhotoError {
	return &chhotoError{Client: true, Reason: reason}
}

// serverError is the error the server is responsible for.
var serverError = &chhotoError{}

// asChhotoError converts a database error.
func asChhotoError(e *database.ChhotoError) *chhotoError {
	if e == nil {
		return nil
	}
	if e.Client {
		return clientError(e.Reason)
	}
	return serverError
}

// jsonError renders an error as the JSONResponse the original returns.
func jsonError(err *chhotoError) string {
	var sb builder
	sb.raw(`{"success":false,"error":true,"reason":`)
	sb.raw(jsonx.Quote(err.Reason))
	sb.raw("}")
	return sb.String()
}
