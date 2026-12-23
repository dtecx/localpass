package vault

import (
	"bytes"
	"encoding/hex"
	"runtime"
	"testing"
)

// The expected values below come from other implementations: the reference
// Argon2 library (argon2-cffi 25.1.0) and libsodium (PyNaCl 1.6.2).
// They fail if the KDF arguments are swapped or the sealed layout changes.
const (
	knownPassword = "correct horse zażółć"
	knownKey      = "bd0bbd76cbd63a38ffbd92aa8514c201efed310e83be6474663347f136d513c2"
	knownSealed   = "6465666768696a6b6c6d6e6f707172737475767778797a7b" + // nonce
		"6055a9c106de89ec2392f9cde099" + // ciphertext
		"8f5285d0cf24e41ea2dd364459784586" // Poly1305 tag
)

func unhex(t *testing.T, s string) []byte {
	t.Helper()
	b, err := hex.DecodeString(s)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestDeriveKeyMatchesReferenceArgon2(t *testing.T) {
	salt := unhex(t, "000102030405060708090a0b0c0d0e0f")
	params := kdfParams{Time: 3, MemoryKiB: 65536, Threads: 4}

	got := deriveKey(knownPassword, salt, params)

	if want := unhex(t, knownKey); !bytes.Equal(got, want) {
		t.Errorf("deriveKey = %x, want %x", got, want)
	}
}

func TestDeriveKeyGivesItsMemoryBack(t *testing.T) {
	deriveKey(knownPassword, make([]byte, saltSize), kdfParams{Time: 1, MemoryKiB: 128 * 1024, Threads: 4})

	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	if held := (m.HeapSys - m.HeapReleased) >> 20; held > 64 {
		t.Errorf("the program still holds %d MiB", held)
	}
}

func TestOpenReadsDataSealedByLibsodium(t *testing.T) {
	got, err := open(unhex(t, knownKey), unhex(t, knownSealed), "localpass/v1/test")

	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "attack at dawn" {
		t.Errorf("open = %q", got)
	}
}

func TestSealThenOpenReturnsPlaintext(t *testing.T) {
	key := unhex(t, knownKey)
	plaintext := []byte("s3cret żółw")

	got, err := open(key, seal(key, plaintext, "label"), "label")

	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, plaintext) {
		t.Errorf("open(seal(p)) = %q, want %q", got, plaintext)
	}
}

func TestSealUsesFreshNonce(t *testing.T) {
	key := unhex(t, knownKey)

	first := seal(key, []byte("same text"), "label")
	second := seal(key, []byte("same text"), "label")

	if bytes.Equal(first, second) {
		t.Error("sealing the same text twice gave identical output, so the nonce repeats")
	}
}

func TestOpenRejectsAnyChangedByte(t *testing.T) {
	key := unhex(t, knownKey)
	sealed := unhex(t, knownSealed)

	for i := range sealed {
		changed := bytes.Clone(sealed)
		changed[i] ^= 1
		if _, err := open(key, changed, "localpass/v1/test"); err == nil {
			t.Errorf("open accepted data with byte %d changed", i)
		}
	}
}

func TestOpenRejectsWrongKeyLabelAndLength(t *testing.T) {
	key := unhex(t, knownKey)
	wrongKey := bytes.Clone(key)
	wrongKey[0] ^= 1
	sealed := unhex(t, knownSealed)

	tests := []struct {
		name   string
		key    []byte
		sealed []byte
		label  string
	}{
		{"wrong key", wrongKey, sealed, "localpass/v1/test"},
		{"wrong label", key, sealed, "localpass/v1/other"},
		{"empty data", key, nil, "localpass/v1/test"},
		{"shorter than a nonce", key, sealed[:23], "localpass/v1/test"},
		{"nonce without a tag", key, sealed[:24], "localpass/v1/test"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := open(tt.key, tt.sealed, tt.label); err == nil {
				t.Error("open succeeded, want an error")
			}
		})
	}
}
