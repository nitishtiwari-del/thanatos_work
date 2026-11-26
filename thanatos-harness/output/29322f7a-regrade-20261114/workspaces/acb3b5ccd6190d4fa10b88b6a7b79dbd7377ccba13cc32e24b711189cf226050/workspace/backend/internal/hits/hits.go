// SPDX-FileCopyrightText: 2023-2026 Sayantan Santra <sayantan.santra689@gmail.com>
// SPDX-License-Identifier: MIT

// Package hits batches hit counter updates: it collects the accesses of the
// last half second, or of five hundred distinct links, and writes them in one
// transaction, the way the original's background worker does.
package hits

import (
	"time"

	"chhoto-url/internal/database"
)

// flushAfter is how long the worker collects before it writes.
const flushAfter = 500 * time.Millisecond

// maxPending is the number of distinct links that force an early flush.
const maxPending = 500

// Queue carries the hit updates to the worker.
type Queue struct {
	ch       chan update
	db       *database.DB
	done     chan struct{}
	finished chan struct{}
}

// update is one queued access: either an increment, or a reset that also drops
// the increments collected so far.
type update struct {
	link  string
	reset bool
}

// New starts the worker for the given database.
func New(db *database.DB) *Queue {
	q := &Queue{
		ch:       make(chan update, 1024),
		db:       db,
		done:     make(chan struct{}),
		finished: make(chan struct{}),
	}
	go q.run()
	return q
}

// Add queues an increment for the link.
func (q *Queue) Add(link string) {
	q.ch <- update{link: link}
}

// Reset queues a counter reset for the link, discarding the increments
// collected for it so far.
func (q *Queue) Reset(link string) {
	q.ch <- update{link: link, reset: true}
}

// Close stops the worker, flushing what is left.
func (q *Queue) Close() {
	close(q.done)
	<-q.finished
}

// run collects updates and flushes them to the database.
func (q *Queue) run() {
	defer close(q.finished)
	pending := map[string]int64{}
	for {
		select {
		case <-q.done:
			q.drain(pending)
			if len(pending) > 0 {
				q.flush(pending)
			}
			return
		case first := <-q.ch:
			apply(first, pending)
			deadline := time.NewTimer(flushAfter)
		collect:
			for len(pending) < maxPending {
				select {
				case up := <-q.ch:
					apply(up, pending)
				case <-deadline.C:
					break collect
				case <-q.done:
					q.drain(pending)
					if len(pending) > 0 {
						q.flush(pending)
					}
					return
				}
			}
			if len(pending) > 0 {
				q.flush(pending)
			}
			if !deadline.Stop() {
				select {
				case <-deadline.C:
				default:
				}
			}
		}
	}
}

// drain applies every update that is already queued.
func (q *Queue) drain(pending map[string]int64) {
	for {
		select {
		case up := <-q.ch:
			apply(up, pending)
		default:
			return
		}
	}
}

// apply folds one update into the pending map, the way the worker does.
func apply(up update, pending map[string]int64) {
	if up.reset {
		delete(pending, up.link)
	} else {
		pending[up.link]++
	}
}

// flush writes the collected updates to the database and clears them.
func (q *Queue) flush(pending map[string]int64) {
	q.db.AddHits(pending)
	for k := range pending {
		delete(pending, k)
	}
}

// Cleaner runs the database cleanup once an hour, exactly like the original's
// background job.
type Cleaner struct {
	db       *database.DB
	useWAL   bool
	done     chan struct{}
	finished chan struct{}
}

// NewCleaner starts the hourly cleanup.
func NewCleaner(db *database.DB, useWALMode bool) *Cleaner {
	c := &Cleaner{
		db:       db,
		useWAL:   useWALMode,
		done:     make(chan struct{}),
		finished: make(chan struct{}),
	}
	go c.run()
	return c
}

// Close stops the cleaner.
func (c *Cleaner) Close() {
	close(c.done)
	<-c.finished
}

// run cleans the database once at startup and then once an hour, which is
// what the interval the original uses does. A cleanup that panics takes only
// this worker down, the way a panicking task of the original does, and leaves
// the server serving.
func (c *Cleaner) run() {
	defer close(c.finished)
	if !c.clean() {
		return
	}
	ticker := time.NewTicker(time.Hour)
	defer ticker.Stop()
	for {
		select {
		case <-c.done:
			return
		case <-ticker.C:
			if !c.clean() {
				return
			}
		}
	}
}

// clean runs one cleanup, reporting whether the worker stays alive.
func (c *Cleaner) clean() (alive bool) {
	defer func() {
		if recover() != nil {
			alive = false
		}
	}()
	c.db.Cleanup(c.useWAL)
	return true
}
