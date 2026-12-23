package vault

import (
	"bytes"
	"os"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"slices"
	"testing"
)

func searchTitles(t *testing.T, v *Vault, query string) []string {
	t.Helper()
	found, err := v.Search(query)
	if err != nil {
		t.Fatal(err)
	}
	titles := []string{}
	for _, s := range found {
		titles = append(titles, s.Title)
	}
	return titles
}

func TestSearch(t *testing.T) {
	v, _ := newVault(t)
	for _, f := range []Fields{
		{Title: "github", Username: "octo", URL: "https://github.com", Folder: "Work"},
		{Title: "Żabka Jush", Username: "anna@example.com", Password: "octopus"},
		{Title: "Allegro", Username: "jan.nowak", Notes: "octo in the notes"},
		{Title: "Bank", Username: "Jan.Kowalski", URL: "https://moj.bank.pl"},
		{Title: "Pływalnia Łódź"},
	} {
		save(t, v, f)
	}

	tests := []struct {
		name, query string
		want        []string
	}{
		{"empty query lists everything by title", "", []string{"Allegro", "Bank", "github", "Pływalnia Łódź", "Żabka Jush"}},
		{"only spaces", "  ", []string{"Allegro", "Bank", "github", "Pływalnia Łódź", "Żabka Jush"}},
		{"part of the title, other case", "GIT", []string{"github"}},
		{"Polish letters, other case", "żABKA", []string{"Żabka Jush"}},
		{"without Polish letters", "zabka", []string{"Żabka Jush"}},
		{"without Polish letters, all of them", "plywalnia lodz", []string{"Pływalnia Łódź"}},
		{"with accents that are not in the title", "bánk", []string{"Bank"}},
		{"username", "jan", []string{"Allegro", "Bank"}},
		{"address", "moj.bank", []string{"Bank"}},
		{"folder", "work", []string{"github"}},
		{"every word has to match", "jan bank", []string{"Bank"}},
		{"never the password or notes", "octo", []string{"github"}},
		{"no match", "facebook", []string{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := searchTitles(t, v, tt.query); !slices.Equal(got, tt.want) {
				t.Errorf("Search(%q) = %q, want %q", tt.query, got, tt.want)
			}
		})
	}
}

func TestSearchOrdersTitlesLikeADictionary(t *testing.T) {
	v, _ := newVault(t)
	for _, title := range []string{"Zoom", "Mapy", "łódź.pl", "Źródło", "lot", "Ćma", "Dom", "Cyfra+", "ubezpieczenie", "Órka", "Poczta"} {
		save(t, v, Fields{Title: title})
	}

	got := searchTitles(t, v, "")

	want := []string{"Cyfra+", "Ćma", "Dom", "lot", "łódź.pl", "Mapy", "Órka", "Poczta", "ubezpieczenie", "Zoom", "Źródło"}
	if !slices.Equal(got, want) {
		t.Errorf("order = %q\n want %q", got, want)
	}
}

// A search decrypts every entry, but it needs only the titles, usernames and
// addresses, so it must not leave all the passwords in memory.
func TestSearchLeavesNoPasswordsInMemory(t *testing.T) {
	const password = "only-in-the-sealed-entry" // a constant is not on the heap
	v, _ := newVault(t)
	for range 20 {
		save(t, v, Fields{Title: "GitHub", Password: password})
	}
	runtime.GC() // twice, to get rid of what saving left behind
	runtime.GC()

	if found := searchTitles(t, v, "github"); len(found) != 20 {
		t.Fatalf("found %d entries, want 20", len(found))
	}

	if n := bytes.Count(heap(t), []byte(password)); n != 0 {
		t.Errorf("found the password in memory %d times", n)
	}
}

// heap returns the contents of all objects in the memory managed by Go.
func heap(t *testing.T) []byte {
	t.Helper()
	path := filepath.Join(t.TempDir(), "heap")
	file, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	debug.WriteHeapDump(file.Fd())
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
	dump, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return dump
}

func TestSearchResultIsNeverNil(t *testing.T) {
	v, _ := newVault(t)

	found, err := v.Search("")

	if err != nil || found == nil { // nil would reach the interface as null
		t.Errorf("Search in an empty vault = %v, %v", found, err)
	}
}

func TestSearchNeedsUnlockedVault(t *testing.T) {
	v, _ := newVault(t)
	v.Lock()

	_, err := v.Search("")

	wantErr(t, err, ErrLocked)
}

func TestDamagedEntryDoesNotHideTheOthers(t *testing.T) {
	v, _ := newVault(t)
	broken := save(t, v, Fields{Title: "Broken"})
	save(t, v, bank)
	execSQL(t, v, "UPDATE entries SET sealed = zeroblob(80) WHERE id = ?", broken.ID)

	all, err := v.Search("")
	if err != nil {
		t.Fatal(err)
	}

	want := []Summary{{ID: broken.ID, Damaged: true}, {
		ID: all[1].ID, Kind: bank.Kind, Title: bank.Title, Folder: bank.Folder, Favorite: true, Username: bank.Username, URL: bank.URL,
	}}
	if !slices.Equal(all, want) {
		t.Errorf("Search = %+v, want %+v", all, want)
	}
	if got := searchTitles(t, v, "bank"); !slices.Equal(got, []string{"mBank"}) {
		t.Errorf("a damaged entry matched a query: %q", got)
	}
}
