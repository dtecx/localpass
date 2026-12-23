// Package totp computes the one-time codes of two-factor authentication (RFC 6238).
package totp

import (
	"cmp"
	"crypto/hmac"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/base32"
	"encoding/binary"
	"errors"
	"fmt"
	"hash"
	"math"
	"net/url"
	"strconv"
	"strings"
	"time"
)

var ErrKey = errors.New("the key of one-time codes is not valid")

var hashes = map[string]func() hash.Hash{"SHA1": sha1.New, "SHA256": sha256.New, "SHA512": sha512.New}

// Code returns the code for the given moment and the time left until the next one.
//
// The key is the text that a website shows for those who cannot scan its QR code,
// or the whole otpauth:// address written in the QR code.
func Code(key string, now time.Time) (code string, left time.Duration, err error) {
	digits, period, hash := 6, 30, sha1.New
	if address, err := url.Parse(strings.TrimSpace(key)); err == nil && address.Scheme == "otpauth" {
		q := address.Query()
		key = q.Get("secret")
		digits, _ = strconv.Atoi(cmp.Or(q.Get("digits"), "6")) // 0 if it is not a number
		period, _ = strconv.Atoi(cmp.Or(q.Get("period"), "30"))
		hash = hashes[strings.ToUpper(cmp.Or(q.Get("algorithm"), "SHA1"))]
		if address.Host != "totp" {
			return "", 0, ErrKey
		}
	}
	key = strings.ToUpper(strings.NewReplacer(" ", "", "-", "", "=", "").Replace(key))
	secret, err := base32.StdEncoding.WithPadding(base32.NoPadding).DecodeString(key)
	if err != nil || len(secret) == 0 || digits < 6 || digits > 8 || period < 1 || hash == nil {
		return "", 0, ErrKey
	}

	// The code is made from the number of periods since 1970, so the website
	// gets the same one from its own clock and its own copy of the key.
	counter := now.Unix() / int64(period)
	mac := hmac.New(hash, secret)
	binary.Write(mac, binary.BigEndian, counter)
	sum := mac.Sum(nil)

	// The last four bits say which four bytes to take, without the sign bit.
	offset := sum[len(sum)-1] & 0x0F
	number := binary.BigEndian.Uint32(sum[offset:]) & 0x7FFFFFFF
	code = fmt.Sprintf("%0*d", digits, number%uint32(math.Pow10(digits)))
	return code, time.Unix((counter+1)*int64(period), 0).Sub(now), nil
}
