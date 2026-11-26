// SPDX-FileCopyrightText: 2023-2026 Sayantan Santra <sayantan.santra689@gmail.com>
// SPDX-License-Identifier: MIT

package database

import (
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
)

type backupType int

const (
	backupInit backupType = iota
	backupDaily
)

// manageBackups writes a fresh backup next to the database and rotates the
// older ones, keeping 3 init and 7 daily backups.
func (db *DB) manageBackups(kind backupType) error {
	dbPath := db.path
	parent := filepath.Dir(dbPath)
	dbName := filepath.Base(dbPath)
	backupDir := filepath.Join(parent, "backups")

	if err := os.MkdirAll(backupDir, 0o777); err != nil {
		return fmt.Errorf("failed to create backup directory: %w", err)
	}

	suffix, retain := "init", 3
	if kind == backupDaily {
		suffix, retain = "daily", 7
		log.Printf("INFO  Creating a daily backup of the database.")
	} else {
		log.Printf("INFO  Creating an init backup of the database.")
	}

	backupPath := func(idx int) string {
		return filepath.Join(backupDir, fmt.Sprintf("%s.%s%d", dbName, suffix, idx))
	}

	if err := db.backupTo(backupPath(0)); err != nil {
		return fmt.Errorf("there was an error while creating the backup: %w", err)
	}

	if kind == backupDaily {
		db.migrateLegacyBackups(parent, backupDir, dbName)
	}

	for i := retain - 1; i >= 0; i-- {
		if err := os.Rename(backupPath(i), backupPath(i+1)); err != nil &&
			!errors.Is(err, os.ErrNotExist) {
			log.Printf("ERROR Failed to rotate backup %d: %v", i, err)
		}
	}
	return nil
}

// backupTo writes a consistent copy of the database to path.
func (db *DB) backupTo(path string) error {
	if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	_, err := db.writer.Exec("VACUUM INTO ?", path)
	return err
}

// migrateLegacyBackups moves backups made by older releases into the backup
// directory, renaming them to the current scheme.
func (db *DB) migrateLegacyBackups(parent, backupDir, dbName string) {
	entries, err := os.ReadDir(parent)
	if err != nil {
		return
	}
	prefix := dbName + ".bak"
	for _, entry := range entries {
		name := entry.Name()
		if !strings.HasPrefix(name, prefix) {
			continue
		}
		dailyName := strings.Replace(name, ".bak", ".daily", 1)
		if err := os.Rename(filepath.Join(parent, name),
			filepath.Join(backupDir, dailyName)); err != nil {
			log.Printf("ERROR There was an error migrating legacy backup: %v", err)
		}
	}
}
