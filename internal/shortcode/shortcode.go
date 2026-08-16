// Package shortcode generates short, URL-safe random codes.
package shortcode

import (
	"crypto/rand"
	"errors"
)

const (
	alphabet      = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	DefaultLength = 6
)

// ErrInvalidLength is returned when a non-positive length is requested.
var ErrInvalidLength = errors.New("shortcode: length must be > 0")

// Generate returns a cryptographically random base62 code of the given length.
func Generate(length int) (string, error) {
	if length <= 0 {
		return "", ErrInvalidLength
	}

	buf := make([]byte, length)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}

	code := make([]byte, length)
	for i, b := range buf {
		code[i] = alphabet[int(b)%len(alphabet)]
	}
	return string(code), nil
}
