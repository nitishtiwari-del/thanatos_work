// SPDX-FileCopyrightText: 2023-2026 Sayantan Santra <sayantan.santra689@gmail.com>
// SPDX-License-Identifier: MIT

// Package database manages the SQLite store: opening the connections,
// running the schema migrations, and executing the queries the services use.
package database

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	_ "modernc.org/sqlite" // registers the "sqlite" database driver
)

// ChhotoError mirrors the error enum of the original: a client error carries a
// reason to show, a server error does not.
type ChhotoError struct {
	Client bool
	Reason string
}

// ClientErrorf builds a client error with the given reason.
func ClientErrorf(reason string) *ChhotoError {
	return &ChhotoError{Client: true, Reason: reason}
}

// ServerError is the singleton server error.
var ServerError = &ChhotoError{}

// DBRow is one row of the urls table as returned to the services.
type DBRow struct {
	Shortlink  string
	Longlink   string
	Hits       int64
	ExpiryTime *int64
	Notes      *string
}

// ExpiryOrDefault returns the expiry time, or 0 when it is unset.
func (r DBRow) ExpiryOrDefault() int64 {
	if r.ExpiryTime == nil {
		return 0
	}
	return *r.ExpiryTime
}

// NotesOrDefault returns the notes, or "" when they are unset.
func (r DBRow) NotesOrDefault() string {
	if r.Notes == nil {
		return ""
	}
	return *r.Notes
}

// DB bundles the reader and writer connections. Both are guarded because the
// driver only serialises access per connection.
type DB struct {
	reader *sql.DB
	writer *sql.DB
	mu     sync.Mutex
	path   string
}

// Open opens a read-write connection for the statements that change the
// database and a read-only one for the queries, the way the original does.
func Open(path string) (*DB, error) {
	// The writer is opened first, the way the original does, because opening
	// it creates the file that the reader, which asks for read only access,
	// requires to already exist.
	writer, err := openConn(path, false)
	if err != nil {
		return nil, err
	}
	reader, err := openConn(path, true)
	if err != nil {
		_ = writer.Close()
		return nil, err
	}
	return &DB{reader: reader, writer: writer, path: path}, nil
}

// Close releases both connections.
func (db *DB) Close() error {
	var first error
	if db.writer != nil {
		if err := db.writer.Close(); err != nil && first == nil {
			first = err
		}
	}
	if db.reader != nil {
		if err := db.reader.Close(); err != nil && first == nil {
			first = err
		}
	}
	return first
}

func openConn(path string, readOnly bool) (*sql.DB, error) {
	dsn := "file:" + urlEscapePath(path) + "?_pragma=busy_timeout(60000)"
	if readOnly {
		dsn += "&mode=ro"
	}
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	// A single connection keeps the driver's locking behaviour predictable.
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	db.SetConnMaxLifetime(0)
	if err := db.Ping(); err != nil {
		_ = db.Close()
		return nil, err
	}
	return db, nil
}

// urlEscapePath percent-escapes the characters SQLite URI filenames require.
func urlEscapePath(p string) string {
	var sb strings.Builder
	for i := 0; i < len(p); i++ {
		c := p[i]
		if c == '%' || c == '#' || c == '?' {
			fmt.Fprintf(&sb, "%%%02X", c)
		} else {
			sb.WriteByte(c)
		}
	}
	return sb.String()
}

// Path returns the file path of the database.
func (db *DB) Path() string {
	return db.path
}

// now returns the current Unix time in seconds.
func now() int64 {
	return time.Now().Unix()
}

// exec runs a statement on the writer connection under the DB lock.
func (db *DB) exec(query string, args ...any) (int64, error) {
	db.mu.Lock()
	defer db.mu.Unlock()
	res, err := db.writer.Exec(query, args...)
	if err != nil {
		return 0, err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return 0, err
	}
	return n, nil
}

// query runs a read-only query on the reader connection.
func (db *DB) query(query string, args ...any) ([]DBRow, error) {
	rows, err := db.reader.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer func() {
		if cerr := rows.Close(); cerr != nil {
			log.Printf("Error closing query: %v", cerr)
		}
	}()
	var out []DBRow
	for rows.Next() {
		var r DBRow
		if err := rows.Scan(&r.Shortlink, &r.Longlink, &r.Hits, &r.ExpiryTime, &r.Notes); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

// FindURL returns the row for shortlink, mirroring find_url: a missing or
// expired link, like any failure to read one, is a client error.
func (db *DB) FindURL(shortlink string) (DBRow, *ChhotoError) {
	db.mu.Lock()
	rows, err := db.reader.Query(findURL, sql.Named("short", shortlink), sql.Named("now", now()))
	db.mu.Unlock()
	if err != nil {
		log.Printf("Error running SQL statement for find_url: %v", err)
		return DBRow{}, shortlinkMissing
	}
	defer func() {
		if cerr := rows.Close(); cerr != nil {
			log.Printf("Error closing find_url query: %v", cerr)
		}
	}()
	var row DBRow
	if rows.Next() {
		if err := rows.Scan(&row.Longlink, &row.Hits, &row.ExpiryTime, &row.Notes); err != nil {
			log.Printf("Error scanning find_url row: %v", err)
			return DBRow{}, shortlinkMissing
		}
		return row, nil
	}
	if err := rows.Err(); err != nil {
		log.Printf("Error running SQL statement for find_url: %v", err)
		return DBRow{}, shortlinkMissing
	}
	return DBRow{}, shortlinkMissing
}

// shortlinkMissing is the reply of /api/expand for every link it could not
// read, the way the original maps every failure of its query to it.
var shortlinkMissing = ClientErrorf("The shortlink does not exist on the server!")

// FindLink returns the long link of an unexpired shortlink for redirects.
func (db *DB) FindLink(shortlink string) (string, bool) {
	var longURL string
	err := db.reader.QueryRow(findLink, sql.Named("short", shortlink), sql.Named("now", now())).Scan(&longURL)
	if err != nil {
		return "", false
	}
	return longURL, true
}

// GetAll returns the links matching the given pagination and filter, in
// ascending id order, exactly like the original's getall. A nil pageSize with
// pagination means ten rows; without pagination every row is returned.
func (db *DB) GetAll(pageAfter *string, pageNo *int64, pageSize *int64, filter *string) []DBRow {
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

	args := []any{sql.Named("now", now())}
	var stmt string
	switch {
	case !hasCursor && !hasFilter:
		stmt = getAllQueries[0]
		args = append(args, sql.Named("size", size), sql.Named("offset", offset))
	case hasCursor && !hasFilter:
		stmt = getAllQueries[1]
		args = append(args, sql.Named("size", size), sql.Named("pos", *pageAfter))
	case !hasCursor && hasFilter:
		stmt = getAllQueries[2]
		args = append(args, sql.Named("size", size), sql.Named("offset", offset), sql.Named("filter", *filter))
	default:
		stmt = getAllQueries[3]
		args = append(args, sql.Named("size", size), sql.Named("pos", *pageAfter), sql.Named("filter", *filter))
	}

	rows, err := db.query(stmt, args...)
	if err != nil {
		log.Printf("Error running SQL statement for getall: %v", err)
		return nil
	}
	return rows
}

// AddLinkResult is the outcome of inserting one link: either the stored
// shortlink and expiry, or an error.
type AddLinkResult struct {
	Shortlink  string
	ExpiryTime int64
	Err        *ChhotoError
}

// LinkRequest is one link to insert. Index is the position of the request in
// the batch its caller built; the database reports it back for the links it had
// to reject, so the caller can retry them in place.
type LinkRequest struct {
	Index       int
	Shortlink   string
	Longlink    string
	ExpiryDelay *int64
	Notes       *string
}

// AddLink inserts one link outside the batching machinery; a shortlink that
// already exists and has not expired is reported as in use.
func (db *DB) AddLink(req LinkRequest) *AddLinkResult {
	results, _ := db.AddLinks([]LinkRequest{req}, false)
	return &results[0]
}

// AddLinks inserts the given links in transactions of at most 500 rows, the
// way the original does. When returnRejected is set, a link that is rejected
// because its shortlink is in use yields a ServerError placeholder together
// with the request itself, so the caller can retry with a longer slug.
func (db *DB) AddLinks(requests []LinkRequest, returnRejected bool) ([]AddLinkResult, []LinkRequest) {
	output := make([]AddLinkResult, len(requests))
	rejected := []LinkRequest{}
	if len(requests) == 0 {
		return output, rejected
	}
	ts := now()
	inUseError := ClientErrorf("Short URL is already in use!")

	db.mu.Lock()
	defer db.mu.Unlock()
	for start := 0; start < len(requests); start += 500 {
		end := start + 500
		if end > len(requests) {
			end = len(requests)
		}
		chunk := requests[start:end]
		chunkError := func() {
			for i := range chunk {
				output[start+i] = AddLinkResult{Err: ServerError}
			}
		}
		tx, err := db.writer.Begin()
		if err != nil {
			log.Printf("Unable to start a transaction for add link: %v", err)
			chunkError()
			continue
		}
		stmt, err := tx.Prepare(addLink)
		if err != nil {
			log.Printf("Error preparing SQL statement for add link: %v", err)
			chunkError()
			_ = tx.Rollback()
			continue
		}
		for i, req := range chunk {
			var expiry any
			expiryTime := int64(0)
			if req.ExpiryDelay != nil {
				expiryTime = ts + *req.ExpiryDelay
				expiry = expiryTime
			}
			var notes any
			if req.Notes != nil {
				notes = *req.Notes
			}
			res, err := stmt.Exec(
				sql.Named("long", req.Longlink),
				sql.Named("short", req.Shortlink),
				sql.Named("expiry", expiry),
				sql.Named("now", ts),
				sql.Named("notes", notes),
			)
			if err != nil {
				log.Printf("There was some error while adding the link (%s, %s): %v", req.Shortlink, req.Longlink, err)
				output[start+i] = AddLinkResult{Err: ServerError}
				continue
			}
			n, err := res.RowsAffected()
			if err != nil {
				log.Printf("There was some error while adding the link (%s, %s): %v", req.Shortlink, req.Longlink, err)
				output[start+i] = AddLinkResult{Err: ServerError}
				continue
			}
			switch n {
			case 1:
				output[start+i] = AddLinkResult{Shortlink: req.Shortlink, ExpiryTime: expiryTime}
			case 0:
				log.Printf("Duplicate insertion attempted for %s.", req.Shortlink)
				if returnRejected {
					rejected = append(rejected, req)
					output[start+i] = AddLinkResult{Err: ServerError}
				} else {
					output[start+i] = AddLinkResult{Err: inUseError}
				}
			default:
				log.Printf("Unexpected row count while adding link %s: %d", req.Shortlink, n)
				output[start+i] = AddLinkResult{Err: ServerError}
			}
		}
		if err := stmt.Close(); err != nil {
			log.Printf("Error closing add link statement: %v", err)
		}
		if err := tx.Commit(); err != nil {
			log.Printf("Add link commit failed: %v", err)
			chunkError()
		}
	}
	if !returnRejected {
		rejected = nil
	}
	return output, rejected
}

// EditLink updates a link; it reports whether the shortlink was found. The
// hit counter reset happens in the statement itself, while the pending
// increments are dropped by the hits worker.
func (db *DB) EditLink(shortlink, longlink string, resetHits bool, expiryTime *int64, notes *string) bool {
	var hits any
	if resetHits {
		hits = int64(0)
	}
	var notesArg any
	if notes != nil {
		notesArg = *notes
	}
	var expiry any
	if expiryTime != nil {
		expiry = *expiryTime
	}
	n, err := db.exec(editLink,
		sql.Named("long", longlink),
		sql.Named("short", shortlink),
		sql.Named("now", now()),
		sql.Named("hits", hits),
		sql.Named("notes", notesArg),
		sql.Named("expiry", expiry),
	)
	if err != nil {
		log.Printf("Got an error while editing link (%s, %s, %v): %v", shortlink, longlink, resetHits, err)
		return false
	}
	return n > 0
}

// DeleteLink removes a link; it reports whether a row was deleted.
func (db *DB) DeleteLink(shortlink string) bool {
	n, err := db.exec(deleteLink, sql.Named("short", shortlink))
	if err != nil {
		log.Printf("Got an error while deleting link %s: %v", shortlink, err)
		return false
	}
	return n > 0
}

// AddHits increments the hit counters of the given shortlinks by their counts.
func (db *DB) AddHits(counts map[string]int64) {
	db.mu.Lock()
	defer db.mu.Unlock()
	tx, err := db.writer.Begin()
	if err != nil {
		log.Printf("Unable to start a transaction for add hit: %v", err)
		return
	}
	stmt, err := tx.Prepare(addHit)
	if err != nil {
		log.Printf("Error preparing SQL statement for add hit: %v", err)
		_ = tx.Rollback()
		return
	}
	for link, count := range counts {
		if _, err := stmt.Exec(sql.Named("count", count), sql.Named("short", link)); err != nil {
			log.Printf("Unable to update hit for %s: %v", link, err)
		}
	}
	if err := stmt.Close(); err != nil {
		log.Printf("Error closing hit statement: %v", err)
	}
	if err := tx.Commit(); err != nil {
		total := int64(0)
		for _, c := range counts {
			total += c
		}
		log.Printf("Add hit commit failed: %v", err)
		log.Printf("Dropped a total of %d hit increments, with %d distinct links.", total, len(counts))
	}
}

// Cleanup deletes expired links and maintains the database, exactly like the
// original's hourly background job.
func (db *DB) Cleanup(useWALMode bool) {
	if time.Now().Local().Hour() == 3 {
		log.Printf("Doing a scheduled daily backup.")
		db.ManageBackups(BackupDaily)
	}
	n, err := db.exec(cleanup, sql.Named("now", now()))
	if err != nil {
		panic("Error cleaning expired links.")
	}
	switch n {
	case 0:
	case 1:
		log.Printf("1 expired link was deleted.")
	default:
		log.Printf("%d expired links were deleted.", n)
	}
	if useWALMode {
		// The checkpoint reports the number of pages still in the write ahead
		// log in its second column, which the original refuses to see as -1.
		var busy, logPages, checkpointed int
		if err := db.writerQueryRow("PRAGMA wal_checkpoint(RESTART)").Scan(&busy, &logPages, &checkpointed); err != nil {
			log.Printf("Error while creating checkpoint: %v", err)
			panic("Unable to create WAL checkpoint.")
		} else if logPages == -1 {
			panic("Unable to create WAL checkpoint.")
		}
	}
	var freelist int64
	if err := db.writerQueryRow("PRAGMA freelist_count").Scan(&freelist); err != nil {
		panic("failed to get freelist_count")
	}
	// Roughly 20 MB with 4 KiB pages
	if freelist > 5000 {
		if _, err := db.exec("VACUUM"); err != nil {
			panic("failed to vacuum database")
		}
	}
	var count int64
	if err := db.writerQueryRow("SELECT COUNT(id) FROM urls").Scan(&count); err != nil {
		count = 0
	}
	if count > 2000 {
		if _, err := db.exec("PRAGMA optimize"); err != nil {
			panic("Unable to optimize database.")
		}
	}
}

// writerQueryRow runs a single-row query on the writer connection.
func (db *DB) writerQueryRow(query string, args ...any) *sql.Row {
	db.mu.Lock()
	defer db.mu.Unlock()
	return db.writer.QueryRow(query, args...)
}

// BackupKind selects between the init and the daily backup rotation.
type BackupKind int

const (
	// BackupInit runs on startup and retains three generations.
	BackupInit BackupKind = iota
	// BackupDaily runs once a day at 3am and retains seven generations.
	BackupDaily
)

// ManageBackups creates and rotates a backup of the database next to it, the
// way the original does on startup and every day at 3am.
func (db *DB) ManageBackups(kind BackupKind) {
	parent := filepath.Dir(db.path)
	if parent == "" {
		parent = "."
	}
	dbName := filepath.Base(db.path)
	backupDir := filepath.Join(parent, "backups")
	if err := os.MkdirAll(backupDir, 0o755); err != nil {
		log.Printf("Failed to create backup directory: %v", err)
		return
	}

	var suffix string
	var retain int
	switch kind {
	case BackupInit:
		log.Printf("Creating an init backup of the database.")
		suffix, retain = "init", 3
	case BackupDaily:
		log.Printf("Creating a daily backup of the database.")
		suffix, retain = "daily", 7
	}
	backupPath := func(idx int) string {
		return filepath.Join(backupDir, fmt.Sprintf("%s.%s%d", dbName, suffix, idx))
	}

	if err := db.backupTo(backupPath(0)); err != nil {
		log.Printf("There was an error while creating the backup: %v", err)
		return
	}

	// Migrate legacy backups that were placed next to the database.
	if kind == BackupDaily {
		entries, err := os.ReadDir(parent)
		if err == nil {
			for _, entry := range entries {
				name := entry.Name()
				if strings.HasPrefix(name, dbName+".bak") {
					dailyName := strings.Replace(name, ".bak", ".daily", 1)
					if err := os.Rename(filepath.Join(parent, name), filepath.Join(backupDir, dailyName)); err != nil {
						log.Printf("Error migrating legacy backup: %v", err)
					}
				}
			}
		}
	}

	for i := retain - 1; i >= 0; i-- {
		if err := os.Rename(backupPath(i), backupPath(i+1)); err != nil && !os.IsNotExist(err) {
			log.Printf("Failed to rotate backup %d: %v", i, err)
		}
	}
}

// backupTo writes a consistent snapshot of the database to path using
// VACUUM INTO.
func (db *DB) backupTo(path string) error {
	db.mu.Lock()
	defer db.mu.Unlock()
	_, err := db.writer.Exec("VACUUM INTO ?", path)
	return err
}
