package vault

import (
	"encoding/json"
	"strings"
	"time"
)

const maxFieldLength = 10_000 // bytes

// Entry is one saved login. In the file the whole entry is encrypted,
// including the title and the address, so the file does not even show
// where the user has accounts.
type Entry struct {
	ID        string    `json:"id"`
	Title     string    `json:"title"`
	Username  string    `json:"username"`
	Password  string    `json:"password"`
	URL       string    `json:"url"`
	Notes     string    `json:"notes"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

func (e Entry) check() error {
	if strings.TrimSpace(e.Title) == "" {
		return ErrNoTitle
	}
	for _, field := range []string{e.Title, e.Username, e.Password, e.URL, e.Notes} {
		if len(field) > maxFieldLength {
			return ErrTooLong
		}
	}
	return nil
}

// sealEntry encrypts an entry. Its ID is part of the seal label, so sealed
// data moved to another row of the table no longer opens.
func sealEntry(key []byte, e Entry) ([]byte, error) {
	plaintext, err := json.Marshal(e)
	if err != nil {
		return nil, err
	}
	defer clear(plaintext)
	return seal(key, plaintext, entryLabel(e.ID)), nil
}

// openEntry decrypts an entry into an Entry, or into a type with only some of
// its fields. The other fields then never leave the buffer, which is wiped.
func openEntry(key []byte, id string, sealed []byte, into any) error {
	plaintext, err := open(key, sealed, entryLabel(id))
	if err != nil {
		return ErrDamagedEntry
	}
	defer clear(plaintext)
	if json.Unmarshal(plaintext, into) != nil {
		return ErrDamagedEntry
	}
	return nil
}

func entryLabel(id string) string {
	return "localpass/v1/entry/" + id
}
