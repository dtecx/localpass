package vault

import (
	"slices"
	"strings"
	"testing"
	"testing/synctest"
	"time"
)

const strong = "1%6Vvj(cql#gJFwZ@G:{"

func health(t *testing.T, v *Vault) Health {
	t.Helper()
	h, err := v.Health()
	if err != nil {
		t.Fatal(err)
	}
	return h
}

func TestHealthFindsBadPasswords(t *testing.T) {
	v, _ := newVault(t)
	save(t, v, Fields{Title: "Fine", Password: strong, URL: "https://example.com"})
	save(t, v, Fields{Title: "No password"})
	unencrypted := save(t, v, Fields{Title: "Forum", Password: "k7!Rw(z2Lq@9Xf%dTb3&", URL: "HTTP://forum.example.com"})
	easy := save(t, v, Fields{Title: "Easy", Password: "password1234"})
	login := save(t, v, Fields{Title: "Own login", Username: "wandalena.brzeczek", Password: "wandalena.brzeczek"})
	first := save(t, v, Fields{Title: "Shop", Password: "purple tractor sings loudly"})
	second := save(t, v, Fields{Title: "Wi-Fi", Kind: WiFi, Password: "purple tractor sings loudly"})
	trashed := save(t, v, Fields{Title: "Old shop", Password: "purple tractor sings loudly"})
	if err := v.Trash(trashed.ID); err != nil {
		t.Fatal(err)
	}

	h := health(t, v)

	if h.Checked != 6 {
		t.Errorf("checked %d passwords, want 6", h.Checked)
	}
	want := []Problem{ // the worst first, then by title
		{ID: easy.ID, Weak: true},
		{ID: login.ID, Weak: true},
		{ID: first.ID, Reused: 1},
		{ID: second.ID, Reused: 1},
		{ID: unencrypted.ID, Unencrypted: true},
	}
	if !slices.Equal(h.Problems, want) {
		t.Errorf("problems = %+v\n     want %+v", h.Problems, want)
	}
}

func TestHealthFindsPasswordsOlderThanThreeYears(t *testing.T) {
	synctest.Test(t, func(t *testing.T) { // the clock is simulated
		v, _ := newVault(t)
		e := save(t, v, Fields{Title: "Bank", Password: strong})

		time.Sleep(3 * 365 * 24 * time.Hour)
		if h := health(t, v); len(h.Problems) != 0 {
			t.Errorf("after exactly three years: %+v", h.Problems)
		}
		time.Sleep(time.Hour)
		if h := health(t, v); !slices.Equal(h.Problems, []Problem{{ID: e.ID, Old: true}}) {
			t.Errorf("an hour later: %+v", h.Problems)
		}
		v.Close()
	})
}

func TestHealthOfALockedVault(t *testing.T) {
	v, _ := newVault(t)
	v.Lock()

	_, err := v.Health()

	wantErr(t, err, ErrLocked)
}

func TestStrength(t *testing.T) {
	for password, want := range map[string]int{
		"":                            0,
		"password1234":                1,
		"Tr0ub4dour&3":                2, // from the well-known xkcd comic: it only looks strong
		"correct horse battery":       4,
		strings.Repeat("ab", 100_000): 0, // must not take minutes
	} {
		if got := Strength(password); got != want {
			t.Errorf("Strength(%.30q) = %d, want %d", password, got, want)
		}
	}
}
