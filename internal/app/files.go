package app

import (
	"errors"
	"os"
	"time"

	"localpass/internal/csvfile"
)

// Backup asks where to save a copy of the vault. It returns the path, or an
// empty one if the user has closed the dialog.
func (s *Service) Backup() (path string, err error) {
	path, err = s.desktop.SaveFile("Back up the vault", "LocalPass "+time.Now().Format(time.DateOnly)+".db")
	if path == "" || err != nil {
		return "", err
	}
	return path, s.vault.Backup(path)
}

// Restored is the result of RestoreBackup.
type Restored struct {
	Done     bool   `json:"done"`     // false if the user has closed the dialog
	Replaced string `json:"replaced"` // where the vault from before is now, if there was one
}

// RestoreBackup asks for a backup and puts it in the place of the vault.
func (s *Service) RestoreBackup() (Restored, error) {
	path, err := s.desktop.OpenFile("Restore a backup", "*.db")
	if path == "" || err != nil {
		return Restored{}, err
	}
	replaced, err := s.vault.RestoreBackup(path)
	if err != nil {
		return Restored{}, err
	}
	s.Lock() // stops the countdown and shows the unlock page
	return Restored{Done: true, Replaced: replaced}, nil
}

// Imported is the result of ImportCSV.
type Imported struct {
	File    string `json:"file"` // empty if the user has closed the dialog
	Added   int    `json:"added"`
	Skipped int    `json:"skipped"` // entries that were already in the vault
}

// ImportCSV adds the passwords from a file made by a browser or another password manager.
func (s *Service) ImportCSV() (Imported, error) {
	path, err := s.desktop.OpenFile("Import passwords", "*.csv")
	if path == "" || err != nil {
		return Imported{}, err
	}
	content, err := os.ReadFile(path)
	if err != nil {
		return Imported{}, err
	}
	defer clear(content)
	list, err := csvfile.Read(content)
	if err != nil {
		return Imported{}, err
	}
	added, err := s.vault.Import(list)
	return Imported{File: path, Added: added, Skipped: len(list) - added}, err
}

// ExportCSV writes all passwords to a file that anyone can read. It returns the
// path, or an empty one if the user has closed the dialog.
func (s *Service) ExportCSV(master string) (path string, err error) {
	list, err := s.vault.Export(master)
	if err != nil {
		return "", err
	}
	path, err = s.desktop.SaveFile("Export passwords", "LocalPass passwords.csv")
	if path == "" || err != nil {
		return "", err
	}
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o600)
	if err != nil {
		return "", err
	}
	return path, errors.Join(csvfile.Write(file, list), file.Close())
}
