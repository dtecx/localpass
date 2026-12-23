package vault

import (
	"slices"
	"strings"
	"time"
	"unicode"

	"golang.org/x/text/collate"
	"golang.org/x/text/language"
	"golang.org/x/text/unicode/norm"
)

// Summary is the part of an entry that the list shows. It has no password on
// purpose: a password leaves the vault only when the user asks for that entry.
type Summary struct {
	ID        string    `json:"id"`
	Kind      string    `json:"kind"`
	Title     string    `json:"title"`
	Folder    string    `json:"folder"`
	Favorite  bool      `json:"favorite"`
	Username  string    `json:"username"`
	URL       string    `json:"url"`
	DeletedAt time.Time `json:"deletedAt,omitzero"` // zero unless the entry is in the trash
	Damaged   bool      `json:"damaged"`            // the entry failed the integrity check
}

// Search lists the entries that contain every word of the query in the title,
// username, address or folder, in alphabetical order. An empty query lists them
// all, also those in the trash.
//
// The file cannot be searched directly, because everything in it is encrypted,
// so each search decrypts all entries. With a thousand of them it takes less than
// ten milliseconds.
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
	words := strings.Fields(fold(query))
	found := []Summary{}
	for _, row := range rows {
		var s Summary
		if err := openEntry(v.key, row.id, row.sealed, &s); err != nil {
			s = Summary{ID: row.id, Damaged: true}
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
	text := fold(strings.Join([]string{s.Title, s.Username, s.URL, s.Folder}, "\n"))
	for _, word := range words {
		if !strings.Contains(text, word) {
			return false
		}
	}
	return true
}

// fold turns a text into small letters without accents, so that "zabka" finds "Żabka".
func fold(text string) string {
	apart := norm.NFD.String(strings.ToLower(text)) // ż becomes z and a separate dot
	return strings.Map(func(r rune) rune {
		switch {
		case r == 'ł': // the only Polish letter that does not come apart
			return 'l'
		case unicode.Is(unicode.Mn, r): // a dot, an accent or a tail
			return -1
		}
		return r
	}, apart)
}
