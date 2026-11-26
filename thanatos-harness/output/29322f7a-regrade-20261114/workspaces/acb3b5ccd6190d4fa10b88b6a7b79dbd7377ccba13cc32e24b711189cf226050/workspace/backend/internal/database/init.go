// SPDX-FileCopyrightText: 2023-2026 Sayantan Santra <sayantan.santra689@gmail.com>
// SPDX-License-Identifier: MIT

package database

import (
	"database/sql"
	"fmt"
	"log"
)

// Init initialises the database: it takes a backup, checks that the file
// belongs to this application, applies the schema migrations and sets the
// pragmas. It panics on any unexpected condition, exactly like the original,
// which means the server does not start with a database it cannot handle.
func (db *DB) Init(useWALMode, ensureAcid bool) {
	db.ManageBackups(BackupInit)

	log.Printf("Initializing database.")
	tables, indices, err := db.objects()
	if err != nil {
		panic("Error executing database objects query.")
	}
	urlsTableExists := tables["urls"]
	urlsFTSTableExists := tables["urls_fts"]

	currentUserVersion := int64(0)
	if urlsTableExists {
		if err := db.writerQueryRow("SELECT user_version FROM pragma_user_version").Scan(&currentUserVersion); err != nil {
			currentUserVersion = 0
		}
	} else {
		currentUserVersion = userVersion
	}

	var currentApplicationID int32
	if err := db.writerQueryRow("SELECT application_id FROM pragma_application_id").Scan(&currentApplicationID); err != nil {
		currentApplicationID = 0
	}
	if currentApplicationID != 0 || (urlsTableExists && urlsFTSTableExists && currentUserVersion > 1) {
		if currentApplicationID != applicationID {
			panic("Incorrect application_id: The database file seems to belong to some other application.")
		}
	} else {
		db.mustExec("PRAGMA application_id = " + fmt.Sprint(int32ToUint32(applicationID)))
	}

	// Create table if it doesn't exist
	if !urlsTableExists {
		log.Printf("Creating an empty urls table.")
		db.mustExec(urlsTableSchema)
	}

	// Migration 1: Add expiry_time, introduced in 6.0.0
	if currentUserVersion < 1 {
		log.Printf("Applying migration 1: Add expiry_time column to urls.")
		db.migrate(func(tx *sql.Tx) {
			db.mustTxExec(tx, "ALTER TABLE urls ADD COLUMN expiry_time INTEGER NOT NULL DEFAULT 0")
			db.mustTxExec(tx, "PRAGMA user_version = 1")
		})
	}
	// Migration 2: Add notes, introduced in 7.0.0
	if currentUserVersion < 3 {
		log.Printf("Applying migration 2: Add notes column to urls.")
		db.migrate(func(tx *sql.Tx) {
			db.mustTxExec(tx, "ALTER TABLE urls ADD COLUMN notes TEXT")
			db.mustTxExec(tx, "PRAGMA user_version = 2")
		})
	}
	// Migration 3: Remove AUTOINCREMENT from the id row
	if currentUserVersion < 4 {
		log.Printf("Applying migration 3: Remove AUTOINCREMENT from id row.")
		db.migrate(func(tx *sql.Tx) {
			db.mustTxExec(tx, "ALTER TABLE urls RENAME TO urls_old")
			db.mustTxExec(tx, urlsTableSchema)
			db.mustTxExec(tx, urlsMigration3)
			db.mustTxExec(tx, "DROP TABLE urls_old")
			if urlsFTSTableExists {
				db.mustTxExec(tx, "DROP TABLE urls_fts")
			}
			db.mustTxExec(tx, "PRAGMA user_version = 3")
		})
		if _, err := db.exec("VACUUM"); err != nil {
			panic("failed to vacuum database after migration 3.")
		}
		// The rebuilt urls table replaced the objects of the old one, so what
		// the database reported about them is stale now.
		tables = map[string]bool{"urls": true}
		indices = map[string]bool{}
	}

	// Create index on short_url for faster lookups
	if !indices["idx_short_url"] {
		log.Printf("Creating index idx_short_url on urls(short_url).")
		db.mustExec("CREATE UNIQUE INDEX idx_short_url ON urls (short_url)")
	}
	// Create index on expiry_time for faster lookups
	if !indices["idx_expiry_time"] {
		log.Printf("Creating index idx_expiry_time on urls(expiry_time).")
		db.mustExec("CREATE INDEX idx_expiry_time ON urls (expiry_time)")
	}

	// Create FTS5 table if it doesn't exist, and also create triggers
	if !tables["urls_fts"] {
		log.Printf("Creating FTS table urls_fts, and adding triggers.")
		db.migrate(func(tx *sql.Tx) {
			db.mustTxExec(tx, ftsTableSchema)
			db.mustTxExec(tx, "INSERT INTO urls_fts(urls_fts) VALUES ('rebuild')")
			for _, trigger := range ftsTriggers {
				db.mustTxExec(tx, trigger)
			}
		})
	}

	// Set the journal and synchronous pragmas as configured
	journalMode, synchronous := "DELETE", "EXTRA"
	switch {
	case useWALMode && !ensureAcid:
		journalMode, synchronous = "WAL", "NORMAL"
	case useWALMode && ensureAcid:
		journalMode, synchronous = "WAL", "FULL"
	case !useWALMode && !ensureAcid:
		journalMode, synchronous = "DELETE", "FULL"
	}
	db.mustExec("PRAGMA journal_mode = " + journalMode)
	db.mustExec("PRAGMA synchronous = " + synchronous)
	db.mustExec("PRAGMA temp_store = memory")
	db.migrate(func(tx *sql.Tx) {
		db.mustTxExec(tx, "PRAGMA journal_size_limit = 8388608")
		db.mustTxExec(tx, "PRAGMA mmap_size = 16777216")
		db.mustTxExec(tx, "PRAGMA user_version = "+fmt.Sprint(userVersion))
	})

	var linkCount int64
	if err := db.writerQueryRow("SELECT COUNT(id) FROM urls").Scan(&linkCount); err != nil {
		linkCount = 0
	}
	if linkCount > 2000 {
		db.mustExec("PRAGMA optimize=0x10002")
	} else {
		if _, err := db.writer.Exec(zStat1Init); err != nil {
			panic("Error inserting bootstrap table.")
		}
	}

	log.Printf("Database initialization was successful.")
}

// objects returns the set of table and index names in the database.
func (db *DB) objects() (tables, indices map[string]bool, err error) {
	db.mu.Lock()
	defer db.mu.Unlock()
	rows, err := db.writer.Query(tableList)
	if err != nil {
		return nil, nil, err
	}
	defer func() {
		if cerr := rows.Close(); cerr != nil {
			log.Printf("Error closing object query: %v", cerr)
		}
	}()
	tables = map[string]bool{}
	indices = map[string]bool{}
	for rows.Next() {
		var objType, name string
		if err := rows.Scan(&objType, &name); err != nil {
			return nil, nil, err
		}
		switch objType {
		case "table":
			tables[name] = true
		case "index":
			indices[name] = true
		}
	}
	return tables, indices, rows.Err()
}

// migrate runs fn inside a transaction, panicking on failure the way the
// original's expect calls do.
func (db *DB) migrate(fn func(tx *sql.Tx)) {
	db.mu.Lock()
	defer db.mu.Unlock()
	tx, err := db.writer.Begin()
	if err != nil {
		panic("Unable to create transaction for migration.")
	}
	fn(tx)
	if err := tx.Commit(); err != nil {
		panic("Unable to commit transaction for migration.")
	}
}

func (db *DB) mustTxExec(tx *sql.Tx, query string) {
	if _, err := tx.Exec(query); err != nil {
		panic(fmt.Sprintf("Unable to apply migration statement (%s): %v", query, err))
	}
}

func (db *DB) mustExec(query string) {
	db.mu.Lock()
	defer db.mu.Unlock()
	if _, err := db.writer.Exec(query); err != nil {
		panic(fmt.Sprintf("Unable to initialize database (%s): %v", query, err))
	}
}

// int32ToUint32 reinterprets a negative application id the way SQLite stores
// it, as an unsigned 32 bit value.
func int32ToUint32(v int32) uint32 {
	return uint32(v)
}
