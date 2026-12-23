package vault

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

const next = "a completely new password"

// newBackup returns a backup of a vault with one entry.
func newBackup(t *testing.T) (v *Vault, id, backup string) {
	t.Helper()
	v, _ = newVault(t)
	id = save(t, v, bank).ID
	backup = filepath.Join(t.TempDir(), "backup.db")
	if err := v.Backup(backup); err != nil {
		t.Fatal(err)
	}
	return v, id, backup
}

func TestBackupIsAWorkingVault(t *testing.T) {
	_, id, backup := newBackup(t)

	copied := openVault(t, backup)
	if err := copied.Unlock(master); err != nil {
		t.Fatal(err)
	}
	if got := get(t, copied, id); got.Fields != bank {
		t.Errorf("entry in the backup = %+v, want %+v", got.Fields, bank)
	}
}

func TestBackupReplacesAnOlderOne(t *testing.T) {
	v, _, backup := newBackup(t)
	second := save(t, v, Fields{Title: "Added later"}).ID

	if err := v.Backup(backup); err != nil {
		t.Fatal(err)
	}

	copied := openVault(t, backup)
	if err := copied.Unlock(master); err != nil {
		t.Fatal(err)
	}
	get(t, copied, second)
	if files, _ := os.ReadDir(filepath.Dir(backup)); len(files) != 1 {
		t.Errorf("the folder has %d files, want only the backup", len(files))
	}
}

func TestBackupRefusesTheVaultItself(t *testing.T) {
	v, path := newVault(t)

	wantErr(t, v.Backup(path), ErrSameFile)
	wantErr(t, v.Backup(filepath.Join(filepath.Dir(path), "VAULT.DB")), ErrSameFile) // Windows ignores the case
}

func TestRestoreBringsTheBackupBack(t *testing.T) {
	v, id, backup := newBackup(t)
	original := readFile(t, backup)
	if err := v.Delete(id); err != nil {
		t.Fatal(err)
	}
	later := save(t, v, Fields{Title: "Added later"}).ID
	if err := v.ChangeMaster(master, next); err != nil {
		t.Fatal(err)
	}

	replaced, err := v.RestoreBackup(backup)
	if err != nil {
		t.Fatal(err)
	}

	if !v.Locked() {
		t.Error("the vault is still unlocked with the key of the replaced one")
	}
	if err := v.Unlock(master); err != nil {
		t.Fatal(err)
	}
	get(t, v, id)
	if !bytes.Equal(readFile(t, backup), original) {
		t.Error("restoring changed the backup")
	}

	// Nothing is lost if the user has picked the wrong file.
	old := openVault(t, replaced)
	if err := old.Unlock(next); err != nil {
		t.Fatal(err)
	}
	get(t, old, later)
}

func TestRestoreOnANewComputer(t *testing.T) {
	_, id, backup := newBackup(t)
	v := openVault(t, filepath.Join(t.TempDir(), "vault.db"))

	replaced, err := v.RestoreBackup(backup)

	if err != nil || replaced != "" {
		t.Fatalf("RestoreBackup = %q, %v, want nothing to be replaced", replaced, err)
	}
	if err := v.Unlock(master); err != nil {
		t.Fatal(err)
	}
	get(t, v, id)
}

func TestRestoreRefusesOtherFiles(t *testing.T) {
	v, path := newVault(t)
	id := save(t, v, bank).ID
	folder := t.TempDir()
	text, empty, newer := filepath.Join(folder, "notes.txt"), filepath.Join(folder, "empty.db"), filepath.Join(folder, "newer.db")
	for file, content := range map[string]string{
		text:  "This is a plain text file, long enough to be read as a database header by mistake.",
		empty: "",
	} {
		if err := os.WriteFile(file, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	future := openVault(t, newer)
	execSQL(t, future, "PRAGMA user_version = 2")
	future.Close()

	for file, want := range map[string]error{text: ErrNotABackup, empty: ErrNotABackup, newer: ErrNewerFormat} {
		_, err := v.RestoreBackup(file)
		wantErr(t, err, want)
	}

	get(t, v, id) // the vault is as it was, even still unlocked
	if files, _ := os.ReadDir(filepath.Dir(path)); len(files) != 1 {
		t.Errorf("the vault folder has %d files, want only the vault", len(files))
	}
}
