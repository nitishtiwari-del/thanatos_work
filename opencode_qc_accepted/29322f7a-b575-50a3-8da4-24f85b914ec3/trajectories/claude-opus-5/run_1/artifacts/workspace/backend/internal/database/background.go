// SPDX-FileCopyrightText: 2023-2026 Sayantan Santra <sayantan.santra689@gmail.com>
// SPDX-License-Identifier: MIT

package database

import (
	"database/sql"
	"log"
	"time"
)

// HitUpdate is a queued hit change for a shortlink. Reset drops the pending
// increments for a link instead of adding one.
type HitUpdate struct {
	Link  string
	Reset bool
}

// hitsFlushInterval and hitsFlushCount decide when pending hits are written.
const (
	hitsFlushInterval = 500 * time.Millisecond
	hitsFlushCount    = 500
)

// StartHitsWorker writes pending hits every 500ms, or once 500 distinct links
// are waiting.
func StartHitsWorker(db *DB, updates <-chan HitUpdate) {
	go func() {
		pending := map[string]int64{}
		update := func(u HitUpdate) {
			if u.Reset {
				delete(pending, u.Link)
			} else {
				pending[u.Link]++
			}
		}
		for first := range updates {
			update(first)
			deadline := time.After(hitsFlushInterval)
		collect:
			for len(pending) < hitsFlushCount {
				select {
				case u, ok := <-updates:
					if !ok {
						break collect
					}
					update(u)
				case <-deadline:
					break collect
				}
			}
			if len(pending) > 0 {
				db.AddHits(pending)
				pending = map[string]int64{}
			}
		}
	}()
}

// StartCleaner removes expired links once an hour.
func StartCleaner(db *DB, useWALMode bool) {
	go func() {
		log.Printf("INFO  Starting database cleanup service, will run once every hour.")
		ticker := time.NewTicker(time.Hour)
		defer ticker.Stop()
		for {
			db.Cleanup(useWALMode)
			<-ticker.C
		}
	}()
}

// Cleanup deletes expired links and keeps the database tidy.
func (db *DB) Cleanup(useWALMode bool) {
	if time.Now().Hour() == 3 {
		log.Printf("INFO  Doing a scheduled daily backup.")
		if err := db.manageBackups(backupDaily); err != nil {
			log.Printf("ERROR %v", err)
		}
	}

	res, err := db.writer.Exec(cleanupQuery, sql.Named("now", now()))
	if err != nil {
		panic("Error cleaning expired links.")
	}
	switch affected, _ := res.RowsAffected(); affected {
	case 0:
	case 1:
		log.Printf("INFO  1 expired link was deleted.")
	default:
		log.Printf("INFO  %d expired links were deleted.", affected)
	}

	if useWALMode {
		var busy, logFrames, checkpointed int64
		if err := db.writer.QueryRow("PRAGMA wal_checkpoint(RESTART)").
			Scan(&busy, &logFrames, &checkpointed); err != nil {
			log.Printf("WARN  Error while creating checkpoint: %v", err)
			panic("Unable to create WAL checkpoint.")
		}
		if checkpointed == -1 {
			panic("Unable to create WAL checkpoint.")
		}
	}

	var freelistCount int64
	if err := db.writer.QueryRow("PRAGMA freelist_count").Scan(&freelistCount); err != nil {
		panic("failed to get freelist_count")
	}
	// roughly 20 MB with 4 KiB pages
	if freelistCount > 5000 {
		if _, err := db.writer.Exec("VACUUM"); err != nil {
			panic("failed to vacuum database")
		}
	}
	if db.linkCount() > 2000 {
		if _, err := db.writer.Exec("PRAGMA optimize"); err != nil {
			panic("Unable to optimize database.")
		}
	}
}
