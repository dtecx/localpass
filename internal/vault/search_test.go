package vault

import (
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
	for _, e := range []Entry{
		{Title: "github", Username: "octo", URL: "https://github.com"},
		{Title: "Żabka Jush", Username: "anna@example.com", Password: "octopus"},
		{Title: "Allegro", Username: "jan.nowak", Notes: "octo in the notes"},
		{Title: "Bank", Username: "Jan.Kowalski", URL: "https://moj.bank.pl"},
	} {
		save(t, v, e)
	}

	tests := []struct {
		name, query string
		want        []string
	}{
		{"empty query lists everything by title", "", []string{"Allegro", "Bank", "github", "Żabka Jush"}},
		{"only spaces", "  ", []string{"Allegro", "Bank", "github", "Żabka Jush"}},
		{"part of the title, other case", "GIT", []string{"github"}},
		{"Polish letters, other case", "żABKA", []string{"Żabka Jush"}},
		{"username", "jan", []string{"Allegro", "Bank"}},
		{"address", "moj.bank", []string{"Bank"}},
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
		save(t, v, Entry{Title: title})
	}

	got := searchTitles(t, v, "")

	want := []string{"Cyfra+", "Ćma", "Dom", "lot", "łódź.pl", "Mapy", "Órka", "Poczta", "ubezpieczenie", "Zoom", "Źródło"}
	if !slices.Equal(got, want) {
		t.Errorf("order = %q\n want %q", got, want)
	}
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
	broken := save(t, v, Entry{Title: "Broken"})
	save(t, v, bank)
	execSQL(t, v, "UPDATE entries SET sealed = zeroblob(80) WHERE id = ?", broken.ID)

	all, err := v.Search("")
	if err != nil {
		t.Fatal(err)
	}

	want := []Summary{{ID: broken.ID, Damaged: true}, {ID: all[1].ID, Title: bank.Title, Username: bank.Username, URL: bank.URL}}
	if !slices.Equal(all, want) {
		t.Errorf("Search = %+v, want %+v", all, want)
	}
	if got := searchTitles(t, v, "bank"); !slices.Equal(got, []string{"mBank"}) {
		t.Errorf("a damaged entry matched a query: %q", got)
	}
}
