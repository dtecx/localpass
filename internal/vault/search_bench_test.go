package vault

import (
	"fmt"
	"path/filepath"
	"testing"
)

// BenchmarkSearch measures one search, which decrypts every entry:
//
//	go test -run '^$' -bench Search ./internal/vault
func BenchmarkSearch(b *testing.B) {
	for _, count := range []int{100, 1_000, 10_000} {
		b.Run(fmt.Sprint(count), func(b *testing.B) {
			v, err := Open(filepath.Join(b.TempDir(), "vault.db"))
			if err != nil {
				b.Fatal(err)
			}
			defer v.Close()
			if err := v.Create(master); err != nil {
				b.Fatal(err)
			}
			fill(b, v, count)
			for b.Loop() {
				if _, err := v.Search("example 7"); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

// fill adds entries in one transaction: 10,000 separate ones would take minutes.
func fill(b *testing.B, v *Vault, count int) {
	b.Helper()
	tx, err := v.store.db.Begin()
	if err != nil {
		b.Fatal(err)
	}
	for i := range count {
		e := Entry{ID: fmt.Sprintf("entry-%05d", i), Fields: Fields{
			Kind:     Login,
			Title:    fmt.Sprintf("Example %d", i),
			Username: fmt.Sprintf("user%d@example.com", i),
			Password: "dG9wIHNlY3JldCBwYXNz",
			URL:      fmt.Sprintf("https://www%d.example.com/login", i),
		}}
		sealed, err := sealEntry(v.key, e)
		if err != nil {
			b.Fatal(err)
		}
		if _, err := tx.Exec("INSERT INTO entries (id, sealed) VALUES (?, ?)", e.ID, sealed); err != nil {
			b.Fatal(err)
		}
	}
	if err := tx.Commit(); err != nil {
		b.Fatal(err)
	}
}
