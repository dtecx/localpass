package vault

import (
	"strings"
	"testing"
)

func count(t *testing.T, v *Vault) int {
	t.Helper()
	all, err := v.Search("")
	if err != nil {
		t.Fatal(err)
	}
	return len(all)
}

func TestImportSkipsWhatIsAlreadyThere(t *testing.T) {
	v, _ := newVault(t)
	save(t, v, bank)
	list := []Fields{bank, {Title: "GitHub", Password: "a"}, {Title: "GitHub", Password: "b"}, {Title: "GitHub", Password: "a"}}

	added, err := v.Import(list)
	if err != nil || added != 2 {
		t.Errorf("Import added %d, %v, want 2", added, err)
	}
	added, err = v.Import(list)
	if err != nil || added != 0 {
		t.Errorf("the second Import of the same list added %d, %v, want 0", added, err)
	}
	if n := count(t, v); n != 3 {
		t.Errorf("the vault has %d entries, want 3", n)
	}
}

func TestImportAddsAllOrNothing(t *testing.T) {
	v, _ := newVault(t)

	added, err := v.Import([]Fields{bank, {Title: "Too long", Notes: strings.Repeat("n", 10_001)}})

	wantErr(t, err, ErrTooLong)
	if !strings.Contains(err.Error(), "Too long") {
		t.Errorf("the error %q does not say which entry is wrong", err)
	}
	if n := count(t, v); added != 0 || n != 0 {
		t.Errorf("a refused Import added %d and left %d entries", added, n)
	}
}

func TestImportIntoALockedVault(t *testing.T) {
	v, _ := newVault(t)
	v.Lock()

	_, err := v.Import([]Fields{bank})

	wantErr(t, err, ErrLocked)
}

func TestExportNeedsTheMasterPassword(t *testing.T) {
	v, _ := newVault(t)
	save(t, v, bank)
	trashed := save(t, v, Fields{Title: "Old forum"})
	if err := v.Trash(trashed.ID); err != nil {
		t.Fatal(err)
	}

	_, err := v.Export("not the password")
	wantErr(t, err, ErrWrongPassword)

	list, err := v.Export(master)
	if err != nil || len(list) != 1 || list[0] != bank {
		t.Errorf("Export = %+v, %v, want the entry that is not in the trash", list, err)
	}

	v.Lock()
	_, err = v.Export(master)
	wantErr(t, err, ErrLocked)
}
