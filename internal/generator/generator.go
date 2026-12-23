// Package generator makes random passwords.
package generator

import (
	"crypto/rand"
	"errors"
	"fmt"
	"math"
	"math/big"
	"strings"
)

const (
	minLength = 8
	maxLength = 64
)

var (
	ErrLength       = fmt.Errorf("password length must be from %d to %d", minLength, maxLength)
	ErrNoCharacters = errors.New("choose at least one kind of characters")
)

// Options says how long the password is and which characters it uses.
type Options struct {
	Length  int  `json:"length"`
	Lower   bool `json:"lower"`
	Upper   bool `json:"upper"`
	Digits  bool `json:"digits"`
	Symbols bool `json:"symbols"`
}

// classes returns the chosen character sets.
func (o Options) classes() []string {
	var sets []string
	if o.Lower {
		sets = append(sets, "abcdefghijklmnopqrstuvwxyz")
	}
	if o.Upper {
		sets = append(sets, "ABCDEFGHIJKLMNOPQRSTUVWXYZ")
	}
	if o.Digits {
		sets = append(sets, "0123456789")
	}
	if o.Symbols {
		sets = append(sets, "!@#$%^&*()-_=+[]{};:,.?")
	}
	return sets
}

// Password returns a random password with at least one character of every chosen kind.
//
// It draws whole passwords until one has all the kinds. Putting the missing
// characters in by hand would be faster, but it would make some passwords more
// likely than others.
func Password(o Options) (string, error) {
	if o.Length < minLength || o.Length > maxLength {
		return "", ErrLength
	}
	classes := o.classes()
	if len(classes) == 0 {
		return "", ErrNoCharacters
	}
	for {
		if password := draw(strings.Join(classes, ""), o.Length); hasAll(password, classes) {
			return password, nil
		}
	}
}

// draw picks every character independently and with equal probability.
func draw(characters string, length int) string {
	password := make([]byte, length)
	for i := range password {
		n, err := rand.Int(rand.Reader, big.NewInt(int64(len(characters))))
		if err != nil {
			panic(err) // cannot happen: crypto/rand never returns an error
		}
		password[i] = characters[n.Int64()]
	}
	return string(password)
}

func hasAll(password string, classes []string) bool {
	for _, class := range classes {
		if !strings.ContainsAny(password, class) {
			return false
		}
	}
	return true
}

// EntropyBits is the strength of a generated password: the base-2 logarithm of
// the number of passwords of this length and alphabet. Requiring every kind of
// character lowers the true value slightly: by 1 bit for 8 characters of all
// kinds and by 0.13 bits for 20.
func EntropyBits(o Options) float64 {
	characters := len(strings.Join(o.classes(), ""))
	if characters == 0 {
		return 0
	}
	return float64(o.Length) * math.Log2(float64(characters))
}
