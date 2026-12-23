package app

import (
	"path/filepath"
	"testing"
	"testing/synctest"
	"time"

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

type fixture struct {
	*Service
	clipboard *fakeClipboard
	locks     int // how many times the interface was told that the vault is locked
}

// newService returns a service with a new, unlocked vault.
func newService(t *testing.T) *fixture {
	t.Helper()
	v, err := vault.Open(filepath.Join(t.TempDir(), "vault.db"))
	if err != nil {
		t.Fatal(err)
	}
	f := &fixture{clipboard: &fakeClipboard{}}
	f.Service = New(v, f.clipboard, func() { f.locks++ })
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

		if f.locks != 1 {
			t.Errorf("the interface was told %d times, want once", f.locks)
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
		if f.locks != 2 {
			t.Errorf("the interface was told %d times, want 2", f.locks)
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
		if f.locks != 1 {
			t.Errorf("the interface was told %d times, want once", f.locks)
		}
	})
}

func TestEntryGoesThroughTheFormAndBack(t *testing.T) {
	f := newService(t)
	form := Form{Title: "GitHub", Username: "octocat", Password: "s3cret", URL: "https://github.com", Notes: "2FA"}

	saved, err := f.Save(form)
	if err != nil {
		t.Fatal(err)
	}
	got, err := f.Get(saved.ID)
	if err != nil {
		t.Fatal(err)
	}
	password, err := f.Password(saved.ID)
	if err != nil {
		t.Fatal(err)
	}

	back := Form{Title: got.Title, Username: got.Username, Password: password, URL: got.URL, Notes: got.Notes}
	if back != form {
		t.Errorf("read back %+v, want %+v", back, form)
	}
	if got.UpdatedAt.IsZero() || got != saved {
		t.Errorf("Save returned %+v and Get %+v", saved, got)
	}
}

func TestCopyUsesTheClipboardForALimitedTime(t *testing.T) {
	f := newService(t)
	saved, err := f.Save(Form{Title: "GitHub", Username: "octocat", Password: "s3cret"})
	if err != nil {
		t.Fatal(err)
	}

	if err := f.CopyUsername(saved.ID); err != nil {
		t.Fatal(err)
	}
	if f.clipboard.text != "octocat" {
		t.Errorf("clipboard = %q, want the username", f.clipboard.text)
	}
	if err := f.CopyPassword(saved.ID); err != nil {
		t.Fatal(err)
	}
	if f.clipboard.text != "s3cret" || f.clipboard.ttl != 20*time.Second {
		t.Errorf("clipboard = %q for %v, want the password for 20s", f.clipboard.text, f.clipboard.ttl)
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
	s := New(v, &fakeClipboard{}, func() {})
	defer s.ServiceShutdown()

	state, err := s.State()

	if want := (State{Path: path, Exists: false, Locked: true}); err != nil || state != want {
		t.Errorf("State = %+v, %v, want %+v", state, err, want)
	}
}

func TestClosingTheProgramClearsTheClipboard(t *testing.T) {
	f := newService(t)
	saved, err := f.Save(Form{Title: "GitHub", Password: "s3cret"})
	if err != nil {
		t.Fatal(err)
	}
	if err := f.CopyPassword(saved.ID); err != nil {
		t.Fatal(err)
	}

	if err := f.ServiceShutdown(); err != nil {
		t.Fatal(err)
	}

	if f.clipboard.text != "" {
		t.Errorf("clipboard = %q after closing", f.clipboard.text)
	}
}
