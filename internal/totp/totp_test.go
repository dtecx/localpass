package totp

import (
	"encoding/base32"
	"errors"
	"fmt"
	"net/url"
	"testing"
	"time"
)

// The values come from RFC 6238, appendix B. The keys there are ASCII digits,
// repeated up to the output size of the hash function.
func TestCodesFromTheStandard(t *testing.T) {
	const digits = "1234567890123456789012345678901234567890123456789012345678901234"
	keySize := map[string]int{"SHA1": 20, "SHA256": 32, "SHA512": 64}
	tests := []struct {
		seconds int64
		codes   map[string]string
	}{
		{59, map[string]string{"SHA1": "94287082", "SHA256": "46119246", "SHA512": "90693936"}},
		{1111111109, map[string]string{"SHA1": "07081804", "SHA256": "68084774", "SHA512": "25091201"}},
		{1111111111, map[string]string{"SHA1": "14050471", "SHA256": "67062674", "SHA512": "99943326"}},
		{1234567890, map[string]string{"SHA1": "89005924", "SHA256": "91819424", "SHA512": "93441116"}},
		{2000000000, map[string]string{"SHA1": "69279037", "SHA256": "90698825", "SHA512": "38618901"}},
		{20000000000, map[string]string{"SHA1": "65353130", "SHA256": "77737706", "SHA512": "47863826"}},
	}
	for _, tt := range tests {
		for algorithm, want := range tt.codes {
			key := base32.StdEncoding.EncodeToString([]byte(digits[:keySize[algorithm]]))
			address := fmt.Sprintf("otpauth://totp/RFC?secret=%s&algorithm=%s&digits=8", url.QueryEscape(key), algorithm)

			got, _, err := Code(address, time.Unix(tt.seconds, 0))

			if err != nil || got != want {
				t.Errorf("%s at %d s: %q, %v, want %q", algorithm, tt.seconds, got, err, want)
			}
		}
	}
}

func TestKeyCanBeWrittenInManyWays(t *testing.T) {
	now := time.Unix(59, 0)
	const want = "287082" // the last six digits of the RFC value for SHA-1
	for _, key := range []string{
		"GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ",
		"gezd gnbv gy3t qojq gezd gnbv gy3t qojq",
		" GEZDGNBV-GY3TQOJQ-GEZDGNBV-GY3TQOJQ ",
		"otpauth://totp/GitHub:octocat?secret=GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ&issuer=GitHub",
	} {
		if got, _, err := Code(key, now); err != nil || got != want {
			t.Errorf("Code(%q) = %q, %v, want %q", key, got, err, want)
		}
	}
}

func TestTimeLeft(t *testing.T) {
	key := "GEZDGNBVGY3TQOJQ"

	_, left, err := Code(key, time.Unix(60, 0).Add(250*time.Millisecond))
	if err != nil || left != 29750*time.Millisecond {
		t.Errorf("left = %v, %v, want 29.75s", left, err)
	}

	_, left, err = Code("otpauth://totp/x?period=60&secret="+key, time.Unix(65, 0))
	if err != nil || left != 55*time.Second {
		t.Errorf("left = %v, %v, want 55s", left, err)
	}
}

func TestBadKeysAreRefused(t *testing.T) {
	for _, key := range []string{
		"",
		"not a key!",
		"0189", // these digits are not used in base32
		"otpauth://totp/x",
		"otpauth://hotp/x?secret=GEZDGNBV&counter=1", // codes that depend on a counter, not on time
		"otpauth://totp/x?secret=GEZDGNBV&digits=99",
		"otpauth://totp/x?secret=GEZDGNBV&digits=abc",
		"otpauth://totp/x?secret=GEZDGNBV&period=0",
		"otpauth://totp/x?secret=GEZDGNBV&algorithm=MD5",
	} {
		if code, _, err := Code(key, time.Unix(59, 0)); !errors.Is(err, ErrKey) {
			t.Errorf("Code(%q) = %q, %v, want ErrKey", key, code, err)
		}
	}
}
