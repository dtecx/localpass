package vault

import (
	"crypto/rand"
	"fmt"
	"time"
)

// Import adds many entries, or none if one of them is not valid. It skips those
// that the vault already has, so importing the same file twice does no harm.
func (v *Vault) Import(list []Fields) (added int, err error) {
	v.mu.Lock()
	defer v.mu.Unlock()

	known := map[Fields]bool{}
	if err := v.each(func(e Entry) { known[e.Fields] = true }); err != nil {
		return 0, err
	}
	now := time.Now().UTC()
	var rows []entryRow
	for _, f := range list {
		f, err := f.prepare()
		if err != nil {
			return 0, fmt.Errorf("%q: %w", f.Title, err)
		}
		if known[f] {
			continue
		}
		known[f] = true
		e := Entry{ID: rand.Text(), Fields: f, CreatedAt: now, UpdatedAt: now, PasswordAt: now}
		sealed, err := sealEntry(v.key, e)
		if err != nil {
			return 0, err
		}
		rows = append(rows, entryRow{e.ID, sealed})
	}
	return len(rows), v.store.putEntries(rows)
}

// Export returns all entries that are not in the trash. It asks for the master
// password again, because the result is no longer protected by anything.
func (v *Vault) Export(master string) ([]Fields, error) {
	v.mu.Lock()
	defer v.mu.Unlock()

	if v.key == nil {
		return nil, ErrLocked
	}
	h, err := v.store.header()
	if err != nil {
		return nil, err
	}
	if _, err := h.openKey(master); err != nil {
		return nil, err
	}
	var list []Fields
	err = v.each(func(e Entry) {
		if e.DeletedAt.IsZero() {
			list = append(list, e.Fields)
		}
	})
	return list, err
}

// each decrypts all entries one after another and leaves out the damaged ones.
func (v *Vault) each(use func(Entry)) error {
	if v.key == nil {
		return ErrLocked
	}
	rows, err := v.store.entries()
	if err != nil {
		return err
	}
	for _, row := range rows {
		var e Entry
		if openEntry(v.key, row.id, row.sealed, &e) == nil {
			use(e)
		}
	}
	return nil
}
