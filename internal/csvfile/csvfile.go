// Package csvfile reads and writes passwords in CSV files, which web browsers
// and other password managers use to move passwords from one to another.
package csvfile

import (
	"bytes"
	"cmp"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"net/url"
	"slices"
	"strings"
	"unicode/utf8"

	"localpass/internal/vault"
)

var (
	ErrColumns  = errors.New("the first line of the file must name the columns, for example: name,url,username,password")
	ErrEncoding = errors.New("the file is not saved as UTF-8")
)

// columns are the names in our own files. The first five are the same as in Chrome.
var columns = []string{"name", "url", "username", "password", "note", "totp", "folder", "favorite", "kind", "number", "expires", "code", "pin"}

// field finds the text field that a column belongs to. Other programs give the
// same columns other names.
func field(f *vault.Fields, column string) *string {
	switch strings.ToLower(column) {
	case "name", "title":
		return &f.Title
	case "url", "login_uri":
		return &f.URL
	case "username", "login_username":
		return &f.Username
	case "password", "login_password":
		return &f.Password
	case "note", "notes", "extra":
		return &f.Notes
	case "totp", "login_totp", "otpauth":
		return &f.TOTP
	case "folder", "group", "grouping":
		return &f.Folder
	case "kind", "type":
		return &f.Kind
	case "number":
		return &f.Number
	case "expires":
		return &f.Expires
	case "code":
		return &f.Code
	case "pin":
		return &f.PIN
	}
	return nil
}

// Read returns the entries of a CSV file. It leaves out columns it does not know.
func Read(content []byte) ([]vault.Fields, error) {
	if !utf8.Valid(content) {
		return nil, ErrEncoding
	}
	content = bytes.TrimPrefix(content, []byte("\ufeff")) // Excel puts this mark at the beginning
	rows, err := csv.NewReader(bytes.NewReader(content)).ReadAll()
	if err != nil {
		return nil, fmt.Errorf("the file cannot be read: %w", err)
	}
	if len(rows) == 0 || !slices.ContainsFunc(rows[0], isPassword) {
		return nil, ErrColumns
	}
	var list []vault.Fields
	for _, row := range rows[1:] {
		var f vault.Fields
		for i, column := range rows[0] {
			if to := field(&f, column); to != nil {
				*to = row[i]
			} else if column = strings.ToLower(column); column == "favorite" || column == "fav" {
				f.Favorite = row[i] == "1" || row[i] == "true"
			}
		}
		if !slices.Contains(vault.Kinds, f.Kind) {
			f.Kind = vault.Login
		}
		f.Title = cmp.Or(strings.TrimSpace(f.Title), host(f.URL), f.Username, "No title")
		list = append(list, f)
	}
	return list, nil
}

func isPassword(column string) bool {
	var f vault.Fields
	return field(&f, column) == &f.Password
}

func host(address string) string {
	u, err := url.Parse(address)
	if err != nil {
		return address
	}
	return cmp.Or(u.Host, address)
}

// Write saves the entries. Everything in the file is readable by anyone.
func Write(w io.Writer, list []vault.Fields) error {
	file := csv.NewWriter(w)
	file.Write(columns)
	for _, f := range list {
		var row []string
		for _, column := range columns {
			if from := field(&f, column); from != nil {
				row = append(row, *from)
			} else {
				row = append(row, fmt.Sprint(f.Favorite))
			}
		}
		file.Write(row)
	}
	file.Flush()
	return file.Error()
}
