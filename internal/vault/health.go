package vault

import (
	"slices"
	"strings"
	"time"

	"github.com/trustelem/zxcvbn"
)

const (
	minGoodStrength = 3 // on the scale of Strength
	maxPasswordAge  = 3 * 365 * 24 * time.Hour
)

// Problem says what is wrong with the password of one entry.
type Problem struct {
	ID          string `json:"id"`
	Weak        bool   `json:"weak"`
	Reused      int    `json:"reused"` // how many other entries have the same password
	Old         bool   `json:"old"`
	Unencrypted bool   `json:"unencrypted"` // the website gets the password through a readable connection
}

// Health is the result of checking all passwords.
type Health struct {
	Checked  int       `json:"checked"`
	Problems []Problem `json:"problems"` // the most serious first
}

// Health looks for passwords that are easy to guess, used more than once,
// older than three years or sent over http. It leaves out the trash.
func (v *Vault) Health() (Health, error) {
	all, err := v.Search("")
	if err != nil {
		return Health{}, err
	}
	var entries []Entry
	uses := map[string]int{}
	for _, s := range all {
		if s.Damaged || !s.DeletedAt.IsZero() {
			continue
		}
		e, err := v.Get(s.ID)
		if err != nil {
			return Health{}, err
		}
		if e.Password != "" {
			entries = append(entries, e)
			uses[e.Password]++
		}
	}
	h := Health{Checked: len(entries), Problems: []Problem{}}
	for _, e := range entries {
		p := Problem{
			ID:          e.ID,
			Weak:        Strength(e.Password, e.Title, e.Username, e.URL) < minGoodStrength,
			Reused:      uses[e.Password] - 1,
			Old:         time.Since(e.PasswordAt) > maxPasswordAge,
			Unencrypted: strings.HasPrefix(strings.ToLower(e.URL), "http://"),
		}
		if p != (Problem{ID: e.ID}) {
			h.Problems = append(h.Problems, p)
		}
	}
	slices.SortStableFunc(h.Problems, func(a, b Problem) int { return a.rank() - b.rank() })
	return h, nil
}

// rank is lower for a more serious problem.
func (p Problem) rank() int {
	switch {
	case p.Weak:
		return 0
	case p.Reused > 0:
		return 1
	case p.Old:
		return 2
	default:
		return 3
	}
}

// Strength estimates how hard a password is to guess, from 0 to 4. It knows the
// tricks that guessing programs use: common passwords, names, dates, keyboard
// patterns and swapped letters. The hints are texts that such a program would
// try first, for example the username.
func Strength(password string, hints ...string) int {
	if long := []rune(password); len(long) > 100 {
		password = string(long[:100]) // the time grows much faster than the length
	}
	return zxcvbn.PasswordStrength(password, hints).Score
}
