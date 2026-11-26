// SPDX-FileCopyrightText: 2023-2026 Sayantan Santra <sayantan.santra689@gmail.com>
// SPDX-License-Identifier: MIT

package database

import (
	"database/sql"
	"log"
	"time"
)

// Error distinguishes a request the client got wrong from a server failure,
// mirroring the original's error enum.
type Error struct {
	Server bool
	Reason string
}

func (e *Error) Error() string {
	if e.Server {
		return "server error"
	}
	return e.Reason
}

// ServerError reports an internal failure.
func ServerError() *Error { return &Error{Server: true} }

// ClientError reports a failure caused by the request, with its message.
func ClientError(reason string) *Error { return &Error{Reason: reason} }

// Row is a single shortlink as returned to clients.
type Row struct {
	Shortlink  string `json:"shortlink"`
	Longlink   string `json:"longlink"`
	Hits       int64  `json:"hits"`
	ExpiryTime int64  `json:"expiry_time"`
	Notes      string `json:"notes"`
}

// LinkRequest describes a shortlink to create.
type LinkRequest struct {
	Shortlink   string
	Longlink    string
	ExpiryDelay *int64
	Notes       *string
}

// IndexedResult is the outcome of creating one of the requested links.
type IndexedResult struct {
	Index  int
	Link   string
	Expiry int64
	Err    *Error
}

// now returns the current Unix timestamp.
func now() int64 { return time.Now().Unix() }

// FindURL returns the details of a single live shortlink.
func (db *DB) FindURL(shortlink string) (Row, *Error) {
	var row Row
	var expiry sql.NullInt64
	var notes sql.NullString
	err := db.reader.QueryRow(findURL,
		sql.Named("short", shortlink), sql.Named("now", now()),
	).Scan(&row.Longlink, &row.Hits, &expiry, &notes)
	if err != nil {
		return Row{}, ClientError("The shortlink does not exist on the server!")
	}
	row.ExpiryTime = expiry.Int64
	row.Notes = notes.String
	return row, nil
}

// GetAll returns the live shortlinks, optionally paginated and filtered.
func (db *DB) GetAll(pageAfter *string, pageNo *int64, pageSize *int64, filter *string) []Row {
	timestamp := now()
	hasCursor := pageAfter != nil
	hasFilter := filter != nil
	paginated := hasCursor || pageNo != nil

	size := int64(-1)
	if paginated {
		size = 10
	}
	if pageSize != nil {
		size = *pageSize
	}
	var offset int64
	if pageNo != nil {
		offset = (*pageNo - 1) * size
	}

	var query string
	var args []any
	switch {
	case !hasCursor && !hasFilter:
		query = getallQueries[0]
		args = []any{sql.Named("now", timestamp), sql.Named("size", size),
			sql.Named("offset", offset)}
	case hasCursor && !hasFilter:
		query = getallQueries[1]
		args = []any{sql.Named("now", timestamp), sql.Named("size", size),
			sql.Named("pos", *pageAfter)}
	case !hasCursor && hasFilter:
		query = getallQueries[2]
		args = []any{sql.Named("now", timestamp), sql.Named("size", size),
			sql.Named("offset", offset), sql.Named("filter", *filter)}
	default:
		query = getallQueries[3]
		args = []any{sql.Named("now", timestamp), sql.Named("size", size),
			sql.Named("pos", *pageAfter), sql.Named("filter", *filter)}
	}

	rows, err := db.reader.Query(query, args...)
	if err != nil {
		log.Printf("ERROR Error running SQL statement for getall: %v", err)
		return []Row{}
	}
	defer rows.Close()

	links := []Row{}
	for rows.Next() {
		var row Row
		var expiry sql.NullInt64
		var notes sql.NullString
		if err := rows.Scan(&row.Shortlink, &row.Longlink, &row.Hits, &expiry, &notes); err != nil {
			log.Printf("ERROR Error processing fetched rows: %v", err)
			return []Row{}
		}
		row.ExpiryTime = expiry.Int64
		row.Notes = notes.String
		links = append(links, row)
	}
	if err := rows.Err(); err != nil {
		log.Printf("ERROR Error processing fetched rows: %v", err)
		return []Row{}
	}
	return links
}

// FindAndAddHit resolves a shortlink and queues a hit for it.
func (db *DB) FindAndAddHit(shortlink string, hits chan<- HitUpdate) (string, bool) {
	var longURL string
	err := db.reader.QueryRow(findLink,
		sql.Named("short", shortlink), sql.Named("now", now()),
	).Scan(&longURL)
	if err != nil {
		return "", false
	}
	hits <- HitUpdate{Link: shortlink}
	return longURL, true
}

// AddHits applies a batch of pending hit increments.
func (db *DB) AddHits(pending map[string]int64) {
	tx, err := db.writer.Begin()
	if err != nil {
		log.Printf("WARN  Unable to start a transaction for add hit.")
		return
	}
	for link, count := range pending {
		if _, err := tx.Exec(addHit, sql.Named("short", link), sql.Named("count", count)); err != nil {
			log.Printf("WARN  Unable to update hit for %s: %v", link, err)
		}
	}
	if err := tx.Commit(); err != nil {
		var total int64
		for _, c := range pending {
			total += c
		}
		log.Printf("WARN  Add hit commit failed: %v", err)
		log.Printf("WARN  Dropped a total of %d hit increments, with %d distinct links.",
			total, len(pending))
	}
}

// AddLinks inserts the requested links in batches. When returnRejected is set,
// links whose shortlink is taken are returned for a retry instead of failing.
func (db *DB) AddLinks(requests []IndexedRequest, returnRejected bool) ([]IndexedResult, []IndexedRequest) {
	if len(requests) == 0 {
		return nil, nil
	}
	timestamp := now()
	output := make([]IndexedResult, 0, len(requests))
	var rejected []IndexedRequest

	for start := 0; start < len(requests); start += 500 {
		end := min(start+500, len(requests))
		chunk := requests[start:end]
		mark := len(output)
		tx, err := db.writer.Begin()
		if err != nil {
			log.Printf("ERROR Unable to start a transaction for add link.")
			output = append(output, chunkErrors(chunk)...)
			continue
		}
		for _, req := range chunk {
			var expiryTime int64
			var expiryArg any
			if req.Request.ExpiryDelay != nil {
				expiryTime = timestamp + *req.Request.ExpiryDelay
				expiryArg = expiryTime
			}
			var notesArg any
			if req.Request.Notes != nil {
				notesArg = *req.Request.Notes
			}
			res, err := tx.Exec(addLink,
				sql.Named("long", req.Request.Longlink),
				sql.Named("short", req.Request.Shortlink),
				sql.Named("expiry", expiryArg),
				sql.Named("now", timestamp),
				sql.Named("notes", notesArg),
			)
			var affected int64
			if err == nil {
				affected, err = res.RowsAffected()
			}
			switch {
			case err != nil:
				log.Printf("ERROR There was some error while adding the link (%s, %s): %v",
					req.Request.Shortlink, req.Request.Longlink, err)
				output = append(output, IndexedResult{Index: req.Index, Err: ServerError()})
			case affected == 1:
				output = append(output, IndexedResult{
					Index: req.Index, Link: req.Request.Shortlink, Expiry: expiryTime})
			case affected == 0:
				if returnRejected {
					rejected = append(rejected, req)
					// placeholder; callers ignore errors in this mode
					output = append(output, IndexedResult{Index: 0, Err: ServerError()})
				} else {
					output = append(output, IndexedResult{
						Index: req.Index, Err: ClientError("Short URL is already in use!")})
				}
			default:
				log.Printf("ERROR Unexpected row count while adding link %s: %d",
					req.Request.Shortlink, affected)
				output = append(output, IndexedResult{Index: req.Index, Err: ServerError()})
			}
		}
		if err := tx.Commit(); err != nil {
			log.Printf("ERROR Add link commit failed: %v", err)
			output = output[:mark]
			output = append(output, chunkErrors(chunk)...)
		}
	}
	if !returnRejected {
		return output, nil
	}
	if rejected == nil {
		rejected = []IndexedRequest{}
	}
	return output, rejected
}

// IndexedRequest keeps a link request together with its position in the batch.
type IndexedRequest struct {
	Index   int
	Request LinkRequest
}

func chunkErrors(chunk []IndexedRequest) []IndexedResult {
	out := make([]IndexedResult, 0, len(chunk))
	for _, req := range chunk {
		out = append(out, IndexedResult{Index: req.Index, Err: ServerError()})
	}
	return out
}

// EditLink updates a live shortlink, returning the number of rows changed.
func (db *DB) EditLink(shortlink, longlink string, resetHits bool, expiryTime *int64,
	notes *string, hits chan<- HitUpdate) (int64, error) {
	if resetHits {
		hits <- HitUpdate{Link: shortlink, Reset: true}
	}
	var hitsArg any
	if resetHits {
		hitsArg = 0
	}
	var notesArg any
	if notes != nil {
		notesArg = *notes
	}
	var expiryArg any
	if expiryTime != nil {
		expiryArg = *expiryTime
	}
	res, err := db.writer.Exec(editLinkQuery,
		sql.Named("long", longlink),
		sql.Named("short", shortlink),
		sql.Named("now", now()),
		sql.Named("hits", hitsArg),
		sql.Named("notes", notesArg),
		sql.Named("expiry", expiryArg),
	)
	if err != nil {
		log.Printf("ERROR Got an error while editing link (%s, %s, %t): %v",
			shortlink, longlink, resetHits, err)
		return 0, err
	}
	return res.RowsAffected()
}

// DeleteLink removes a shortlink.
func (db *DB) DeleteLink(shortlink string) *Error {
	res, err := db.writer.Exec(deleteLink, sql.Named("short", shortlink))
	if err == nil {
		if affected, err := res.RowsAffected(); err == nil && affected > 0 {
			return nil
		}
	}
	return ClientError("The shortlink was not found, and could not be deleted.")
}
