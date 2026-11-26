// SPDX-FileCopyrightText: 2023-2026 Sayantan Santra <sayantan.santra689@gmail.com>
// SPDX-License-Identifier: MIT

// Package database stores and queries the shortlinks in an SQLite database.
package database

import (
	"database/sql"
	"fmt"
	"log"
	"net/url"
	"strings"

	_ "modernc.org/sqlite" // SQLite driver
)

// applicationID tags the database file as ours. It must never be changed.
const applicationID = 0x63686874 // "chht"

// userVersion is the current schema version, incremented on schema changes.
const userVersion = 4

// DB holds the connections to the links database: a single serialised writer
// and a read-only reader.
type DB struct {
	writer *sql.DB
	reader *sql.DB
	path   string
}

// Open opens the database at path, creating it if needed.
func Open(path string) (*DB, error) {
	writer, err := sql.Open("sqlite", dsn(path, false))
	if err != nil {
		return nil, err
	}
	// a single connection keeps writes serialised and pragmas sticky
	writer.SetMaxOpenConns(1)
	writer.SetMaxIdleConns(1)
	if err := writer.Ping(); err != nil {
		writer.Close()
		return nil, err
	}
	return &DB{writer: writer, path: path}, nil
}

// OpenReader opens the read-only connections used to serve requests. It must be
// called after the database has been initialised.
func (db *DB) OpenReader() error {
	reader, err := sql.Open("sqlite", dsn(db.path, true))
	if err != nil {
		return err
	}
	if err := reader.Ping(); err != nil {
		reader.Close()
		return err
	}
	db.reader = reader
	return nil
}

// Close releases both connections.
func (db *DB) Close() error {
	if db.reader != nil {
		db.reader.Close()
	}
	return db.writer.Close()
}

// Path returns the database file path.
func (db *DB) Path() string { return db.path }

func dsn(path string, readOnly bool) string {
	name := path
	if !strings.HasPrefix(name, "file:") {
		name = "file:" + url.PathEscape(path)
	}
	if readOnly {
		sep := "?"
		if strings.Contains(name, "?") {
			sep = "&"
		}
		name += sep + "mode=ro"
	}
	return name
}

// Init creates the schema, applies pending migrations and sets the pragmas the
// configuration asks for. Any failure here stops the server from starting.
func (db *DB) Init(useWALMode, ensureACID bool) error {
	if err := db.manageBackups(backupInit); err != nil {
		log.Printf("ERROR %v", err)
	}
	log.Printf("INFO  Initializing database.")

	tables, indices, err := db.schemaObjects()
	if err != nil {
		return fmt.Errorf("error executing database objects query: %w", err)
	}
	_, urlsTableExists := tables["urls"]
	_, urlsFtsTableExists := tables["urls_fts"]

	currentUserVersion := userVersion
	if urlsTableExists {
		currentUserVersion = 0
		var v int
		if err := db.writer.QueryRow("SELECT user_version FROM pragma_user_version").Scan(&v); err == nil {
			currentUserVersion = v
		}
	}

	currentApplicationID := 0
	var appID int
	if err := db.writer.QueryRow("SELECT application_id FROM pragma_application_id").Scan(&appID); err == nil {
		currentApplicationID = appID
	}
	if currentApplicationID != 0 ||
		(urlsTableExists && urlsFtsTableExists && currentUserVersion > 1) {
		if currentApplicationID != applicationID {
			return fmt.Errorf("incorrect application_id: the database file seems to belong" +
				" to some other application")
		}
	} else if _, err := db.writer.Exec(fmt.Sprintf("PRAGMA application_id = %d", applicationID)); err != nil {
		return fmt.Errorf("unable to set pragma: application_id: %w", err)
	}

	if !urlsTableExists {
		log.Printf("INFO  Creating an empty urls table.")
		if _, err := db.writer.Exec(urlsTableSchema); err != nil {
			return fmt.Errorf("unable to initialize empty database: %w", err)
		}
	}

	if currentUserVersion < 1 {
		log.Printf("INFO  Applying migration 1: Add expiry_time column to urls.")
		if err := db.inTransaction(func(tx *sql.Tx) error {
			if _, err := tx.Exec(
				"ALTER TABLE urls ADD COLUMN expiry_time INTEGER NOT NULL DEFAULT 0"); err != nil {
				return fmt.Errorf("unable to apply migration 1: %w", err)
			}
			_, err := tx.Exec("PRAGMA user_version = 1")
			return err
		}); err != nil {
			return err
		}
	}
	if currentUserVersion < 3 {
		log.Printf("INFO  Applying migration 2: Add notes column to urls.")
		if err := db.inTransaction(func(tx *sql.Tx) error {
			if _, err := tx.Exec("ALTER TABLE urls ADD COLUMN notes TEXT"); err != nil {
				return fmt.Errorf("unable to apply migration 2: %w", err)
			}
			_, err := tx.Exec("PRAGMA user_version = 2")
			return err
		}); err != nil {
			return err
		}
	}
	if currentUserVersion < 4 {
		log.Printf("INFO  Applying migration 3: Remove AUTOINCREMENT from id row.")
		if err := db.inTransaction(func(tx *sql.Tx) error {
			if _, err := tx.Exec("ALTER TABLE urls RENAME TO urls_old"); err != nil {
				return fmt.Errorf("unable to temporarily rename urls to urls_old: %w", err)
			}
			if _, err := tx.Exec(urlsTableSchema); err != nil {
				return fmt.Errorf("unable to create new urls table: %w", err)
			}
			if _, err := tx.Exec(urlsMigration3); err != nil {
				return fmt.Errorf("unable to clone data to the new table: %w", err)
			}
			if _, err := tx.Exec("DROP TABLE urls_old"); err != nil {
				return fmt.Errorf("unable to delete old urls table: %w", err)
			}
			if urlsFtsTableExists {
				if _, err := tx.Exec("DROP TABLE urls_fts"); err != nil {
					return fmt.Errorf("unable to delete old urls_fts table: %w", err)
				}
			}
			_, err := tx.Exec("PRAGMA user_version = 3")
			return err
		}); err != nil {
			return err
		}
		tables = map[string]struct{}{"urls": {}}
		indices = map[string]struct{}{}
		if _, err := db.writer.Exec("VACUUM"); err != nil {
			return fmt.Errorf("failed to vacuum database after migration 3: %w", err)
		}
	}

	if _, ok := indices["idx_short_url"]; !ok {
		log.Printf("INFO  Creating index idx_short_url on urls(short_url).")
		if _, err := db.writer.Exec("CREATE UNIQUE INDEX idx_short_url ON urls (short_url)"); err != nil {
			return fmt.Errorf("unable to create index on short_url: %w", err)
		}
	}
	if _, ok := indices["idx_expiry_time"]; !ok {
		log.Printf("INFO  Creating index idx_expiry_time on urls(expiry_time).")
		if _, err := db.writer.Exec("CREATE INDEX idx_expiry_time ON urls (expiry_time)"); err != nil {
			return fmt.Errorf("unable to create index on expiry_time: %w", err)
		}
	}

	if _, ok := tables["urls_fts"]; !ok {
		log.Printf("INFO  Creating FTS table urls_fts, and adding triggers.")
		if err := db.inTransaction(func(tx *sql.Tx) error {
			if _, err := tx.Exec(ftsTableSchema); err != nil {
				return fmt.Errorf("unable to create FTS table: %w", err)
			}
			if _, err := tx.Exec("INSERT INTO urls_fts(urls_fts) VALUES ('rebuild')"); err != nil {
				return fmt.Errorf("unable to populate FTS table: %w", err)
			}
			for _, trigger := range ftsTriggers {
				if _, err := tx.Exec(trigger); err != nil {
					return fmt.Errorf("unable to create FTS trigger(s): %w", err)
				}
			}
			return nil
		}); err != nil {
			return err
		}
	}

	journalMode, synchronous := "DELETE", "EXTRA"
	switch {
	case useWALMode && !ensureACID:
		journalMode, synchronous = "WAL", "NORMAL"
	case useWALMode && ensureACID:
		journalMode, synchronous = "WAL", "FULL"
	case !useWALMode && !ensureACID:
		journalMode, synchronous = "DELETE", "FULL"
	}
	for _, pragma := range []string{
		"PRAGMA journal_mode = " + journalMode,
		"PRAGMA synchronous = " + synchronous,
		"PRAGMA temp_store = memory",
		"PRAGMA journal_size_limit = 8388608",
		"PRAGMA mmap_size = 16777216",
		fmt.Sprintf("PRAGMA user_version = %d", userVersion),
	} {
		if _, err := db.writer.Exec(pragma); err != nil {
			return fmt.Errorf("unable to set pragma: %q: %w", pragma, err)
		}
	}

	if db.linkCount() > 2000 {
		if _, err := db.writer.Exec("PRAGMA optimize=0x10002"); err != nil {
			return fmt.Errorf("unable to optimize database: %w", err)
		}
	} else if _, err := db.writer.Exec(zStat1Init); err != nil {
		return fmt.Errorf("error inserting bootstrap table: %w", err)
	}

	log.Printf("INFO  Database initialization was successful.")
	return nil
}

// schemaObjects lists the tables and indices present in the database.
func (db *DB) schemaObjects() (tables, indices map[string]struct{}, err error) {
	tables = map[string]struct{}{}
	indices = map[string]struct{}{}
	rows, err := db.writer.Query(tableList)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var objType, name string
		if err := rows.Scan(&objType, &name); err != nil {
			continue
		}
		switch objType {
		case "table":
			tables[name] = struct{}{}
		case "index":
			indices[name] = struct{}{}
		}
	}
	return tables, indices, rows.Err()
}

func (db *DB) linkCount() int64 {
	var count int64
	if err := db.writer.QueryRow("SELECT COUNT(id) FROM urls").Scan(&count); err != nil {
		return 0
	}
	return count
}

func (db *DB) inTransaction(fn func(tx *sql.Tx) error) error {
	tx, err := db.writer.Begin()
	if err != nil {
		return fmt.Errorf("unable to create transaction: %w", err)
	}
	if err := fn(tx); err != nil {
		tx.Rollback()
		return err
	}
	return tx.Commit()
}
