// SPDX-FileCopyrightText: 2023-2026 Sayantan Santra <sayantan.santra689@gmail.com>
// SPDX-License-Identifier: MIT

package app

import (
	"time"

	"chhoto-url/internal/database"
)

// RunHitsWorker applies pending hit updates: it collects them for up to
// 500ms, or until 500 distinct links are pending, and writes them in one
// transaction.
func (a *App) RunHitsWorker(stop <-chan struct{}) {
	pending := map[string]int64{}
	update := func(link string, reset bool) {
		if reset {
			delete(pending, link)
		} else {
			pending[link]++
		}
	}
	flush := func() {
		if len(pending) == 0 {
			return
		}
		updates := pending
		pending = map[string]int64{}
		database.AddHits(a.db, updates)
	}
	for {
		var first database.HitUpdate
		var ok bool
		select {
		case first, ok = <-a.hits:
			if !ok {
				return
			}
		case <-stop:
			flush()
			return
		}
		update(first.Link, first.Reset)

		deadline := time.NewTimer(500 * time.Millisecond)
	collect:
		for len(pending) < 500 {
			select {
			case update2, ok2 := <-a.hits:
				if !ok2 {
					break collect
				}
				update(update2.Link, update2.Reset)
			case <-deadline.C:
				break collect
			case <-stop:
				break collect
			}
		}
		deadline.Stop()
		flush()
	}
}

// RunCleaner performs database maintenance once an hour, like the reference's
// spawn_cleaner: the first run happens immediately.
func (a *App) RunCleaner(dbPath string, stop <-chan struct{}) {
	ticker := time.NewTicker(time.Hour)
	defer ticker.Stop()
	for {
		// The first tick of the reference's interval fires immediately.
		database.Cleanup(a.db, dbPath, a.conf.UseWALMode)
		select {
		case <-ticker.C:
		case <-stop:
			return
		}
	}
}
