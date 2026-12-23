package vault

import (
	"bytes"
	"testing"
)

func TestChangeMasterPassword(t *testing.T) {
	const next = "a completely new password"
	v, path := newVault(t)
	id := save(t, v, bank).ID
	before, err := v.store.header()
	if err != nil {
		t.Fatal(err)
	}

	if err := v.ChangeMaster(master, next); err != nil {
		t.Fatal(err)
	}
	get(t, v, id) // the open vault keeps working
	v.Close()

	v = openVault(t, path)
	wantErr(t, v.Unlock(master), ErrWrongPassword)
	if err := v.Unlock(next); err != nil {
		t.Fatal(err)
	}
	if got := get(t, v, id); got.Password != bank.Password {
		t.Errorf("password after the change = %q, want %q", got.Password, bank.Password)
	}
	after, err := v.store.header()
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Equal(before.salt, after.salt) {
		t.Error("the new master password reuses the old salt")
	}
}

func TestChangeMasterPasswordRefusals(t *testing.T) {
	v, _ := newVault(t)

	wantErr(t, v.ChangeMaster("not the password", "a completely new password"), ErrWrongPassword)
	wantErr(t, v.ChangeMaster(master, "too short"), ErrShortPassword)

	v.Lock()
	wantErr(t, v.ChangeMaster(master, "a completely new password"), ErrLocked)
	if err := v.Unlock(master); err != nil {
		t.Errorf("a refused change broke the old password: %v", err)
	}
}

func wantAutoLock(t *testing.T, v *Vault, want int) {
	t.Helper()
	got, err := v.AutoLockMinutes()
	if err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Errorf("AutoLockMinutes = %d, want %d", got, want)
	}
}

func TestAutoLockMinutesAreRemembered(t *testing.T) {
	v, path := newVault(t)
	wantAutoLock(t, v, 5)

	if err := v.SetAutoLockMinutes(15); err != nil {
		t.Fatal(err)
	}
	v.Close()

	wantAutoLock(t, openVault(t, path), 15)
}

func TestAutoLockCannotBeTurnedOff(t *testing.T) {
	v, _ := newVault(t)

	for _, minutes := range []int{-1, 0, 61} {
		wantErr(t, v.SetAutoLockMinutes(minutes), ErrAutoLockRange)
	}
	wantAutoLock(t, v, 5)

	// The setting is not encrypted, so it may have been edited in the file.
	for _, minutes := range []int{0, 1_000_000} {
		execSQL(t, v, "UPDATE vault SET auto_lock_minutes = ?", minutes)
		wantAutoLock(t, v, 5)
	}
}

func TestSetAutoLockNeedsUnlockedVault(t *testing.T) {
	v, _ := newVault(t)
	v.Lock()

	wantErr(t, v.SetAutoLockMinutes(10), ErrLocked)
}
