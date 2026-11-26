// SPDX-FileCopyrightText: 2023-2026 Sayantan Santra <sayantan.santra689@gmail.com>
// SPDX-License-Identifier: MIT

package database

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"chhoto-url/internal/fatal"

	_ "modernc.org/sqlite"
)

// Open opens (and creates when missing) the SQLite database at path. The
// returned pool uses a single connection, like the original's per-worker
// connection.
func Open(path string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	db.SetConnMaxIdleTime(0)
	db.SetConnMaxLifetime(0)
	return db, nil
}

// OpenReadOnly opens a read-only connection, used for redirects and lists.
func OpenReadOnly(path string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", "file:"+path+"?mode=ro")
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	db.SetConnMaxIdleTime(0)
	db.SetConnMaxLifetime(0)
	return db, nil
}

// Init performs the startup work on the writer connection: a backup, the
// schema check, migrations, indices, the FTS index, the pragmas and the
// planner bootstrap. Any failure aborts the process like the original's
// panic.
func Init(db *sql.DB, path string, useWALMode, ensureACID bool) {
	manageBackups(db, path, backupInit)

	tables, indices := listObjects(db)

	urlsTableExists := tables["urls"]
	urlsFtsTableExists := tables["urls_fts"]

	var currentUserVersion int
	if urlsTableExists {
		row := db.QueryRow("SELECT user_version FROM pragma_user_version")
		// A failure to read the version is tolerated and yields 0.
		_ = row.Scan(&currentUserVersion)
	} else {
		currentUserVersion = USER_VERSION
	}

	var currentApplicationID int32
	row := db.QueryRow("SELECT application_id FROM pragma_application_id")
	_ = row.Scan(&currentApplicationID)

	if currentApplicationID != 0 ||
		(urlsTableExists && urlsFtsTableExists && currentUserVersion > 1) {
		if currentApplicationID != APPLICATION_ID {
			fatal.Panic("src/database/utils.rs:184:5",
				"Incorrect application_id: The database file seems to belong to some other application.")
		}
	} else {
		if _, err := db.Exec("PRAGMA application_id = " + fmt.Sprint(APPLICATION_ID)); err != nil {
			fatal.Panic("src/database/utils.rs:193:6", "Unable to set pragma: application_id.")
		}
	}

	// Create the table if it does not exist.
	if !urlsTableExists {
		if _, err := db.Exec(urlsTableSchema); err != nil {
			fatal.Panic("src/database/utils.rs:204:10", "Unable to initialize empty database.")
		}
	}

	// Migration 1: add expiry_time (introduced in 6.0.0).
	if currentUserVersion < 1 {
		exec(db, []string{
			"ALTER TABLE urls ADD COLUMN expiry_time INTEGER NOT NULL DEFAULT 0",
			"PRAGMA user_version = 1",
		}, "Unable to apply migration 1.", "Unable to commit transaction for migration 1.")
	}

	// Migration 2: add notes (introduced in 7.0.0).
	if currentUserVersion < 3 {
		exec(db, []string{
			"ALTER TABLE urls ADD COLUMN notes TEXT",
			"PRAGMA user_version = 2",
		}, "Unable to apply migration 2.", "Unable to commit transaction for migration 2.")
	}

	// Migration 3: remove AUTOINCREMENT from the id row.
	if currentUserVersion < 4 {
		exec(db, []string{
			"ALTER TABLE urls RENAME TO urls_old",
			urlsTableSchema,
			urlsMigration3,
			"DROP TABLE urls_old",
		}, "Unable to temporarily rename urls to urls_old.", "Unable to commit transaction for migration 3.")
		if urlsFtsTableExists {
			exec(db, []string{
				"DROP TABLE urls_fts",
			}, "Unable to delete old urls_fts table.", "Unable to commit transaction for migration 3.")
		}
		tables, indices = map[string]bool{"urls": true}, map[string]bool{}
		if _, err := db.Exec("VACUUM"); err != nil {
			fatal.Panic("src/database/utils.rs:259:14", "failed to vacuum database after migration 3.")
		}
	}

	// Index on short_url for faster lookups.
	if !indices["idx_short_url"] {
		if _, err := db.Exec("CREATE UNIQUE INDEX idx_short_url ON urls (short_url)"); err != nil {
			fatal.Panic("src/database/utils.rs:266:14", "Unable to create index on short_url.")
		}
	}

	// Index on expiry_time for faster lookups.
	if !indices["idx_expiry_time"] {
		if _, err := db.Exec("CREATE INDEX idx_expiry_time ON urls (expiry_time)"); err != nil {
			fatal.Panic("src/database/utils.rs:273:14", "Unable to create index on expiry_time.")
		}
	}

	// FTS5 table and triggers.
	if !tables["urls_fts"] {
		tx, err := db.Begin()
		if err != nil {
			fatal.Panic("src/database/utils.rs:280:14", "Unable to create transaction for FTS table creation.")
		}
		if _, err := tx.Exec(ftsTableSchema); err != nil {
			_ = tx.Rollback()
			fatal.Panic("src/database/utils.rs:283:14", "Unable to create FTS table.")
		}
		if _, err := tx.Exec("INSERT INTO urls_fts(urls_fts) VALUES ('rebuild')"); err != nil {
			_ = tx.Rollback()
			fatal.Panic("src/database/utils.rs:286:14", "Unable to populate FTS table.")
		}
		for _, trigger := range ftsTriggers {
			if _, err := tx.Exec(trigger); err != nil {
				_ = tx.Rollback()
				fatal.Panic("src/database/utils.rs:289:14", "Unable to create FTS trigger(s).")
			}
		}
		if err := tx.Commit(); err != nil {
			fatal.Panic("src/database/utils.rs:292:14", "Unable to create FTS table.")
		}
	}

	// Journal mode and synchronisation.
	journalMode, synchronous := "DELETE", "FULL"
	switch {
	case useWALMode && !ensureACID:
		journalMode, synchronous = "WAL", "NORMAL"
	case useWALMode && ensureACID:
		journalMode, synchronous = "WAL", "FULL"
	case !useWALMode && !ensureACID:
		journalMode, synchronous = "DELETE", "FULL"
	case !useWALMode && ensureACID:
		journalMode, synchronous = "DELETE", "EXTRA"
	}
	if _, err := db.Exec("PRAGMA journal_mode = " + journalMode); err != nil {
		fatal.Panic("src/database/utils.rs:302:14", "Unable to set pragma: journal_mode.")
	}
	if _, err := db.Exec("PRAGMA synchronous = " + synchronous); err != nil {
		fatal.Panic("src/database/utils.rs:305:14", "Unable to set pragma: synchronous.")
	}
	if _, err := db.Exec("PRAGMA temp_store = memory"); err != nil {
		fatal.Panic("src/database/utils.rs:306:14", "Unable to set pragma: temp_store.")
	}
	tx, err := db.Begin()
	if err != nil {
		fatal.Panic("src/database/utils.rs:308:14", "Unable to create transaction for pragma updates.")
	}
	if _, err := tx.Exec("PRAGMA journal_size_limit = 8388608"); err != nil {
		_ = tx.Rollback()
		fatal.Panic("src/database/utils.rs:313:14", "Unable to set pragma: journal_size_limit.")
	}
	if _, err := tx.Exec("PRAGMA mmap_size = 16777216"); err != nil {
		_ = tx.Rollback()
		fatal.Panic("src/database/utils.rs:316:14", "Unable to set pragma: mmap_size.")
	}
	// The schema should be up-to-date by this point.
	if _, err := tx.Exec(fmt.Sprintf("PRAGMA user_version = %d", USER_VERSION)); err != nil {
		_ = tx.Rollback()
		fatal.Panic("src/database/utils.rs:318:14", "Unable to set pragma: user_version.")
	}
	if err := tx.Commit(); err != nil {
		fatal.Panic("src/database/utils.rs:319:14", "Unable to set correct pragma values.")
	}

	var linkCount int64
	_ = db.QueryRow("SELECT COUNT(id) FROM urls").Scan(&linkCount)
	if linkCount > 2000 {
		if _, err := db.Exec("PRAGMA optimize=0x10002"); err != nil {
			fatal.Panic("src/database/utils.rs:325:14", "Unable to optimize database.")
		}
	} else {
		if _, err := db.Exec(zStat1Init); err != nil {
			fatal.Panic("src/database/utils.rs:330:14", "Error inserting bootstrap table.")
		}
	}
}

// exec runs the given statements inside one transaction, aborting the
// process with the first error.
func exec(db *sql.DB, statements []string, execErr, commitErr string) {
	tx, err := db.Begin()
	if err != nil {
		fatal.Panic("src/database/utils.rs", "Unable to create transaction.")
	}
	for _, statement := range statements {
		if _, err := tx.Exec(statement); err != nil {
			_ = tx.Rollback()
			fatal.Panic("src/database/utils.rs", "%s", execErr)
		}
	}
	if err := tx.Commit(); err != nil {
		fatal.Panic("src/database/utils.rs", "%s", commitErr)
	}
}

// listObjects returns the sets of tables and indices in the database.
func listObjects(db *sql.DB) (map[string]bool, map[string]bool) {
	tables := map[string]bool{}
	indices := map[string]bool{}
	rows, err := db.Query(tableList)
	if err != nil {
		fatal.Panic("src/database/utils.rs:146:10", "Error executing database objects query.")
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var objectType, name string
		if err := rows.Scan(&objectType, &name); err != nil {
			continue
		}
		switch objectType {
		case "table":
			tables[name] = true
		case "index":
			indices[name] = true
		}
	}
	_ = rows.Err()
	return tables, indices
}

// backupKind selects the kind of database backup to create.
type backupKind int

const (
	// backupInit is created on startup.
	backupInit backupKind = iota
	// backupDaily is created by the hourly cleaner at 3 a.m.
	backupDaily
)

// manageBackups creates and rotates backups next to the database.
func manageBackups(db *sql.DB, dbPath string, kind backupKind) {
	parent := filepath.Dir(dbPath)
	dbName := filepath.Base(dbPath)
	backupDir := filepath.Join(parent, "backups")

	if err := os.MkdirAll(backupDir, 0o755); err != nil {
		fmt.Fprintf(os.Stderr, "ERROR failed to create backup directory: %v\n", err)
		return
	}

	suffix, retain := "init", 3
	if kind == backupDaily {
		suffix, retain = "daily", 7
	}
	backupPath := func(idx int) string {
		return filepath.Join(backupDir, fmt.Sprintf("%s.%s%d", dbName, suffix, idx))
	}

	// Create the backup itself, as a consistent copy of the database.
	if err := backupInto(db, backupPath(0)); err != nil {
		fmt.Fprintf(os.Stderr, "ERROR there was an error while creating the backup: %v\n", err)
		return
	}

	// Migrate legacy backups.
	if kind == backupDaily {
		entries, err := os.ReadDir(parent)
		if err == nil {
			for _, entry := range entries {
				if strings.HasPrefix(entry.Name(), dbName+".bak") {
					dailyName := strings.Replace(entry.Name(), ".bak", ".daily", 1)
					if err := os.Rename(filepath.Join(parent, entry.Name()), filepath.Join(backupDir, dailyName)); err != nil {
						fmt.Fprintf(os.Stderr, "ERROR there was an error migrating legacy backup: %v\n", err)
					}
				}
			}
		}
	}

	for i := retain - 1; i >= 0; i-- {
		if err := os.Rename(backupPath(i), backupPath(i+1)); err != nil && !os.IsNotExist(err) {
			fmt.Fprintf(os.Stderr, "ERROR failed to rotate backup %d: %v\n", i, err)
		}
	}
}

// backupInto writes a consistent copy of the database to dst, removing any
// file that is already there (VACUUM INTO refuses to overwrite).
func backupInto(db *sql.DB, dst string) error {
	if err := os.Remove(dst); err != nil && !os.IsNotExist(err) {
		return err
	}
	quoted := strings.ReplaceAll(dst, "'", "''")
	if _, err := db.Exec("VACUUM INTO '" + quoted + "'"); err != nil {
		return err
	}
	return nil
}

// Cleanup deletes expired links and maintains the database. It is run by the
// hourly background worker.
func Cleanup(db *sql.DB, path string, useWALMode bool) {
	now := nowSec()
	if hour := now / 3600 % 24; hour == 3 {
		manageBackups(db, path, backupDaily)
	}

	if _, err := db.Exec(cleanup, sql.Named("now", now)); err != nil {
		fmt.Fprintf(os.Stderr, "ERROR cleaning expired links: %v\n", err)
		return
	}

	if useWALMode {
		var busy, log, checkpointed int
		if err := db.QueryRow("PRAGMA wal_checkpoint(RESTART)").Scan(&busy, &log, &checkpointed); err == nil && busy == -1 {
			fatal.Panic("src/database/utils.rs:48:10", "Unable to create WAL checkpoint.")
		}
	}
	var freelist int
	_ = db.QueryRow("PRAGMA freelist_count").Scan(&freelist)
	if freelist > 5000 {
		if _, err := db.Exec("VACUUM"); err != nil {
			return
		}
	}
	var linkCount int64
	_ = db.QueryRow("SELECT COUNT(id) FROM urls").Scan(&linkCount)
	if linkCount > 2000 {
		if _, err := db.Exec("PRAGMA optimize"); err != nil {
			return
		}
	}
}
