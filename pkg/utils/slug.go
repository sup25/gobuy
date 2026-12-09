package utils

import (
	"regexp"
	"strings"
)

var (
	nonAlphanumericRegex = regexp.MustCompile(`[^a-z0-9\s-]`)
	multipleHyphenRegex  = regexp.MustCompile(`-+`)
	spaceRegex           = regexp.MustCompile(`\s+`)
)

func Slugify(input string) string {
	s := strings.ToLower(strings.TrimSpace(input))

	// remove special characters
	s = nonAlphanumericRegex.ReplaceAllString(s, "")

	// replace spaces with hyphens
	s = spaceRegex.ReplaceAllString(s, "-")

	// remove multiple hyphens
	s = multipleHyphenRegex.ReplaceAllString(s, "-")

	return s
}
