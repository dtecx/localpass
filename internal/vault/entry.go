package vault

import (
	"cmp"
	"encoding/json"
	"slices"
	"strings"
	"time"
)

const (
	maxFieldLength = 10_000 // bytes
	maxHistory     = 10     // old passwords of one entry
)

// The kinds of entries.
const (
	Login    = "login"
	Card     = "card"
	WiFi     = "wifi"
	Document = "document"
	Note     = "note"
)

// Kinds lists all the kinds.
var Kinds = []string{Login, Card, WiFi, Document, Note}

// Fields is what the user fills in. Each kind of entry uses some of the fields
// and leaves the others empty.
type Fields struct {
	Kind     string `json:"kind"`
	Title    string `json:"title"`
	Folder   string `json:"folder"`
	Favorite bool   `json:"favorite"`
	Username string `json:"username"` // of a card or a document: the name on it
	Password string `json:"password"`
	TOTP     string `json:"totp"` // the key of one-time codes
	URL      string `json:"url"`
	Number   string `json:"number"` // of a card or a document
	Expires  string `json:"expires"`
	Code     string `json:"code"` // the security code of a card
	PIN      string `json:"pin"`
	Notes    string `json:"notes"`
}

// Entry is one saved item. In the file the whole entry is encrypted, including
// the title and the address, so the file does not even show where the user has
// accounts.
type Entry struct {
	ID string `json:"id"`
	Fields
	History    []OldPassword `json:"history"` // the newest first
	CreatedAt  time.Time     `json:"createdAt"`
	UpdatedAt  time.Time     `json:"updatedAt"`
	PasswordAt time.Time     `json:"passwordAt"`         // when the password was set
	DeletedAt  time.Time     `json:"deletedAt,omitzero"` // zero unless the entry is in the trash
}

// OldPassword is a password that has been replaced. Some website may still
// ask for it, for example if changing it there has failed.
type OldPassword struct {
	Password string    `json:"password"`
	Until    time.Time `json:"until"`
}

// texts returns the values of all text fields.
func (f Fields) texts() []string {
	return []string{f.Title, f.Folder, f.Username, f.Password, f.TOTP, f.URL, f.Number, f.Expires, f.Code, f.PIN, f.Notes}
}

// prepare fills in what may be left out and checks the rest.
func (f Fields) prepare() (Fields, error) {
	f.Kind = cmp.Or(f.Kind, Login)
	f.Folder = strings.TrimSpace(f.Folder)
	if strings.TrimSpace(f.Title) == "" {
		return f, ErrNoTitle
	}
	if !slices.Contains(Kinds, f.Kind) {
		return f, ErrKind
	}
	for _, text := range f.texts() {
		if len(text) > maxFieldLength {
			return f, ErrTooLong
		}
	}
	return f, nil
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
