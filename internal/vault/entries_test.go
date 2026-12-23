package vault

import (
	"bytes"
	"os"
	"strings"
	"testing"
	"time"
)

var bank = Entry{
	Title:    "mBank",
	Username: "jan.kowalski",
	Password: "Zażółć-gęślą-42",
	URL:      "https://online.mbank.pl",
	Notes:    "PIN w sejfie",
}

func save(t *testing.T, v *Vault, e Entry) Entry {
	t.Helper()
	saved, err := v.Save(e)
	if err != nil {
		t.Fatal(err)
	}
	return saved
}

func get(t *testing.T, v *Vault, id string) Entry {
	t.Helper()
	e, err := v.Get(id)
	if err != nil {
		t.Fatal(err)
	}
	return e
}

func TestSavedEntrySurvivesReopening(t *testing.T) {
	v, path := newVault(t)
	id := save(t, v, bank).ID
	v.Close()

	v = openVault(t, path)
	if err := v.Unlock(master); err != nil {
		t.Fatal(err)
	}
	got := get(t, v, id)

	want := bank
	want.ID, want.CreatedAt, want.UpdatedAt = got.ID, got.CreatedAt, got.UpdatedAt
	if got != want {
		t.Errorf("Get = %+v, want %+v", got, want)
	}
	if age := time.Since(got.CreatedAt); age < 0 || age > time.Minute {
		t.Errorf("CreatedAt = %v, want about now", got.CreatedAt)
	}
}

func TestSaveChangesAnExistingEntry(t *testing.T) {
	v, _ := newVault(t)
	first := save(t, v, bank)

	edited := first
	edited.Password = "new password"
	edited.CreatedAt = time.Time{} // the interface may send anything here
	save(t, v, edited)

	got := get(t, v, first.ID)
	if got.Password != "new password" || got.Title != "mBank" {
		t.Errorf("after editing: %+v", got)
	}
	if !got.CreatedAt.Equal(first.CreatedAt) {
		t.Errorf("editing changed CreatedAt from %v to %v", first.CreatedAt, got.CreatedAt)
	}
	if got.UpdatedAt.Before(first.UpdatedAt) {
		t.Errorf("UpdatedAt went back from %v to %v", first.UpdatedAt, got.UpdatedAt)
	}
}

func TestSaveRejectsBadEntries(t *testing.T) {
	v, _ := newVault(t)

	_, err := v.Save(Entry{Title: " \t ", Password: "x"})
	wantErr(t, err, ErrNoTitle)

	_, err = v.Save(Entry{Title: "a", Notes: strings.Repeat("n", 10_001)})
	wantErr(t, err, ErrTooLong)

	_, err = v.Save(Entry{ID: "no-such-id", Title: "a"})
	wantErr(t, err, ErrNotFound)
}

func TestDeletedEntryIsGone(t *testing.T) {
	v, path := newVault(t)
	kept, removed := save(t, v, bank), save(t, v, Entry{Title: "Old forum", Password: "x"})
	var sealed []byte
	if err := v.store.db.QueryRow("SELECT sealed FROM entries WHERE id = ?", removed.ID).Scan(&sealed); err != nil {
		t.Fatal(err)
	}

	if err := v.Delete(removed.ID); err != nil {
		t.Fatal(err)
	}

	_, err := v.Get(removed.ID)
	wantErr(t, err, ErrNotFound)
	wantErr(t, v.Delete(removed.ID), ErrNotFound)
	get(t, v, kept.ID)
	v.Close()
	if bytes.Contains(readFile(t, path), sealed) {
		t.Error("the sealed data of a deleted entry is still in the file")
	}
}

func TestLockedVaultRefusesEverything(t *testing.T) {
	v, _ := newVault(t)
	id := save(t, v, bank).ID
	v.Lock()

	_, err := v.Get(id)
	wantErr(t, err, ErrLocked)
	_, err = v.Save(bank)
	wantErr(t, err, ErrLocked)
	wantErr(t, v.Delete(id), ErrLocked)
}

func TestVaultFileShowsNothingReadable(t *testing.T) {
	v, path := newVault(t)
	save(t, v, bank)
	v.Close()

	content := readFile(t, path)

	for _, secret := range []string{master, bank.Title, bank.Username, bank.Password, bank.URL, bank.Notes} {
		if bytes.Contains(content, []byte(secret)) {
			t.Errorf("the vault file contains %q in readable form", secret)
		}
	}
}

func TestSwappedEntriesAreDetected(t *testing.T) {
	v, _ := newVault(t)
	first, second := save(t, v, bank), save(t, v, Entry{Title: "Shop", Password: "x"})

	// Someone with access to the file puts the bank password under another name.
	execSQL(t, v, "UPDATE entries SET sealed = (SELECT sealed FROM entries WHERE id = ?) WHERE id = ?",
		first.ID, second.ID)

	_, err := v.Get(second.ID)
	wantErr(t, err, ErrDamagedEntry)
	get(t, v, first.ID)
}

func readFile(t *testing.T, path string) []byte {
	t.Helper()
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return content
}
