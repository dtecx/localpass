package vault

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

const master = "correct horse battery"

func TestMain(m *testing.M) {
	// The cheapest settings the vault accepts. The real cost would only slow the tests down.
	defaultKDF = kdfParams{Time: 1, MemoryKiB: minMemoryKiB, Threads: 1}
	os.Exit(m.Run())
}

// openVault opens the vault file at path and closes it when the test ends.
func openVault(t *testing.T, path string) *Vault {
	t.Helper()
	v, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { v.Close() })
	return v
}

// newVault creates an unlocked vault in a temporary folder.
func newVault(t *testing.T) (v *Vault, path string) {
	t.Helper()
	path = filepath.Join(t.TempDir(), "vault.db")
	v = openVault(t, path)
	if err := v.Create(master); err != nil {
		t.Fatal(err)
	}
	return v, path
}

// execSQL changes the vault file behind the back of the program, like an attacker would.
func execSQL(t *testing.T, v *Vault, query string, args ...any) {
	t.Helper()
	if _, err := v.store.db.Exec(query, args...); err != nil {
		t.Fatal(err)
	}
}

func wantErr(t *testing.T, got, want error) {
	t.Helper()
	if !errors.Is(got, want) {
		t.Errorf("error = %v, want %v", got, want)
	}
}

func wantExists(t *testing.T, v *Vault, want bool) {
	t.Helper()
	got, err := v.Exists()
	if err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Errorf("Exists = %v, want %v", got, want)
	}
}

func TestOpenCreatesMissingFolderAndHasNoVaultYet(t *testing.T) {
	// Characters that would break an unescaped database address.
	path := filepath.Join(t.TempDir(), "Zażółć #1 100% & co", "vault.db")

	v := openVault(t, path)

	wantExists(t, v, false)
	if _, err := os.Stat(path); err != nil {
		t.Errorf("vault file is not where it was asked for: %v", err)
	}
	wantErr(t, v.Unlock(master), ErrNoVault)
}

func TestCreateLeavesVaultUnlocked(t *testing.T) {
	v, _ := newVault(t)

	wantExists(t, v, true)
	if v.Locked() {
		t.Error("a vault that was just created is locked")
	}
}

func TestVaultIsLockedAfterReopening(t *testing.T) {
	v, path := newVault(t)
	v.Close()

	v = openVault(t, path)

	wantExists(t, v, true)
	if !v.Locked() {
		t.Error("a reopened vault is not locked")
	}
}

func TestUnlockNeedsTheRightPassword(t *testing.T) {
	v, _ := newVault(t)
	v.Lock()

	for _, wrong := range []string{"", "Correct horse battery", master + " "} {
		wantErr(t, v.Unlock(wrong), ErrWrongPassword)
		if !v.Locked() {
			t.Fatalf("password %q unlocked the vault", wrong)
		}
	}

	if err := v.Unlock(master); err != nil {
		t.Fatal(err)
	}
	if v.Locked() {
		t.Error("the right password did not unlock the vault")
	}
}

func TestCreateCountsCharactersNotBytes(t *testing.T) {
	v := openVault(t, filepath.Join(t.TempDir(), "vault.db"))

	wantErr(t, v.Create("zażółćgęśl1"), ErrShortPassword) // 11 characters, 18 bytes
	wantExists(t, v, false)

	if err := v.Create("zażółćgęśl1k"); err != nil { // 12 characters
		t.Error(err)
	}
}

func TestCreateRefusesAnEasyMasterPassword(t *testing.T) {
	v := openVault(t, filepath.Join(t.TempDir(), "vault.db"))

	for _, easy := range []string{"password1234", "qwertyuiop12", "aaaaaaaaaaaaaaaa", "LocalPass2026"} {
		wantErr(t, v.Create(easy), ErrWeakPassword)
	}
	wantExists(t, v, false)
}

func TestCreateNeverReplacesAnExistingVault(t *testing.T) {
	v, _ := newVault(t)

	wantErr(t, v.Create("another long password"), ErrExists)

	v.Lock()
	if err := v.Unlock(master); err != nil {
		t.Errorf("the first password stopped working: %v", err)
	}
}

func TestOpenRejectsFilesItCannotRead(t *testing.T) {
	t.Run("newer format", func(t *testing.T) {
		v, path := newVault(t)
		execSQL(t, v, "PRAGMA user_version = 2")
		v.Close()

		_, err := Open(path)

		wantErr(t, err, ErrNewerFormat)
	})
	t.Run("not a database", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "vault.db")
		content := "This is a plain text file, long enough to be read as a database header by mistake."
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}

		if _, err := Open(path); err == nil {
			t.Error("Open accepted a text file")
		}

		if got, _ := os.ReadFile(path); string(got) != content {
			t.Error("Open changed a file that is not a vault")
		}
	})
}

// argon2 panics when a cost is zero, and a huge memory cost would exhaust RAM.
// Both can only come from a damaged or tampered file.
func TestUnlockRejectsImpossibleKDFCost(t *testing.T) {
	for _, change := range []string{
		"kdf_time = 0",
		"kdf_time = 1000000",
		"kdf_memory_kib = 0",
		"kdf_memory_kib = 4000000000",
		"kdf_threads = 0",
		"kdf_threads = 256",
		"kdf_time = -1",
	} {
		t.Run(change, func(t *testing.T) {
			v, _ := newVault(t)
			v.Lock()
			execSQL(t, v, "UPDATE vault SET "+change)

			wantErr(t, v.Unlock(master), ErrDamaged)
		})
	}
}

func TestLockWipesTheKey(t *testing.T) {
	v, _ := newVault(t)
	first := v.key
	if err := v.Unlock(master); err != nil { // unlocking again makes a second copy
		t.Fatal(err)
	}
	second := v.key

	v.Lock()

	for i, key := range [][]byte{first, second} {
		if !bytes.Equal(key, make([]byte, keySize)) {
			t.Errorf("copy %d of the vault key is still in memory", i+1)
		}
	}
}
