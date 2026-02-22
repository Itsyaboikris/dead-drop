// server/id/id.go
package id

import (
	"crypto/rand"
	"encoding/base64"
)

const length = 12 // bytes before encoding → ~16 chars URL-safe

func Generate() (string, error) {
	b := make([]byte, length)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	// URL-safe base64, no padding so no "=" in links
	return base64.URLEncoding.WithPadding(base64.NoPadding).EncodeToString(b), nil
}