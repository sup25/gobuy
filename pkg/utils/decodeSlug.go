package utils

import (
	"errors"
	"strings"
)

// DecodeSlug converts a slug string to a readable name.
// e.g., "laptops-nepal" → "Laptops Nepal"
func DecodeSlug(slug string) (string, error) {
	if slug == "" {
		return "", errors.New("empty slug")
	}

	// Replace hyphens with spaces
	decoded := strings.ReplaceAll(slug, "-", " ")

	// Optional: Capitalize each word
	words := strings.Fields(decoded)
	for i, w := range words {
		words[i] = strings.Title(w)
	}

	return strings.Join(words, " "), nil
}
