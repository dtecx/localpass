package vault

import (
	"bytes"
	"fmt"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"
	"testing/synctest"
	"time"
)

// bank has every field filled in.
var bank = Fields{
	Kind:     Login,
	Title:    "mBank",
	Folder:   "Finanse",
	Favorite: true,
	Username: "jan.kowalski",
	Password: "Zażółć-gęślą-42",
	TOTP:     "JBSWY3DPEHPK3PXP",
	URL:      "https://online.mbank.pl",
	Number:   "4111 1111 1111 1111",
	Expires:  "09/29",
	Code:     "cvv-377",
	PIN:      "pin-8264",
	Notes:    "PIN w sejfie",
}

// save adds a new entry.
func save(t *testing.T, v *Vault, f Fields) Entry {
	t.Helper()
	saved, err := v.Save("", f)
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

	if got.ID != id || got.Fields != bank {
		t.Errorf("Get = %+v, want %+v", got, bank)
	}
	if age := time.Since(got.CreatedAt); age < 0 || age > time.Minute {
		t.Errorf("CreatedAt = %v, want about now", got.CreatedAt)
	}
}

func TestSaveChangesAnExistingEntry(t *testing.T) {
	v, _ := newVault(t)
	first := save(t, v, bank)

	edited := first.Fields
	edited.Password = "new password"
	if _, err := v.Save(first.ID, edited); err != nil {
		t.Fatal(err)
	}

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

	_, err := v.Save("", Fields{Title: " \t ", Password: "x"})
	wantErr(t, err, ErrNoTitle)

	_, err = v.Save("", Fields{Title: "a", Notes: strings.Repeat("n", 10_001)})
	wantErr(t, err, ErrTooLong)

	_, err = v.Save("", Fields{Title: "a", Kind: "spaceship"})
	wantErr(t, err, ErrKind)

	_, err = v.Save("no-such-id", Fields{Title: "a"})
	wantErr(t, err, ErrNotFound)
}

func TestEntryIsALoginUnlessItSaysOtherwise(t *testing.T) {
	v, _ := newVault(t)

	if kind := save(t, v, Fields{Title: "a"}).Kind; kind != Login {
		t.Errorf("kind = %q, want %q", kind, Login)
	}
}

func TestFolderNameIsTrimmed(t *testing.T) {
	v, _ := newVault(t)

	if folder := save(t, v, Fields{Title: "a", Folder: " Work "}).Folder; folder != "Work" {
		t.Errorf("folder = %q, so there would be two folders that look the same", folder)
	}
}

func TestSetFavoriteChangesNothingElse(t *testing.T) {
	v, _ := newVault(t)
	before := save(t, v, bank)

	if err := v.SetFavorite(before.ID, false); err != nil {
		t.Fatal(err)
	}

	want := before
	want.Favorite = false
	if got := get(t, v, before.ID); !reflect.DeepEqual(got, want) {
		t.Errorf("after SetFavorite: %+v\nwant %+v", got, want)
	}
	wantErr(t, v.SetFavorite("no-such-id", true), ErrNotFound)
}

func TestReplacedPasswordsAreKept(t *testing.T) {
	v, _ := newVault(t)
	id := save(t, v, Fields{Title: "a"}).ID
	for _, f := range []Fields{
		{Title: "a", Password: "first"}, // there was no password before, so nothing to keep
		{Title: "a", Password: "second"},
		{Title: "renamed", Password: "second"},
		{Title: "renamed", Password: ""},
	} {
		if _, err := v.Save(id, f); err != nil {
			t.Fatal(err)
		}
	}

	if got := oldPasswords(get(t, v, id)); !slices.Equal(got, []string{"second", "first"}) {
		t.Errorf("old passwords = %q, want the newest first", got)
	}
}

func TestOnlyTheLastTenPasswordsAreKept(t *testing.T) {
	v, _ := newVault(t)
	id := save(t, v, Fields{Title: "a", Password: "password 0"}).ID
	for i := 1; i <= 12; i++ {
		if _, err := v.Save(id, Fields{Title: "a", Password: fmt.Sprint("password ", i)}); err != nil {
			t.Fatal(err)
		}
	}

	got := oldPasswords(get(t, v, id))

	if len(got) != 10 || got[0] != "password 11" || got[9] != "password 2" {
		t.Errorf("old passwords = %q", got)
	}
}

func oldPasswords(e Entry) []string {
	var all []string
	for _, old := range e.History {
		all = append(all, old.Password)
	}
	return all
}

func TestPasswordAgeCountsFromItsLastChange(t *testing.T) {
	synctest.Test(t, func(t *testing.T) { // the clock is simulated
		v, _ := newVault(t)
		created := save(t, v, Fields{Title: "a", Password: "first"})
		time.Sleep(time.Hour)
		renamed, err := v.Save(created.ID, Fields{Title: "b", Password: "first"})
		if err != nil {
			t.Fatal(err)
		}
		time.Sleep(time.Hour)
		changed, err := v.Save(created.ID, Fields{Title: "b", Password: "second"})
		if err != nil {
			t.Fatal(err)
		}

		if !renamed.PasswordAt.Equal(created.CreatedAt) {
			t.Errorf("a new title moved the date of the password by %v", renamed.PasswordAt.Sub(created.CreatedAt))
		}
		if age := changed.PasswordAt.Sub(created.CreatedAt); age != 2*time.Hour {
			t.Errorf("the new password is dated %v after the first one, want 2h", age)
		}
		if until := changed.History[0].Until; !until.Equal(changed.PasswordAt) {
			t.Errorf("the old password was used until %v, want %v", until, changed.PasswordAt)
		}
		v.Close()
	})
}

func TestTrashedEntryCanBeRestored(t *testing.T) {
	v, _ := newVault(t)
	before := save(t, v, bank)

	if err := v.Trash(before.ID); err != nil {
		t.Fatal(err)
	}
	if found, err := v.Search(""); err != nil || len(found) != 1 || found[0].DeletedAt.IsZero() {
		t.Errorf("Search = %+v, %v, want the entry marked as deleted", found, err)
	}

	if err := v.Restore(before.ID); err != nil {
		t.Fatal(err)
	}
	if got := get(t, v, before.ID); !reflect.DeepEqual(got, before) {
		t.Errorf("after restoring: %+v\nwant %+v", got, before)
	}
}

func TestEmptyTrashDeletesOnlyWhatIsInIt(t *testing.T) {
	v, _ := newVault(t)
	kept, removed := save(t, v, bank), save(t, v, Fields{Title: "Old forum"})
	broken := save(t, v, Fields{Title: "Broken"})
	execSQL(t, v, "UPDATE entries SET sealed = zeroblob(80) WHERE id = ?", broken.ID)
	if err := v.Trash(removed.ID); err != nil {
		t.Fatal(err)
	}

	if err := v.EmptyTrash(); err != nil {
		t.Fatal(err)
	}

	_, err := v.Get(removed.ID)
	wantErr(t, err, ErrNotFound)
	get(t, v, kept.ID)
	_, err = v.Get(broken.ID)
	wantErr(t, err, ErrDamagedEntry) // still there: maybe a backup will help
}

func TestDeletedEntryIsGone(t *testing.T) {
	v, path := newVault(t)
	kept, removed := save(t, v, bank), save(t, v, Fields{Title: "Old forum", Password: "x"})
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
	_, err = v.Save("", bank)
	wantErr(t, err, ErrLocked)
	wantErr(t, v.SetFavorite(id, true), ErrLocked)
	wantErr(t, v.Trash(id), ErrLocked)
	wantErr(t, v.EmptyTrash(), ErrLocked)
	wantErr(t, v.Delete(id), ErrLocked)
}

func TestVaultFileShowsNothingReadable(t *testing.T) {
	v, path := newVault(t)
	save(t, v, bank)
	v.Close()

	content := readFile(t, path)

	for _, secret := range append(bank.texts(), master) {
		if bytes.Contains(content, []byte(secret)) {
			t.Errorf("the vault file contains %q in readable form", secret)
		}
	}
}

func TestSwappedEntriesAreDetected(t *testing.T) {
	v, _ := newVault(t)
	first, second := save(t, v, bank), save(t, v, Fields{Title: "Shop", Password: "x"})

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
