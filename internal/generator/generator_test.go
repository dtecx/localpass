package generator

import (
	"errors"
	"math"
	"slices"
	"strings"
	"testing"
)

var all = Options{Length: 20, Lower: true, Upper: true, Digits: true, Symbols: true}

func generate(t *testing.T, o Options) string {
	t.Helper()
	password, err := Password(o)
	if err != nil {
		t.Fatal(err)
	}
	return password
}

func TestPasswordUsesExactlyTheChosenCharacters(t *testing.T) {
	const (
		lowerCase = "abcdefghijklmnopqrstuvwxyz"
		upperCase = "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
		numbers   = "0123456789"
	)
	tests := []struct {
		name            string
		options         Options
		present, absent []string
	}{
		{"everything", Options{Length: 8, Lower: true, Upper: true, Digits: true, Symbols: true},
			[]string{lowerCase, upperCase, numbers, "!@#$%^&*()-_=+[]{};:,.?"}, []string{" \t\n\"'\\`<>"}},
		{"letters and digits", Options{Length: 8, Lower: true, Upper: true, Digits: true},
			[]string{lowerCase, upperCase, numbers}, []string{"!@#$%^&*()-_=+[]{};:,.?"}},
		{"PIN", Options{Length: 8, Digits: true},
			[]string{numbers}, []string{lowerCase, upperCase, "!@#$%^&*()-_=+[]{};:,.?"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for range 2_000 { // short passwords miss a character class often, if nothing prevents it
				password := generate(t, tt.options)
				if len(password) != tt.options.Length {
					t.Fatalf("%q has %d characters, want %d", password, len(password), tt.options.Length)
				}
				for _, class := range tt.present {
					if !strings.ContainsAny(password, class) {
						t.Fatalf("%q has no character from %q", password, class)
					}
				}
				for _, class := range tt.absent {
					if strings.ContainsAny(password, class) {
						t.Fatalf("%q has a character from %q", password, class)
					}
				}
			}
		})
	}
}

func TestPasswordsDoNotRepeat(t *testing.T) {
	seen := map[string]bool{}
	for range 1_000 {
		password := generate(t, all)
		if seen[password] {
			t.Fatalf("%q was generated twice", password)
		}
		seen[password] = true
	}
}

// With one character class nothing is rejected, so every character must be
// equally likely. A modulo bias would show up here.
func TestCharactersAreEquallyLikely(t *testing.T) {
	const perLetter = 10_000
	counts := map[rune]int{}
	for range 26 * perLetter / 64 {
		for _, r := range generate(t, Options{Length: 64, Lower: true}) {
			counts[r]++
		}
	}
	for letter, n := range counts {
		// 5 % is about five standard deviations, so a fair generator practically never fails.
		if math.Abs(float64(n)-perLetter) > perLetter*0.05 {
			t.Errorf("%q appeared %d times, want about %d", letter, n, perLetter)
		}
	}
	if len(counts) != 26 {
		t.Errorf("only %d different letters appeared", len(counts))
	}
}

func TestPasswordRejectsBadOptions(t *testing.T) {
	tests := []struct {
		name    string
		options Options
		want    error
	}{
		{"no characters", Options{Length: 20}, ErrNoCharacters},
		{"too short", Options{Length: 7, Lower: true}, ErrLength},
		{"too long", Options{Length: 65, Lower: true}, ErrLength},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := Password(tt.options); !errors.Is(err, tt.want) {
				t.Errorf("error = %v, want %v", err, tt.want)
			}
		})
	}
}

func TestEntropyBits(t *testing.T) {
	tests := []struct {
		name    string
		options Options
		want    float64
	}{
		{"8 digits: log2(10^8)", Options{Length: 8, Digits: true}, 26.575},
		{"16 letters of both cases: log2(52^16)", Options{Length: 16, Lower: true, Upper: true}, 91.207},
		{"20 of all 85 characters: log2(85^20)", all, 128.188},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := EntropyBits(tt.options); math.Abs(got-tt.want) > 0.001 {
				t.Errorf("EntropyBits = %.3f, want %.3f", got, tt.want)
			}
		})
	}
}

func TestPhrase(t *testing.T) {
	seen := map[string]bool{}
	for range 100 {
		phrase, err := Phrase(5)
		if err != nil {
			t.Fatal(err)
		}
		if words := strings.Split(phrase, " "); len(words) != 5 || slices.Contains(words, "") {
			t.Errorf("Phrase(5) = %q", phrase)
		}
		seen[phrase] = true
	}
	if len(seen) != 100 {
		t.Errorf("only %d of 100 phrases are different", len(seen))
	}
}

func TestPhraseLengthHasLimits(t *testing.T) {
	for _, words := range []int{3, 11} {
		if phrase, err := Phrase(words); !errors.Is(err, ErrWords) {
			t.Errorf("Phrase(%d) = %q, %v, want ErrWords", words, phrase, err)
		}
	}
}

func TestPhraseEntropy(t *testing.T) {
	// 7776 * 7775 * 7774 * 7773 * 7772, because no word is repeated.
	if got := PhraseEntropyBits(5); math.Abs(got-64.62) > 0.005 {
		t.Errorf("PhraseEntropyBits(5) = %.3f, want 64.62", got)
	}
}
