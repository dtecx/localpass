// Package vault keeps login details encrypted in a single SQLite file.
//
// Two keys protect the data. The master password gives the first one through
// Argon2id, and that key only opens the second: a random vault key, which
// encrypts the entries. Changing the master password therefore re-encrypts
// 32 bytes, not the whole vault.
package vault

import (
	"crypto/rand"
	"errors"
	"fmt"
	"slices"
	"sync"
	"time"
	"unicode/utf8"
)

const (
	minMasterLength = 12

	defaultAutoLock = 5 // minutes
	maxAutoLock     = 60
)

// Errors the user can act on. The interface shows their text as it is.
var (
	ErrNoVault       = errors.New("no vault has been created yet")
	ErrExists        = errors.New("a vault already exists")
	ErrLocked        = errors.New("the vault is locked")
	ErrWrongPassword = errors.New("wrong master password")
	ErrShortPassword = fmt.Errorf("the master password needs at least %d characters", minMasterLength)
	ErrWeakPassword  = errors.New("this master password is too easy to guess")
	ErrDamaged       = errors.New("the vault file is damaged")
	ErrNewerFormat   = errors.New("this vault was made by a newer version of LocalPass")
	ErrNotABackup    = errors.New("this file is not a LocalPass vault")
	ErrSameFile      = errors.New("choose another name: this file is the vault itself")
	ErrNotFound      = errors.New("this entry no longer exists")
	ErrDamagedEntry  = errors.New("this entry is damaged and cannot be read")
	ErrNoTitle       = errors.New("the title is required")
	ErrKind          = errors.New("this kind of entry does not exist")
	ErrAutoLockRange = fmt.Errorf("auto-lock can be set from 1 to %d minutes", maxAutoLock)
	ErrTooLong       = fmt.Errorf("a field is longer than %d bytes", maxFieldLength)
)

// labelKey is the seal label of the vault key.
const labelKey = "localpass/v1/vault-key"

// Vault is an encrypted store of login details. It is locked when opened,
// and it is safe to use from several goroutines.
type Vault struct {
	Path string // where the file is

	mu    sync.Mutex
	store *store
	key   []byte // the vault key; nil while the vault is locked
}

// Open opens the vault file, or prepares an empty one if there is none.
func Open(path string) (*Vault, error) {
	s, err := openStore(path)
	if err != nil {
		return nil, err
	}
	return &Vault{Path: path, store: s}, nil
}

// Close locks the vault and closes its file.
func (v *Vault) Close() error {
	v.Lock()
	return v.store.db.Close()
}

// Exists reports whether a master password has already been set.
func (v *Vault) Exists() (bool, error) {
	v.mu.Lock()
	defer v.mu.Unlock()

	return v.store.hasHeader()
}

// Create sets the master password of a new vault and leaves it unlocked.
func (v *Vault) Create(master string) error {
	v.mu.Lock()
	defer v.mu.Unlock()

	exists, err := v.store.hasHeader()
	if err != nil {
		return err
	}
	if exists {
		return ErrExists
	}
	key := make([]byte, keySize)
	rand.Read(key)
	h, err := newHeader(master, key)
	if err != nil {
		return err
	}
	if err := v.store.insertHeader(h); err != nil {
		return err
	}
	v.key = key
	return nil
}

// Unlock opens the vault with the master password. The password itself is
// stored nowhere, not even as a hash: a wrong one gives a key that fails to
// open the vault key.
func (v *Vault) Unlock(master string) error {
	v.mu.Lock()
	defer v.mu.Unlock()

	h, err := v.store.header()
	if err != nil {
		return err
	}
	key, err := h.openKey(master)
	if err != nil {
		return err
	}
	clear(v.key) // set if the vault is unlocked twice
	v.key = key
	return nil
}

// Lock forgets the vault key.
func (v *Vault) Lock() {
	v.mu.Lock()
	defer v.mu.Unlock()

	clear(v.key) // overwrite it, so that it does not wait in memory for the garbage collector
	v.key = nil
}

// Locked reports whether the vault needs the master password.
func (v *Vault) Locked() bool {
	v.mu.Lock()
	defer v.mu.Unlock()

	return v.key == nil
}

// ChangeMaster replaces the master password. Entries stay as they are, because
// only the vault key is sealed again. A copy of the file made earlier still
// opens with the old password.
func (v *Vault) ChangeMaster(current, next string) error {
	v.mu.Lock()
	defer v.mu.Unlock()

	if v.key == nil {
		return ErrLocked
	}
	old, err := v.store.header()
	if err != nil {
		return err
	}
	if err := old.check(current); err != nil {
		return err
	}
	h, err := newHeader(next, v.key)
	if err != nil {
		return err
	}
	return v.store.updateHeader(h)
}

// AutoLockMinutes is how long the vault may stay unlocked without any activity.
func (v *Vault) AutoLockMinutes() (int, error) {
	v.mu.Lock()
	defer v.mu.Unlock()

	minutes, err := v.store.autoLockMinutes()
	if err != nil {
		return 0, err
	}
	if minutes < 1 || minutes > maxAutoLock { // someone edited the file
		return defaultAutoLock, nil
	}
	return minutes, nil
}

// SetAutoLockMinutes changes the auto-lock time. There is no "never".
func (v *Vault) SetAutoLockMinutes(minutes int) error {
	v.mu.Lock()
	defer v.mu.Unlock()

	if minutes < 1 || minutes > maxAutoLock {
		return ErrAutoLockRange
	}
	if v.key == nil {
		return ErrLocked
	}
	return v.store.setAutoLockMinutes(minutes)
}

// Get returns one entry with its password.
func (v *Vault) Get(id string) (Entry, error) {
	v.mu.Lock()
	defer v.mu.Unlock()

	return v.get(id)
}

func (v *Vault) get(id string) (Entry, error) {
	if v.key == nil {
		return Entry{}, ErrLocked
	}
	sealed, err := v.store.entry(id)
	if err != nil {
		return Entry{}, err
	}
	var e Entry
	if err := openEntry(v.key, id, sealed, &e); err != nil {
		return Entry{}, err
	}
	return e, nil
}

// Save adds a new entry if the ID is empty and changes the existing one otherwise.
// It returns the entry as stored.
func (v *Vault) Save(id string, f Fields) (Entry, error) {
	v.mu.Lock()
	defer v.mu.Unlock()

	if v.key == nil {
		return Entry{}, ErrLocked
	}
	f, err := f.prepare()
	if err != nil {
		return Entry{}, err
	}
	now := time.Now().UTC()
	e := Entry{ID: rand.Text(), CreatedAt: now, PasswordAt: now}
	if id != "" {
		if e, err = v.get(id); err != nil {
			return Entry{}, err
		}
	}
	if f.Password != e.Password {
		if e.Password != "" {
			e.History = slices.Insert(e.History, 0, OldPassword{e.Password, now})
			e.History = e.History[:min(len(e.History), maxHistory)]
		}
		e.PasswordAt = now
	}
	e.Fields = f
	e.UpdatedAt = now
	return e, v.put(e)
}

// SetFavorite adds an entry to the favourites or removes it from them.
func (v *Vault) SetFavorite(id string, favorite bool) error {
	return v.change(id, func(e *Entry) { e.Favorite = favorite })
}

// Trash moves an entry to the trash, from where it can be restored.
func (v *Vault) Trash(id string) error {
	return v.change(id, func(e *Entry) { e.DeletedAt = time.Now().UTC() })
}

// Restore takes an entry out of the trash.
func (v *Vault) Restore(id string) error {
	return v.change(id, func(e *Entry) { e.DeletedAt = time.Time{} })
}

// EmptyTrash deletes everything in the trash for good.
func (v *Vault) EmptyTrash() error {
	all, err := v.Search("")
	if err != nil {
		return err
	}
	for _, s := range all {
		if !s.DeletedAt.IsZero() {
			if err := v.Delete(s.ID); err != nil {
				return err
			}
		}
	}
	return nil
}

// change edits a stored entry.
func (v *Vault) change(id string, edit func(*Entry)) error {
	v.mu.Lock()
	defer v.mu.Unlock()

	e, err := v.get(id)
	if err != nil {
		return err
	}
	edit(&e)
	return v.put(e)
}

func (v *Vault) put(e Entry) error {
	sealed, err := sealEntry(v.key, e)
	if err != nil {
		return err
	}
	return v.store.putEntries([]entryRow{{e.ID, sealed}})
}

// Delete removes an entry for good.
func (v *Vault) Delete(id string) error {
	v.mu.Lock()
	defer v.mu.Unlock()

	if v.key == nil {
		return ErrLocked
	}
	return v.store.deleteEntry(id)
}

// newHeader seals the vault key under a new master password.
func newHeader(master string, key []byte) (header, error) {
	if utf8.RuneCountInString(master) < minMasterLength {
		return header{}, ErrShortPassword
	}
	if Strength(master, "LocalPass") < minGoodStrength {
		return header{}, ErrWeakPassword
	}
	salt := make([]byte, saltSize)
	rand.Read(salt)
	masterKey := deriveKey(master, salt, defaultKDF)
	defer clear(masterKey)
	return header{kdf: defaultKDF, salt: salt, sealedKey: seal(masterKey, key, labelKey)}, nil
}

// openKey recovers the vault key.
func (h header) openKey(master string) ([]byte, error) {
	masterKey := deriveKey(master, h.salt, h.kdf)
	defer clear(masterKey)
	key, err := open(masterKey, h.sealedKey, labelKey)
	if err != nil {
		return nil, ErrWrongPassword
	}
	return key, nil
}

// check returns an error if the master password is wrong.
func (h header) check(master string) error {
	key, err := h.openKey(master)
	clear(key) // a second copy of the vault key, which must not stay in memory
	return err
}
