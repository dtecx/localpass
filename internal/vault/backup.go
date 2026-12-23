package vault

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Backup writes a copy of the vault to the given path. The copy is encrypted
// like the vault itself and opens with the current master password.
func (v *Vault) Backup(path string) error {
	v.mu.Lock()
	defer v.mu.Unlock()

	if same, err := sameFile(path, v.Path); err != nil || same {
		return errors.Join(err, ErrSameFile)
	}
	return copyFile(v.Path, path)
}

// RestoreBackup puts a backup in the place of the vault and leaves it locked,
// because it opens with the master password from the time of the backup. The
// vault that was there stays in the same folder, under the returned name.
func (v *Vault) RestoreBackup(path string) (replaced string, err error) {
	v.mu.Lock()
	defer v.mu.Unlock()

	// Check a copy: opening the file itself could change it.
	incoming := v.Path + ".restore"
	if err := copyFile(path, incoming); err != nil {
		return "", err
	}
	defer os.Remove(incoming) // does nothing after the rename
	if err := checkBackup(incoming); err != nil {
		return "", err
	}
	exists, err := v.store.hasHeader()
	if err != nil {
		return "", err
	}
	if exists {
		name := strings.TrimSuffix(v.Path, filepath.Ext(v.Path))
		replaced = name + time.Now().Format("-2006-01-02-150405") + filepath.Ext(v.Path)
		if err := copyFile(v.Path, replaced); err != nil {
			return "", err
		}
	}

	clear(v.key)
	v.key = nil
	v.store.db.Close()
	err = os.Rename(incoming, v.Path)
	s, openErr := openStore(v.Path) // also after a failed rename: the old vault is still there
	if openErr == nil {
		v.store = s
	}
	return replaced, errors.Join(err, openErr)
}

func checkBackup(path string) error {
	s, err := openStore(path)
	if errors.Is(err, ErrNewerFormat) {
		return err
	}
	if err != nil {
		return ErrNotABackup
	}
	defer s.db.Close()
	if found, err := s.hasHeader(); err != nil || !found {
		return ErrNotABackup
	}
	return nil
}

func sameFile(a, b string) (bool, error) {
	infoA, err := os.Stat(a)
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	infoB, err := os.Stat(b)
	return os.SameFile(infoA, infoB), err
}

// copyFile writes under a temporary name first, so that a full disk or a power
// cut cannot leave half a file in the place of a good one.
func copyFile(from, to string) error {
	content, err := os.ReadFile(from)
	if err != nil {
		return err
	}
	temporary, err := os.CreateTemp(filepath.Dir(to), "localpass-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(temporary.Name()) // does nothing after the rename
	_, err = temporary.Write(content)
	if err := errors.Join(err, temporary.Sync(), temporary.Close()); err != nil {
		return err
	}
	return os.Rename(temporary.Name(), to)
}
