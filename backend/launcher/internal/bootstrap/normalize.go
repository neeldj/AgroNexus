package bootstrap

import (
	"crypto/sha256"
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"
)

func NormalizeSQL(content []byte) ([]byte, error) {
	if !utf8.Valid(content) {
		return nil, fmt.Errorf("invalid UTF-8 content")
	}

	normalized := normalizeLineEndings(content)

	normalized = trimUnicodeWhitespace(normalized)

	return normalized, nil
}

func ChecksumSQL(content []byte) (string, error) {
	normalized, err := NormalizeSQL(content)
	if err != nil {
		return "", err
	}
	hash := sha256.Sum256(normalized)
	return fmt.Sprintf("%x", hash), nil
}

func ChecksumRaw(content []byte) string {
	hash := sha256.Sum256(content)
	return fmt.Sprintf("%x", hash)
}

func normalizeLineEndings(data []byte) []byte {
	s := string(data)

	s = strings.ReplaceAll(s, "\r\n", "\n")

	s = strings.ReplaceAll(s, "\r", "\n")

	return []byte(s)
}

func trimUnicodeWhitespace(data []byte) []byte {
	s := string(data)
	s = strings.TrimLeftFunc(s, unicode.IsSpace)
	s = strings.TrimRightFunc(s, unicode.IsSpace)
	return []byte(s)
}
