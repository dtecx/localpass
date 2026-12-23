// Package app connects the user interface with the rest of the program.
package app

import (
	"errors"
	"sync"
	"time"

	"localpass/internal/generator"
	"localpass/internal/vault"
)

// clipboardTime is how long a copied password or username can be pasted.
const clipboardTime = 20 * time.Second

type clipboard interface {
	Copy(secret string, ttl time.Duration) error
	Clear() error
}

// Service is the API of the user interface: Wails makes every exported method
// callable from TypeScript. It also watches the time: the interface reports
// activity with Touch, but the decision to lock is made here.
type Service struct {
	vault     *vault.Vault
	clipboard clipboard
	onLock    func() // tells the interface to hide everything

	mu      sync.Mutex
	idle    *time.Timer // locks the vault when it fires; nil while the vault is locked
	timeout time.Duration
}

// New returns the service of the given vault. onLock is called after each lock.
func New(v *vault.Vault, c clipboard, onLock func()) *Service {
	return &Service{vault: v, clipboard: c, onLock: onLock}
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
		s.onLock()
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

// Details is an entry without its password.
type Details struct {
	ID        string    `json:"id"`
	Title     string    `json:"title"`
	Username  string    `json:"username"`
	URL       string    `json:"url"`
	Notes     string    `json:"notes"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

func details(e vault.Entry) Details {
	return Details{e.ID, e.Title, e.Username, e.URL, e.Notes, e.CreatedAt, e.UpdatedAt}
}

func (s *Service) Get(id string) (Details, error) {
	e, err := s.vault.Get(id)
	return details(e), err
}

// Password returns the password of one entry, when the user wants to see or edit it.
func (s *Service) Password(id string) (string, error) {
	e, err := s.vault.Get(id)
	return e.Password, err
}

// Form is what the user fills in. An empty ID means a new entry.
type Form struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	Username string `json:"username"`
	Password string `json:"password"`
	URL      string `json:"url"`
	Notes    string `json:"notes"`
}

func (s *Service) Save(f Form) (Details, error) {
	e, err := s.vault.Save(vault.Entry{
		ID: f.ID, Title: f.Title, Username: f.Username, Password: f.Password, URL: f.URL, Notes: f.Notes,
	})
	return details(e), err
}

func (s *Service) Delete(id string) error {
	return s.vault.Delete(id)
}

// CopyUsername and CopyPassword copy without passing the value through the interface.
func (s *Service) CopyUsername(id string) error {
	e, err := s.vault.Get(id)
	if err != nil {
		return err
	}
	return s.clipboard.Copy(e.Username, clipboardTime)
}

func (s *Service) CopyPassword(id string) error {
	e, err := s.vault.Get(id)
	if err != nil {
		return err
	}
	return s.clipboard.Copy(e.Password, clipboardTime)
}

// CopyText copies what the user has selected on a page. A password copied by hand
// must not stay on the clipboard any longer than one copied with the button.
func (s *Service) CopyText(text string) error {
	return s.clipboard.Copy(text, clipboardTime)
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
