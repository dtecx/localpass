package vault

import (
	"crypto/cipher"
	"crypto/rand"
	"errors"
	"runtime/debug"

	"golang.org/x/crypto/argon2"
	"golang.org/x/crypto/chacha20poly1305"
)

const (
	keySize  = chacha20poly1305.KeySize // 32 bytes
	saltSize = 16
)

// kdfParams is the cost of deriving a key from the master password.
// It is stored next to the salt, so new vaults can use a higher cost
// without breaking the existing ones.
type kdfParams struct {
	Time      uint32 // passes over the memory
	MemoryKiB uint32
	Threads   uint8
}

// defaultKDF is the cost of new vaults. RFC 9106 asks for 3 passes and 4 lanes
// with at least 64 MiB; 256 MiB makes every guess about four times slower
// and still unlocks the vault in a fraction of a second.
var defaultKDF = kdfParams{Time: 3, MemoryKiB: 256 * 1024, Threads: 4}

// Limits for costs read from a file, so that a damaged file can neither crash
// the program nor make it ask for all the memory.
const (
	maxTime      = 20
	minMemoryKiB = 8 * 1024
	maxMemoryKiB = 1024 * 1024
	maxThreads   = 255
)

// deriveKey turns the master password into a 32-byte key with Argon2id.
func deriveKey(password string, salt []byte, p kdfParams) []byte {
	defer debug.FreeOSMemory() // otherwise the 256 MiB would stay with the program for minutes
	return argon2.IDKey([]byte(password), salt, p.Time, p.MemoryKiB, p.Threads, keySize)
}

// seal encrypts plaintext with XChaCha20-Poly1305 and returns
// nonce || ciphertext || tag. The label says what the data is. It is not
// stored, but open fails unless it gets the same one.
func seal(key, plaintext []byte, label string) []byte {
	aead := newAEAD(key)
	nonce := make([]byte, aead.NonceSize(), aead.NonceSize()+len(plaintext)+aead.Overhead())
	rand.Read(nonce) // never fails: crypto/rand aborts the program instead
	return aead.Seal(nonce, nonce, plaintext, []byte(label))
}

// open reverses seal. It fails if the key or the label is wrong,
// or if even one bit of the sealed data has changed.
func open(key, sealed []byte, label string) ([]byte, error) {
	aead := newAEAD(key)
	if len(sealed) < aead.NonceSize() {
		return nil, errors.New("sealed data is too short")
	}
	nonce, ciphertext := sealed[:aead.NonceSize()], sealed[aead.NonceSize():]
	return aead.Open(nil, nonce, ciphertext, []byte(label))
}

func newAEAD(key []byte) cipher.AEAD {
	aead, err := chacha20poly1305.NewX(key)
	if err != nil {
		panic(err) // the key is not 32 bytes long, which is a bug in this package
	}
	return aead
}
