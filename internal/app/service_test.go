package app

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"testing/synctest"
	"time"

	"localpass/internal/totp"
	"localpass/internal/vault"
)

const master = "correct horse battery"

// fakeClipboard stands in for the system clipboard, which tests must not touch.
type fakeClipboard struct {
	text string
	ttl  time.Duration
}

func (c *fakeClipboard) Copy(secret string, ttl time.Duration) error {
	c.text, c.ttl = secret, ttl
	return nil
}

func (c *fakeClipboard) Clear() error {
	c.text = ""
	return nil
}

// fakeDesktop stands in for the windows of the system.
type fakeDesktop struct {
	locks  int    // how many times the interface was told that the vault is locked
	file   string // the file that the user picks; empty if they close the dialog
	opened string // the address opened in the browser
	typed  string
}

func (d *fakeDesktop) Locked()                                        { d.locks++ }
func (d *fakeDesktop) OpenFile(title, pattern string) (string, error) { return d.file, nil }
func (d *fakeDesktop) SaveFile(title, name string) (string, error)    { return d.file, nil }
func (d *fakeDesktop) OpenURL(address string) error                   { d.opened = address; return nil }
func (d *fakeDesktop) Type(text string) error                         { d.typed = text; return nil }

type fixture struct {
	*Service
	clipboard *fakeClipboard
	desktop   *fakeDesktop
}

// newService returns a service with a new, unlocked vault.
func newService(t *testing.T) *fixture {
	t.Helper()
	v, err := vault.Open(filepath.Join(t.TempDir(), "vault.db"))
	if err != nil {
		t.Fatal(err)
	}
	f := &fixture{clipboard: &fakeClipboard{}, desktop: &fakeDesktop{}}
	f.Service = New(v, f.clipboard, f.desktop)
	t.Cleanup(func() { f.ServiceShutdown() })
	if err := f.Create(master); err != nil {
		t.Fatal(err)
	}
	return f
}

func wantLocked(t *testing.T, f *fixture, want bool) {
	t.Helper()
	synctest.Wait()
	state, err := f.State()
	if err != nil {
		t.Fatal(err)
	}
	if state.Locked != want {
		t.Fatalf("locked = %v, want %v", state.Locked, want)
	}
}

// Inside synctest.Test the clock is simulated, so minutes pass at once.

func TestVaultLocksItselfWhenNobodyUsesIt(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f := newService(t)

		time.Sleep(5*time.Minute - time.Second)
		wantLocked(t, f, false)
		time.Sleep(time.Second)
		wantLocked(t, f, true)

		if f.desktop.locks != 1 {
			t.Errorf("the interface was told %d times, want once", f.desktop.locks)
		}
	})
}

func TestActivityPostponesTheLock(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f := newService(t)

		for range 10 {
			time.Sleep(4 * time.Minute)
			f.Touch()
		}
		wantLocked(t, f, false)
		time.Sleep(5 * time.Minute)
		wantLocked(t, f, true)
	})
}

func TestNewAutoLockTimeWorksImmediately(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f := newService(t)

		if err := f.SetAutoLock(1); err != nil {
			t.Fatal(err)
		}

		time.Sleep(time.Minute)
		wantLocked(t, f, true)
	})
}

func TestUnlockStartsTheCountdownAgain(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f := newService(t)
		time.Sleep(4 * time.Minute)
		f.Lock()
		f.Touch() // must not wake the old countdown up
		wantLocked(t, f, true)

		if err := f.Unlock(master); err != nil {
			t.Fatal(err)
		}

		time.Sleep(4 * time.Minute)
		wantLocked(t, f, false)
		time.Sleep(time.Minute)
		wantLocked(t, f, true)
		if f.desktop.locks != 2 {
			t.Errorf("the interface was told %d times, want 2", f.desktop.locks)
		}
	})
}

func TestUnlockingTwiceLeavesOneCountdown(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f := newService(t)
		time.Sleep(3 * time.Minute)

		if err := f.Unlock(master); err != nil { // a double click on the button
			t.Fatal(err)
		}

		time.Sleep(3 * time.Minute) // the first countdown would be over by now
		wantLocked(t, f, false)
	})
}

func TestWrongPasswordDoesNotStartAnything(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f := newService(t)
		f.Lock()

		if err := f.Unlock("wrong password"); err == nil {
			t.Fatal("a wrong password unlocked the vault")
		}

		time.Sleep(time.Hour)
		if f.desktop.locks != 1 {
			t.Errorf("the interface was told %d times, want once", f.desktop.locks)
		}
	})
}

// card has a different text in every field, so that a leak or a mix-up shows.
var card = vault.Fields{
	Kind: vault.Card, Title: "Visa", Folder: "Bank", Favorite: true, Username: "Jan Nowak", Password: "s3cret",
	TOTP: "GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ", URL: "https://bank.example", Number: "4111 1111", Expires: "09/29",
	Code: "377", PIN: "8264", Notes: "in the wallet",
}

func save(t *testing.T, f *fixture, fields vault.Fields) (id string) {
	t.Helper()
	id, err := f.Save("", fields)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func TestEntryGoesThroughTheFormAndBack(t *testing.T) {
	f := newService(t)
	id := save(t, f, card)

	got, err := f.Edit(id)
	if err != nil || got != card {
		t.Errorf("Edit = %+v, %v, want %+v", got, err, card)
	}

	got.Title = "Mastercard"
	if same, err := f.Save(id, got); err != nil || same != id {
		t.Fatalf("Save = %q, %v, want %q", same, err, id)
	}
	if again, err := f.Edit(id); err != nil || again.Title != "Mastercard" {
		t.Errorf("after editing: %+v, %v", again, err)
	}
}

func TestDetailsOnlyNameTheSecrets(t *testing.T) {
	f := newService(t)
	id := save(t, f, card)

	details, err := f.Get(id)
	if err != nil {
		t.Fatal(err)
	}

	if want := []string{"code", "number", "password", "pin", "totp"}; !slices.Equal(details.Secrets, want) {
		t.Errorf("secrets = %q, want %q", details.Secrets, want)
	}
	sent, err := json.Marshal(details)
	if err != nil {
		t.Fatal(err)
	}
	for _, secret := range []string{card.Password, card.TOTP, card.Number, card.Code, card.PIN} {
		if bytes.Contains(sent, []byte(secret)) {
			t.Errorf("the interface gets %q without asking for it", secret)
		}
	}
}

func TestSecretsAreGivenOneAtATime(t *testing.T) {
	f := newService(t)
	id := save(t, f, card)

	for name, want := range map[string]string{"password": "s3cret", "number": "4111 1111", "code": "377", "pin": "8264"} {
		if got, err := f.Secret(id, name); err != nil || got != want {
			t.Errorf("Secret(%s) = %q, %v, want %q", name, got, err, want)
		}
	}
}

func TestOldPasswordsAreShownOnRequest(t *testing.T) {
	f := newService(t)
	id := save(t, f, vault.Fields{Title: "a", Password: "first"})
	if _, err := f.Save(id, vault.Fields{Title: "a", Password: "second"}); err != nil {
		t.Fatal(err)
	}

	details, err := f.Get(id)
	if err != nil || details.OldPasswords != 1 {
		t.Errorf("OldPasswords = %d, %v, want 1", details.OldPasswords, err)
	}
	if old, err := f.OldPasswords(id); err != nil || len(old) != 1 || old[0].Password != "first" {
		t.Errorf("OldPasswords = %+v, %v", old, err)
	}
}

func TestOneTimeCode(t *testing.T) {
	synctest.Test(t, func(t *testing.T) { // the simulated clock starts at a full minute
		f := newService(t)
		id := save(t, f, card)
		time.Sleep(20 * time.Second)

		got, err := f.OneTimeCode(id)

		want, _, _ := totp.Code(card.TOTP, time.Now())
		if err != nil || got.Code != want || got.SecondsLeft != 10 {
			t.Errorf("OneTimeCode = %+v, %v, want %q for 10 seconds", got, err, want)
		}
		if err := f.Copy(id, "totp"); err != nil || f.clipboard.text != want {
			t.Errorf("copied %q, %v, want the code %q and never the key", f.clipboard.text, err, want)
		}
		f.ServiceShutdown()
	})
}

func TestBadKeyOfOneTimeCodesIsNotSaved(t *testing.T) {
	f := newService(t)

	if _, err := f.Save("", vault.Fields{Title: "a", TOTP: "not a key!"}); !errors.Is(err, totp.ErrKey) {
		t.Errorf("error = %v, want %v", err, totp.ErrKey)
	}
}

func TestCopyUsesTheClipboardForALimitedTime(t *testing.T) {
	f := newService(t)
	id := save(t, f, card)

	for field, want := range map[string]string{"username": "Jan Nowak", "password": "s3cret", "number": "4111 1111", "code": "377", "pin": "8264"} {
		if err := f.Copy(id, field); err != nil {
			t.Fatal(err)
		}
		if f.clipboard.text != want || f.clipboard.ttl != 20*time.Second {
			t.Errorf("%s: clipboard = %q for %v, want %q for 20s", field, f.clipboard.text, f.clipboard.ttl, want)
		}
	}
}

func TestEmptyFieldIsNotCopied(t *testing.T) {
	f := newService(t)
	f.clipboard.text = "something else"
	id := save(t, f, vault.Fields{Title: "a"})

	for _, field := range []string{"username", "password", "no-such-field"} {
		if err := f.Copy(id, field); !errors.Is(err, ErrEmpty) || f.clipboard.text != "something else" {
			t.Errorf("Copy(%s): %v, clipboard = %q", field, err, f.clipboard.text)
		}
	}
}

func TestTextSelectedByTheUserIsCopiedTheSameWay(t *testing.T) {
	f := newService(t)

	if err := f.CopyText("part of a note"); err != nil {
		t.Fatal(err)
	}

	if f.clipboard.text != "part of a note" || f.clipboard.ttl != 20*time.Second {
		t.Errorf("clipboard got %q for %v", f.clipboard.text, f.clipboard.ttl)
	}
}

func TestStateTellsWhereTheVaultIs(t *testing.T) {
	path := filepath.Join(t.TempDir(), "my.vault")
	v, err := vault.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	s := New(v, &fakeClipboard{}, &fakeDesktop{})
	defer s.ServiceShutdown()

	state, err := s.State()

	if want := (State{Path: path, Exists: false, Locked: true}); err != nil || state != want {
		t.Errorf("State = %+v, %v, want %+v", state, err, want)
	}
}

func TestClosingTheProgramClearsTheClipboard(t *testing.T) {
	f := newService(t)
	if err := f.Copy(save(t, f, card), "password"); err != nil {
		t.Fatal(err)
	}

	if err := f.ServiceShutdown(); err != nil {
		t.Fatal(err)
	}

	if f.clipboard.text != "" {
		t.Errorf("clipboard = %q after closing", f.clipboard.text)
	}
}

func TestBackupAndRestore(t *testing.T) {
	f := newService(t)
	id := save(t, f, card)
	f.desktop.file = filepath.Join(t.TempDir(), "backup.db")
	if saved, err := f.Backup(); err != nil || saved != f.desktop.file {
		t.Fatalf("Backup = %q, %v, want %q", saved, err, f.desktop.file)
	}
	if err := f.Delete(id); err != nil {
		t.Fatal(err)
	}

	restored, err := f.RestoreBackup()

	if err != nil || !restored.Done || restored.Replaced == "" {
		t.Errorf("RestoreBackup = %+v, %v", restored, err)
	}
	if state, _ := f.State(); !state.Locked || f.desktop.locks != 1 {
		t.Errorf("locked = %v, and the interface was told %d times, want once", state.Locked, f.desktop.locks)
	}
	if err := f.Unlock(master); err != nil {
		t.Fatal(err)
	}
	if got, err := f.Edit(id); err != nil || got != card {
		t.Errorf("after restoring: %+v, %v", got, err)
	}
}

func TestPasswordsMoveThroughACSVFile(t *testing.T) {
	from, to := newService(t), newService(t)
	save(t, from, card)
	from.desktop.file = filepath.Join(t.TempDir(), "passwords.csv")
	to.desktop.file = from.desktop.file

	if saved, err := from.ExportCSV(master); err != nil || saved != from.desktop.file {
		t.Fatalf("ExportCSV = %q, %v", saved, err)
	}
	first, err := to.ImportCSV()
	if want := (Imported{File: to.desktop.file, Added: 1}); err != nil || first != want {
		t.Errorf("ImportCSV = %+v, %v, want %+v", first, err, want)
	}
	second, err := to.ImportCSV()
	if want := (Imported{File: to.desktop.file, Skipped: 1}); err != nil || second != want {
		t.Errorf("the second ImportCSV = %+v, %v, want %+v", second, err, want)
	}

	all, err := to.Search("")
	if err != nil || len(all) != 1 {
		t.Fatalf("Search = %+v, %v", all, err)
	}
	if got, err := to.Edit(all[0].ID); err != nil || got != card {
		t.Errorf("imported %+v, %v, want %+v", got, err, card)
	}
}

func TestExportWithAWrongPasswordWritesNothing(t *testing.T) {
	f := newService(t)
	save(t, f, card)
	f.desktop.file = filepath.Join(t.TempDir(), "passwords.csv")

	if _, err := f.ExportCSV("not the password"); !errors.Is(err, vault.ErrWrongPassword) {
		t.Errorf("error = %v, want %v", err, vault.ErrWrongPassword)
	}
	if _, err := os.Stat(f.desktop.file); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("the file was written anyway: %v", err)
	}
}

func TestClosingADialogChangesNothing(t *testing.T) {
	f := newService(t)
	f.desktop.file = ""

	saved, err := f.Backup()
	if saved != "" || err != nil {
		t.Errorf("Backup = %q, %v", saved, err)
	}
	restored, err := f.RestoreBackup()
	if restored != (Restored{}) || err != nil {
		t.Errorf("RestoreBackup = %+v, %v", restored, err)
	}
	imported, err := f.ImportCSV()
	if imported != (Imported{}) || err != nil {
		t.Errorf("ImportCSV = %+v, %v", imported, err)
	}
	saved, err = f.ExportCSV(master)
	if saved != "" || err != nil {
		t.Errorf("ExportCSV = %q, %v", saved, err)
	}
	if state, _ := f.State(); state.Locked {
		t.Error("the vault is locked")
	}
}

func TestOnlyWebsitesAreOpened(t *testing.T) {
	f := newService(t)
	for address, want := range map[string]string{
		"https://github.com/login": "https://github.com/login",
		"HTTP://old.example":       "http://old.example",
		"github.com":               "https://github.com",
		"localhost:8080":           "https://localhost:8080",
		"192.168.0.1:8080/login":   "https://192.168.0.1:8080/login",

		// An imported file could contain anything, and Windows would run it.
		"":                                     "",
		"javascript:alert(1)":                  "",
		"file:///C:/Windows/System32/calc.exe": "",
		`C:\Windows\System32\calc.exe`:         "",
		`\\server\share\program.exe`:           "",
		"ms-settings:privacy":                  "",
		"https://":                             "",
	} {
		f.desktop.opened = ""
		id := save(t, f, vault.Fields{Title: "a", URL: address})

		err := f.OpenWebsite(id)

		if f.desktop.opened != want || (want == "") != errors.Is(err, ErrAddress) {
			t.Errorf("%q: opened %q, %v, want %q", address, f.desktop.opened, err, want)
		}
	}
}

func TestLoginIsTypedWithoutEnter(t *testing.T) {
	f := newService(t)

	for _, tt := range []struct {
		fields vault.Fields
		want   string
	}{
		{card, "Jan Nowak\ts3cret"},
		{vault.Fields{Title: "a", Password: "s3cret"}, "s3cret"},
		{vault.Fields{Title: "a", Username: "octocat"}, "octocat"},
	} {
		if err := f.Type(save(t, f, tt.fields)); err != nil || f.desktop.typed != tt.want {
			t.Errorf("typed %q, %v, want %q", f.desktop.typed, err, tt.want)
		}
	}
}
