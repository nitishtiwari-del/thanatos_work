// SPDX-FileCopyrightText: 2023-2026 Sayantan Santra <sayantan.santra689@gmail.com>
// SPDX-License-Identifier: MIT

package database

import (
	"database/sql"
	"errors"
	"time"
)

// ClientError is a database failure caused by the request.
type ClientError struct {
	Reason string
}

// Error implements the error interface.
func (e *ClientError) Error() string { return e.Reason }

// ErrServer is an internal database failure.
var ErrServer = errors.New("ServerError")

// DBRow is one row of the urls table as returned to clients.
type DBRow struct {
	Shortlink  string
	Longlink   string
	Hits       int64
	ExpiryTime int64
	Notes      string
}

func nowSec() int64 {
	return time.Now().Unix()
}

// FindURL returns the row for /api/expand, or a ClientError when the
// shortlink does not exist.
func FindURL(db *sql.DB, shortlink string) (DBRow, error) {
	row := db.QueryRow(findURL, sql.Named("short", shortlink), sql.Named("now", nowSec()))
	var out DBRow
	var expiry sql.NullInt64
	var notes sql.NullString
	if err := row.Scan(&out.Longlink, &out.Hits, &expiry, &notes); err != nil {
		return out, &ClientError{Reason: "The shortlink does not exist on the server!"}
	}
	out.ExpiryTime = expiry.Int64
	out.Notes = notes.String
	return out, nil
}

// GetAll returns the requested page of links.
//
// pageAfter is the cursor (a shortlink), pageNo is the 1-based page number,
// pageSize limits the page size and filter is an FTS query. A nil pageAfter
// with a nil pageNo means "everything".
func GetAll(db *sql.DB, pageAfter *string, pageNo, pageSize *int64, filter *string) []DBRow {
	now := nowSec()
	hasCursor := pageAfter != nil
	hasFilter := filter != nil
	paginated := hasCursor || pageNo != nil

	size := int64(-1)
	if pageSize != nil {
		size = *pageSize
	} else if paginated {
		size = 10
	}
	var offset int64
	if pageNo != nil {
		offset = (*pageNo - 1) * size
	}

	var query string
	var args []any
	switch {
	case !hasCursor && !hasFilter:
		query = getAllQueries[0]
		args = []any{sql.Named("now", now), sql.Named("size", size), sql.Named("offset", offset)}
	case hasCursor && !hasFilter:
		query = getAllQueries[1]
		args = []any{sql.Named("now", now), sql.Named("size", size), sql.Named("pos", *pageAfter)}
	case !hasCursor && hasFilter:
		query = getAllQueries[2]
		args = []any{sql.Named("now", now), sql.Named("size", size), sql.Named("offset", offset), sql.Named("filter", *filter)}
	default:
		query = getAllQueries[3]
		args = []any{sql.Named("now", now), sql.Named("size", size), sql.Named("pos", *pageAfter), sql.Named("filter", *filter)}
	}

	rows, err := db.Query(query, args...)
	if err != nil {
		return []DBRow{}
	}
	defer func() { _ = rows.Close() }()

	links := []DBRow{}
	for rows.Next() {
		var row DBRow
		var expiry sql.NullInt64
		var notes sql.NullString
		if err := rows.Scan(&row.Shortlink, &row.Longlink, &row.Hits, &expiry, &notes); err != nil {
			return []DBRow{}
		}
		row.ExpiryTime = expiry.Int64
		row.Notes = notes.String
		links = append(links, row)
	}
	if err := rows.Err(); err != nil {
		return []DBRow{}
	}
	return links
}

// HitUpdate is one pending hit change: an increment, or a reset.
type HitUpdate struct {
	Link  string
	Reset bool
}

// FindAndAddHit resolves a shortlink for a redirect and queues the hit.
func FindAndAddHit(db *sql.DB, shortlink string, hits chan<- HitUpdate) (string, bool) {
	row := db.QueryRow(findLink, sql.Named("short", shortlink), sql.Named("now", nowSec()))
	var longlink string
	if err := row.Scan(&longlink); err != nil {
		return "", false
	}
	hits <- HitUpdate{Link: shortlink}
	return longlink, true
}

// EditLink updates a link. It reports the number of changed rows.
func EditLink(db *sql.DB, shortlink, longlink string, resetHits bool, expiryTime *int64, notes *string, hits chan<- HitUpdate) (int64, error) {
	var hitsValue, expiryValue, notesValue any
	if resetHits {
		hitsValue = int64(0)
	}
	if expiryTime != nil {
		expiryValue = *expiryTime
	}
	if notes != nil {
		notesValue = *notes
	}
	result, err := db.Exec(editLink,
		sql.Named("long", longlink),
		sql.Named("short", shortlink),
		sql.Named("now", nowSec()),
		sql.Named("hits", hitsValue),
		sql.Named("notes", notesValue),
		sql.Named("expiry", expiryValue),
	)
	if err != nil {
		return 0, err
	}
	if resetHits {
		hits <- HitUpdate{Link: shortlink, Reset: true}
	}
	affected, _ := result.RowsAffected()
	return affected, nil
}

// DeleteLink removes a link, reporting whether it existed.
func DeleteLink(db *sql.DB, shortlink string) error {
	result, err := db.Exec(deleteLink, sql.Named("short", shortlink))
	if err != nil {
		return err
	}
	affected, _ := result.RowsAffected()
	if affected == 0 {
		return &ClientError{Reason: "The shortlink was not found, and could not be deleted."}
	}
	return nil
}

// NewURLRequest is one link of an /api/new request body.
type NewURLRequest struct {
	Shortlink   string
	Longlink    string
	ExpiryDelay *int64
	Notes       *string
}

// AddLinkResult is the outcome of one insertion: the shortlink and expiry
// time on success, or an error (a reason, or a server error).
type AddLinkResult struct {
	Shortlink  string
	ExpiryTime int64
	Reason     string
	IsServer   bool
}

// IndexedRequest pairs a request with its position in the input array.
type IndexedRequest struct {
	Index int
	Req   NewURLRequest
}

// IndexedResult pairs a result with its position in the input array.
type IndexedResult struct {
	Index int
	Res   AddLinkResult
}

// AddLinks inserts the given links, at most 500 per transaction.
//
// returnRejected reports whether links whose randomly generated shortlink
// collided should be returned so the caller can retry with a longer slug.
func AddLinks(db *sql.DB, requests []IndexedRequest, returnRejected bool) ([]IndexedResult, []IndexedRequest) {
	if len(requests) == 0 {
		return nil, nil
	}
	now := nowSec()
	inUseError := "Short URL is already in use!"
	output := make([]IndexedResult, 0, len(requests))
	var rejected []IndexedRequest

	for start := 0; start < len(requests); start += 500 {
		end := start + 500
		if end > len(requests) {
			end = len(requests)
		}
		chunk := requests[start:end]
		before := len(output)

		tx, err := db.Begin()
		if err != nil {
			output = append(output, chunkError(chunk)...)
			continue
		}
		stmt, err := tx.Prepare(addLink)
		if err != nil {
			_ = tx.Rollback()
			output = append(output, chunkError(chunk)...)
			continue
		}
		for _, item := range chunk {
			var expiry any
			expiryTime := int64(0)
			if item.Req.ExpiryDelay != nil {
				expiryTime = now + *item.Req.ExpiryDelay
				expiry = expiryTime
			}
			var notes any
			if item.Req.Notes != nil {
				notes = *item.Req.Notes
			}
			result, err := stmt.Exec(
				sql.Named("long", item.Req.Longlink),
				sql.Named("short", item.Req.Shortlink),
				sql.Named("expiry", expiry),
				sql.Named("now", now),
				sql.Named("notes", notes),
			)
			if err != nil {
				output = append(output, IndexedResult{item.Index, AddLinkResult{Reason: ServerErrorText, IsServer: true}})
				continue
			}
			affected, _ := result.RowsAffected()
			switch affected {
			case 1:
				output = append(output, IndexedResult{item.Index, AddLinkResult{Shortlink: item.Req.Shortlink, ExpiryTime: expiryTime}})
			case 0:
				if returnRejected {
					rejected = append(rejected, item)
					output = append(output, IndexedResult{item.Index, AddLinkResult{Reason: ServerErrorText, IsServer: true}})
				} else {
					output = append(output, IndexedResult{item.Index, AddLinkResult{Reason: inUseError}})
				}
			default:
				output = append(output, IndexedResult{item.Index, AddLinkResult{Reason: ServerErrorText, IsServer: true}})
			}
		}
		_ = stmt.Close()
		if err := tx.Commit(); err != nil {
			_ = tx.Rollback()
			output = output[:before]
			output = append(output, chunkError(chunk)...)
		}
	}

	if !returnRejected {
		rejected = nil
	}
	return output, rejected
}

// ServerErrorText is the reason reported for internal failures.
const ServerErrorText = "ServerError"

// AddHits applies the pending hit updates in one transaction.
func AddHits(db *sql.DB, updates map[string]int64) {
	tx, err := db.Begin()
	if err != nil {
		return
	}
	stmt, err := tx.Prepare(addHit)
	if err != nil {
		_ = tx.Rollback()
		return
	}
	for link, count := range updates {
		if _, err := stmt.Exec(sql.Named("short", link), sql.Named("count", count)); err != nil {
			continue
		}
	}
	_ = stmt.Close()
	if err := tx.Commit(); err != nil {
		_ = tx.Rollback()
	}
}

func chunkError(chunk []IndexedRequest) []IndexedResult {
	out := make([]IndexedResult, 0, len(chunk))
	for _, item := range chunk {
		out = append(out, IndexedResult{item.Index, AddLinkResult{Reason: ServerErrorText, IsServer: true}})
	}
	return out
}
