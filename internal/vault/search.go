package vault

import (
	"slices"
	"strings"

	"golang.org/x/text/collate"
	"golang.org/x/text/language"
)

// Summary is what the list of entries shows. It has no password on purpose:
// a password leaves the vault only when the user asks for that one entry.
type Summary struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	Username string `json:"username"`
	URL      string `json:"url"`
	Damaged  bool   `json:"damaged"` // the entry failed the integrity check
}

// Search lists the entries that contain every word of the query in the title,
// username or address, in alphabetical order. An empty query lists them all.
//
// The file cannot be searched directly, because everything in it is encrypted,
// so each search decrypts all entries. With a thousand of them it takes a few
// milliseconds.
func (v *Vault) Search(query string) ([]Summary, error) {
	v.mu.Lock()
	defer v.mu.Unlock()

	if v.key == nil {
		return nil, ErrLocked
	}
	rows, err := v.store.entries()
	if err != nil {
		return nil, err
	}
	words := strings.Fields(strings.ToLower(query))
	found := []Summary{}
	for _, row := range rows {
		s := Summary{ID: row.id}
		if e, err := openEntry(v.key, row.id, row.sealed); err != nil {
			s.Damaged = true
		} else {
			s.Title, s.Username, s.URL = e.Title, e.Username, e.URL
		}
		if s.matches(words) {
			found = append(found, s)
		}
	}
	order := collate.New(language.Polish, collate.IgnoreCase) // Ł goes after L, not after Z
	slices.SortFunc(found, func(a, b Summary) int { return order.CompareString(a.Title, b.Title) })
	return found, nil
}

func (s Summary) matches(words []string) bool {
	text := strings.ToLower(s.Title + "\n" + s.Username + "\n" + s.URL)
	for _, word := range words {
		if !strings.Contains(text, word) {
			return false
		}
	}
	return true
}
