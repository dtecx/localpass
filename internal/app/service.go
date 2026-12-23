// Package app connects the user interface with the rest of the program.
package app

import (
	"errors"
	"net/url"
	"slices"
	"strings"
	"sync"
	"time"

	"localpass/internal/generator"
	"localpass/internal/totp"
	"localpass/internal/vault"
)

// clipboardTime is how long a copied password or username can be pasted.
const clipboardTime = 20 * time.Second

var (
	ErrEmpty   = errors.New("this field is empty")
	ErrAddress = errors.New("this is not the address of a website")
)

type clipboard interface {
	Copy(secret string, ttl time.Duration) error
	Clear() error
}

// Desktop is everything that needs the window of the program or other windows.
type Desktop interface {
	Locked()                                                 // tells the interface to hide everything
	OpenFile(title, pattern string) (path string, err error) // the path is empty if the user closes the dialog
	SaveFile(title, name string) (path string, err error)
	OpenURL(address string) error
	Type(text string) error // types into the window that was used before this one
}

// Service is the API of the user interface: Wails makes every exported method
// callable from TypeScript. It also watches the time: the interface reports
// activity with Touch, but the decision to lock is made here.
type Service struct {
	vault     *vault.Vault
	clipboard clipboard
	desktop   Desktop

	mu      sync.Mutex
	idle    *time.Timer // locks the vault when it fires; nil while the vault is locked
	timeout time.Duration
}

// New returns the service of the given vault.
func New(v *vault.Vault, c clipboard, d Desktop) *Service {
	return &Service{vault: v, clipboard: c, desktop: d}
}

// ServiceShutdown is called by Wails when the program closes.
func (s *Service) ServiceShutdown() error {
	return errors.Join(s.clipboard.Clear(), s.vault.Close())
}

// State tells the interface which screen to show.
type State struct {
	Path   string `json:"path"`
	Exists bool   `json:"exists"`
	Locked bool   `json:"locked"`
}

func (s *Service) State() (State, error) {
	exists, err := s.vault.Exists()
	return State{Path: s.vault.Path, Exists: exists, Locked: s.vault.Locked()}, err
}

// Create sets the master password of a new vault and opens it.
func (s *Service) Create(master string) error {
	if err := s.vault.Create(master); err != nil {
		return err
	}
	return s.startCountdown()
}

func (s *Service) Unlock(master string) error {
	if err := s.vault.Unlock(master); err != nil {
		return err
	}
	return s.startCountdown()
}

func (s *Service) startCountdown() error {
	minutes, err := s.vault.AutoLockMinutes()
	if err != nil {
		s.vault.Lock() // without the countdown it would stay open forever
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.idle != nil {
		s.idle.Stop() // unlocked twice
	}
	s.timeout = time.Duration(minutes) * time.Minute
	s.idle = time.AfterFunc(s.timeout, s.Lock)
	return nil
}

// Touch says that the user is active, so the countdown starts from the beginning.
func (s *Service) Touch() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.idle != nil {
		s.idle.Reset(s.timeout)
	}
}

// Lock locks the vault, on the user's request or after the auto-lock time.
func (s *Service) Lock() {
	s.mu.Lock()
	unlocked := s.idle != nil
	if unlocked {
		s.idle.Stop()
		s.idle = nil
		s.vault.Lock()
	}
	s.mu.Unlock()
	if unlocked {
		s.desktop.Locked()
	}
}

func (s *Service) AutoLockMinutes() (int, error) {
	return s.vault.AutoLockMinutes()
}

func (s *Service) SetAutoLock(minutes int) error {
	if err := s.vault.SetAutoLockMinutes(minutes); err != nil {
		return err
	}
	s.mu.Lock()
	s.timeout = time.Duration(minutes) * time.Minute
	s.mu.Unlock()
	s.Touch()
	return nil
}

func (s *Service) ChangeMaster(current, next string) error {
	return s.vault.ChangeMaster(current, next)
}

func (s *Service) Search(query string) ([]vault.Summary, error) {
	return s.vault.Search(query)
}

// Details is what the interface shows besides the summary of an entry. The
// secret fields are not here: Secrets only names those that are filled in,
// and the interface has to ask for each one.
type Details struct {
	Expires      string    `json:"expires"`
	Notes        string    `json:"notes"`
	Secrets      []string  `json:"secrets"`
	OldPasswords int       `json:"oldPasswords"`
	CreatedAt    time.Time `json:"createdAt"`
	UpdatedAt    time.Time `json:"updatedAt"`
}

func (s *Service) Get(id string) (Details, error) {
	e, err := s.vault.Get(id)
	names := []string{}
	for name, value := range secrets(e) {
		if value != "" {
			names = append(names, name)
		}
	}
	slices.Sort(names)
	return Details{e.Expires, e.Notes, names, len(e.History), e.CreatedAt, e.UpdatedAt}, err
}

// secrets returns the fields that are hidden until the user asks for them.
func secrets(e vault.Entry) map[string]string {
	return map[string]string{"password": e.Password, "totp": e.TOTP, "number": e.Number, "code": e.Code, "pin": e.PIN}
}

// Secret returns one secret field, when the user wants to see it.
func (s *Service) Secret(id, name string) (string, error) {
	e, err := s.vault.Get(id)
	return secrets(e)[name], err
}

func (s *Service) OldPasswords(id string) ([]vault.OldPassword, error) {
	e, err := s.vault.Get(id)
	return e.History, err
}

// OneTimeCode is the current code of two-factor authentication.
type OneTimeCode struct {
	Code        string  `json:"code"`
	SecondsLeft float64 `json:"secondsLeft"`
}

func (s *Service) OneTimeCode(id string) (OneTimeCode, error) {
	e, err := s.vault.Get(id)
	if err != nil {
		return OneTimeCode{}, err
	}
	code, left, err := totp.Code(e.TOTP, time.Now())
	return OneTimeCode{code, left.Seconds()}, err
}

// Edit returns everything the user can change in an entry, also the secrets.
func (s *Service) Edit(id string) (vault.Fields, error) {
	e, err := s.vault.Get(id)
	return e.Fields, err
}

// Save adds a new entry if the ID is empty and changes the existing one otherwise.
func (s *Service) Save(id string, f vault.Fields) (savedID string, err error) {
	if f.TOTP != "" {
		if _, _, err := totp.Code(f.TOTP, time.Now()); err != nil {
			return "", err
		}
	}
	e, err := s.vault.Save(id, f)
	return e.ID, err
}

func (s *Service) SetFavorite(id string, favorite bool) error {
	return s.vault.SetFavorite(id, favorite)
}
func (s *Service) Trash(id string) error   { return s.vault.Trash(id) }
func (s *Service) Restore(id string) error { return s.vault.Restore(id) }
func (s *Service) EmptyTrash() error       { return s.vault.EmptyTrash() }
func (s *Service) Delete(id string) error  { return s.vault.Delete(id) }

// Copy copies one field of an entry without passing it through the interface.
func (s *Service) Copy(id, field string) error {
	e, err := s.vault.Get(id)
	if err != nil {
		return err
	}
	text := secrets(e)[field]
	switch field {
	case "username":
		text = e.Username
	case "totp":
		if text, _, err = totp.Code(e.TOTP, time.Now()); err != nil {
			return err
		}
	}
	if text == "" {
		return ErrEmpty
	}
	return s.clipboard.Copy(text, clipboardTime)
}

// CopyText copies what the user has selected on a page. A password copied by hand
// must not stay on the clipboard any longer than one copied with the button.
func (s *Service) CopyText(text string) error {
	return s.clipboard.Copy(text, clipboardTime)
}

// OpenWebsite opens the address of an entry in the browser. An imported file may
// contain anything, and Windows would also run a program given this way, so only
// addresses of websites are accepted.
func (s *Service) OpenWebsite(id string) error {
	e, err := s.vault.Get(id)
	if err != nil {
		return err
	}
	address := e.URL
	if !strings.Contains(address, ":") || strings.HasPrefix(address, "localhost:") {
		address = "https://" + address
	}
	u, err := url.Parse(address)
	if err != nil || u.Host == "" || (u.Scheme != "https" && u.Scheme != "http") {
		return ErrAddress
	}
	return s.desktop.OpenURL(u.String())
}

// Type types the username and the password into the window that was used before
// this one. It does not press Enter, so if that is the wrong window, for example
// a chat, nothing is sent.
func (s *Service) Type(id string) error {
	e, err := s.vault.Get(id)
	if err != nil {
		return err
	}
	return s.desktop.Type(strings.Trim(e.Username+"\t"+e.Password, "\t"))
}

func (s *Service) Health() (vault.Health, error) { return s.vault.Health() }

// Strength estimates how hard a password is to guess, from 0 to 4.
func (s *Service) Strength(password string, hints []string) int {
	return vault.Strength(password, hints...)
}

// Generated is a proposed password with its strength.
type Generated struct {
	Password    string  `json:"password"`
	EntropyBits float64 `json:"entropyBits"`
}

func (s *Service) Generate(o generator.Options) (Generated, error) {
	password, err := generator.Password(o)
	return Generated{password, generator.EntropyBits(o)}, err
}

func (s *Service) GeneratePhrase(words int) (Generated, error) {
	phrase, err := generator.Phrase(words)
	return Generated{phrase, generator.PhraseEntropyBits(words)}, err
}
