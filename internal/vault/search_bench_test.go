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

func fill(b *testing.B, v *Vault, count int) {
	b.Helper()
	list := make([]Fields, count)
	for i := range list {
		list[i] = Fields{
			Title:    fmt.Sprintf("Example %d", i),
			Username: fmt.Sprintf("user%d@example.com", i),
			Password: "dG9wIHNlY3JldCBwYXNz",
			URL:      fmt.Sprintf("https://www%d.example.com/login", i),
		}
	}
	if _, err := v.Import(list); err != nil {
		b.Fatal(err)
	}
}
