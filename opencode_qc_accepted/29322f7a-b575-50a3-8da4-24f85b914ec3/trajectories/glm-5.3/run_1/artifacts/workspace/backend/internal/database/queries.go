// SPDX-FileCopyrightText: 2023-2026 Sayantan Santra <sayantan.santra689@gmail.com>
// SPDX-License-Identifier: MIT

// Package database holds the SQLite schema, migrations and link operations.
package database

// APPLICATION_ID must never be changed: it marks the file as a Chhoto URL
// database (the big-endian interpretation of "chht").
const APPLICATION_ID = int32(0x63686874)

// USER_VERSION is incremented on schema changes.
const USER_VERSION = 4

// SQL statements, matching the original byte for byte.
const (
	// findURL looks up a full row for /api/expand.
	findURL = `
SELECT long_url, hits, expiry_time, notes FROM urls
  WHERE short_url = :short
    AND (
      expiry_time IS NULL 
      OR expiry_time > :now
    )`

	// findLink resolves a shortlink to its long URL.
	findLink = `
SELECT long_url FROM urls 
  WHERE short_url = :short 
    AND (
      expiry_time IS NULL 
      OR expiry_time > :now
    )`

	// addHit increments the hit counter of a link.
	addHit = `
UPDATE urls 
  SET hits = hits + :count
  WHERE short_url = :short`

	// addLink inserts a link or replaces an expired one.
	addLink = `
INSERT INTO urls
  (long_url, short_url, hits, expiry_time, notes)
  VALUES (:long, :short, 0, :expiry, :notes)
ON CONFLICT(short_url) DO UPDATE 
  SET long_url = :long, hits = 0, expiry_time = :expiry, notes = :notes
  WHERE short_url = :short 
    AND expiry_time <= :now
    AND expiry_time IS NOT NULL`

	// deleteLink removes a link.
	deleteLink = `DELETE FROM urls WHERE short_url = :short`

	// urlsTableSchema creates the urls table (the version without
	// expiry_time is only ever created through migrations).
	urlsTableSchema = `
CREATE TABLE urls (
  id INTEGER PRIMARY KEY,
  short_url TEXT NOT NULL,
  long_url TEXT NOT NULL,
  hits INTEGER NOT NULL,
  expiry_time INTEGER,
  notes TEXT
)`

	// cleanup removes expired links.
	cleanup = `DELETE FROM urls WHERE :now >= expiry_time AND expiry_time IS NOT NULL`

	// tableList lists the tables and indices of the database.
	tableList = `
SELECT type, name FROM sqlite_master
  WHERE type IN ('table', 'index') 
    AND name NOT LIKE 'sqlite_%'`

	// ftsTableSchema creates the full text search index.
	ftsTableSchema = `
CREATE VIRTUAL TABLE urls_fts USING fts5(
  long_url, short_url, notes,
  content='urls',
  content_rowid='id',
  tokenize='trigram remove_diacritics 2'
)`

	// urlsMigration3 clones data into the rebuilt urls table.
	urlsMigration3 = `
INSERT INTO urls (long_url, short_url, hits, expiry_time, notes)
  SELECT long_url, short_url, hits, NULLIF(expiry_time,0), NULLIF(notes,'')
  FROM urls_old       
  ORDER BY id`

	// editLink updates an existing link.
	editLink = `
UPDATE urls
  SET
    long_url = :long,
    hits = COALESCE(:hits, hits),
    notes = COALESCE(:notes, notes),
    expiry_time = COALESCE(:expiry, expiry_time)
  WHERE short_url = :short
    AND (expiry_time IS NULL OR expiry_time > :now)
`

	// zStat1Init seeds the query planner with a bootstrap stat1 table.
	zStat1Init = `ANALYZE sqlite_schema;DELETE FROM sqlite_stat1;
INSERT INTO sqlite_stat1(tbl,idx,stat)VALUES('urls_fts_config','urls_fts_config','1 1'),
('urls_fts_docsize',NULL,'110003'),('urls_fts_idx','urls_fts_idx','5977 352 1'),
('urls','idx_expiry_time','110003 809'),('urls','idx_short_url','110003 1'),
('urls_fts_data',NULL,'6842');ANALYZE sqlite_schema;`
)

// ftsTriggers keep the FTS index in sync with the urls table.
var ftsTriggers = []string{
	`
CREATE TRIGGER urls_insert
AFTER INSERT ON urls BEGIN
  INSERT INTO urls_fts(rowid, long_url, short_url, notes)
  VALUES (new.id, new.long_url, new.short_url, new.notes);
END`,
	`
CREATE TRIGGER urls_delete
AFTER DELETE ON urls BEGIN
  INSERT INTO urls_fts(urls_fts, rowid, long_url, short_url, notes)
  VALUES('delete', old.id, old.long_url, old.short_url, old.notes);
END`,
	`
CREATE TRIGGER urls_update
AFTER UPDATE ON urls BEGIN
  INSERT INTO urls_fts(urls_fts, rowid, long_url, short_url, notes)
  VALUES('delete', old.id, old.long_url, old.short_url, old.notes);
  INSERT INTO urls_fts(rowid, long_url, short_url, notes)
  VALUES (new.id, new.long_url, new.short_url, new.notes);
END`,
}

// getAllQueries contains the four variants of the list query: standard,
// cursor, standard + FTS filter, and cursor + FTS filter.
var getAllQueries = [4]string{
	`
SELECT short_url, long_url, hits, expiry_time, notes FROM (
  SELECT t.id, t.short_url, t.long_url, t.hits, t.expiry_time, t.notes
  FROM urls AS t
  WHERE (
    t.expiry_time IS NULL
    OR t.expiry_time > :now
  ) 
  ORDER BY t.id DESC
  LIMIT :size OFFSET :offset
) 
ORDER BY id ASC`,
	`
SELECT short_url, long_url, hits, expiry_time, notes FROM (
  SELECT t.id, t.short_url, t.long_url, t.hits, t.expiry_time, t.notes
  FROM urls AS t
  JOIN urls AS u
    ON u.short_url = :pos
  WHERE
    t.id < u.id
  AND (
    t.expiry_time IS NULL
    OR t.expiry_time > :now
  ) 
  ORDER BY t.id DESC
  LIMIT :size
) ORDER BY id ASC`,
	`
SELECT short_url, long_url, hits, expiry_time, notes FROM (
  SELECT t.id, t.short_url, t.long_url, t.hits, t.expiry_time, t.notes
  FROM urls AS t
  JOIN urls_fts AS f
    ON t.id = f.rowid
  WHERE (
    t.expiry_time IS NULL
    OR t.expiry_time > :now
    )
  AND urls_fts MATCH :filter
  ORDER BY t.id DESC
  LIMIT :size OFFSET :offset
)
ORDER BY id ASC`,
	`
SELECT short_url, long_url, hits, expiry_time, notes FROM (
  SELECT t.id, t.short_url, t.long_url, t.hits, t.expiry_time, t.notes
  FROM urls AS t
  JOIN urls AS u
    ON u.short_url = :pos
  JOIN urls_fts AS f
    ON t.id = f.rowid
  WHERE
    t.id < u.id
    AND (
      t.expiry_time IS NULL
      OR t.expiry_time > :now
    )
    AND urls_fts MATCH :filter
  ORDER BY t.id DESC
  LIMIT :size
)
ORDER BY id ASC`,
}
