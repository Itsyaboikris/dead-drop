package handler

import (
	"path/filepath"
	"strings"
	"unicode"
)

const maxFilenameLen = 255

func SanitizeFilename(name string) string {
	base := filepath.Base(name)
	var b strings.Builder
	for _, r := range base {
		if unicode.IsControl(r) || r == 0 {
			continue
		}
		if unicode.IsSpace(r) {
			b.WriteRune('_')
			continue
		}
		if unicode.IsLetter(r) || unicode.IsNumber(r) || r == '-' || r == '_' || r == '.' {
			b.WriteRune(r)
		}
	}
	s := strings.TrimSpace(b.String())
	if len(s) > maxFilenameLen {
		s = s[:maxFilenameLen]
	}
	if s == "" {
		s = "download"
	}
	return s
}
