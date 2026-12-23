package vault

import (
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite" // registers the "sqlite" driver
)

// store reads and writes the SQLite file. It only ever handles sealed data:
// neither passwords nor keys in readable form reach this layer.
type store struct {
	db *sql.DB
}

// header is the only row of the vault table: everything needed to turn
// the master password into the vault key.
type header struct {
	kdf       kdfParams
	salt      []byte
	sealedKey []byte
}

const formatVersion = 1

// user_version is a number SQLite keeps in the file for the application's own use.
const schema = `
BEGIN;
CREATE TABLE vault (
	id                INTEGER PRIMARY KEY CHECK (id = 1), -- a file holds one vault
	kdf_time          INTEGER NOT NULL,
	kdf_memory_kib    INTEGER NOT NULL,
	kdf_threads       INTEGER NOT NULL,
	salt              BLOB    NOT NULL,
	sealed_key        BLOB    NOT NULL,
	auto_lock_minutes INTEGER NOT NULL DEFAULT 5
) STRICT;
CREATE TABLE entries (
	id     TEXT PRIMARY KEY,
	sealed BLOB NOT NULL
) STRICT;
PRAGMA user_version = 1;
COMMIT;`

func openStore(path string) (*store, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return nil, err
	}
	// secure_delete overwrites deleted rows with zeros instead of only unlinking them.
	db, err := sql.Open("sqlite", path+"?_pragma=secure_delete(1)&_pragma=busy_timeout(2000)")
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1) // one user, so one connection; it also rules out "database is locked"
	s := &store{db}
	if err := s.prepareSchema(); err != nil {
		db.Close()
		return nil, err
	}
	return s, nil
}

func (s *store) prepareSchema() error {
	var version int
	if err := s.db.QueryRow("PRAGMA user_version").Scan(&version); err != nil {
		return fmt.Errorf("read the vault file: %w", err)
	}
	switch version {
	case 0: // new, empty file
		_, err := s.db.Exec(schema)
		return err
	case formatVersion:
		return nil
	default:
		return ErrNewerFormat
	}
}

func (s *store) hasHeader() (bool, error) {
	var found bool
	err := s.db.QueryRow("SELECT EXISTS (SELECT 1 FROM vault)").Scan(&found)
	return found, err
}

func (s *store) header() (header, error) {
	var h header
	var time, memoryKiB, threads int64
	err := s.db.QueryRow("SELECT kdf_time, kdf_memory_kib, kdf_threads, salt, sealed_key FROM vault").
		Scan(&time, &memoryKiB, &threads, &h.salt, &h.sealedKey)
	if errors.Is(err, sql.ErrNoRows) {
		return header{}, ErrNoVault
	}
	if err != nil {
		return header{}, err
	}
	if time < 1 || time > maxTime ||
		memoryKiB < minMemoryKiB || memoryKiB > maxMemoryKiB ||
		threads < 1 || threads > maxThreads {
		return header{}, ErrDamaged
	}
	h.kdf = kdfParams{Time: uint32(time), MemoryKiB: uint32(memoryKiB), Threads: uint8(threads)}
	return h, nil
}

func (s *store) insertHeader(h header) error {
	_, err := s.db.Exec(`INSERT INTO vault (id, kdf_time, kdf_memory_kib, kdf_threads, salt, sealed_key)
		VALUES (1, ?, ?, ?, ?, ?)`,
		h.kdf.Time, h.kdf.MemoryKiB, h.kdf.Threads, h.salt, h.sealedKey)
	return err
}

func (s *store) updateHeader(h header) error {
	_, err := s.db.Exec("UPDATE vault SET kdf_time = ?, kdf_memory_kib = ?, kdf_threads = ?, salt = ?, sealed_key = ?",
		h.kdf.Time, h.kdf.MemoryKiB, h.kdf.Threads, h.salt, h.sealedKey)
	return err
}

func (s *store) autoLockMinutes() (int, error) {
	var minutes int
	err := s.db.QueryRow("SELECT auto_lock_minutes FROM vault").Scan(&minutes)
	return minutes, err
}

func (s *store) setAutoLockMinutes(minutes int) error {
	_, err := s.db.Exec("UPDATE vault SET auto_lock_minutes = ?", minutes)
	return err
}

func (s *store) entry(id string) ([]byte, error) {
	var sealed []byte
	err := s.db.QueryRow("SELECT sealed FROM entries WHERE id = ?", id).Scan(&sealed)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	return sealed, err
}

// putEntries adds or replaces all the rows, or none of them.
func (s *store) putEntries(rows []entryRow) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback() // does nothing after the commit
	for _, row := range rows {
		if _, err := tx.Exec(`INSERT INTO entries (id, sealed) VALUES (?, ?)
			ON CONFLICT (id) DO UPDATE SET sealed = excluded.sealed`, row.id, row.sealed); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (s *store) deleteEntry(id string) error {
	result, err := s.db.Exec("DELETE FROM entries WHERE id = ?", id)
	if err != nil {
		return err
	}
	if n, err := result.RowsAffected(); err != nil || n == 0 {
		return errors.Join(err, ErrNotFound)
	}
	return nil
}

type entryRow struct {
	id     string
	sealed []byte
}

func (s *store) entries() ([]entryRow, error) {
	rows, err := s.db.Query("SELECT id, sealed FROM entries")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var all []entryRow
	for rows.Next() {
		var r entryRow
		if err := rows.Scan(&r.id, &r.sealed); err != nil {
			return nil, err
		}
		all = append(all, r)
	}
	return all, rows.Err()
}
