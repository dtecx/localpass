package vault

import (
	"fmt"
	"testing"
)

// BenchmarkDeriveKey measures how long one guess of the master password takes:
//
//	go test -run '^$' -bench DeriveKey ./internal/vault
func BenchmarkDeriveKey(b *testing.B) {
	for _, mib := range []uint32{64, 128, 256, 512, 1024} {
		b.Run(fmt.Sprintf("%dMiB", mib), func(b *testing.B) {
			params := kdfParams{Time: 3, MemoryKiB: mib * 1024, Threads: 4}
			for b.Loop() {
				deriveKey("correct horse battery staple", make([]byte, saltSize), params)
			}
		})
	}
}
