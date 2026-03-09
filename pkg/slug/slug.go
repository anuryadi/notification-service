package slug

import (
	"regexp"
	"strings"
	"unicode"

	"golang.org/x/text/runes"
	"golang.org/x/text/transform"
	"golang.org/x/text/unicode/norm"
)

var (
	nonAlphanumericRegex = regexp.MustCompile(`[^a-z0-9]+`)
	multipleHyphensRegex = regexp.MustCompile(`-+`)
)

// Make creates a URL-friendly slug from a string
func Make(s string) string {
	// Convert to lowercase
	s = strings.ToLower(s)

	// Remove accents and diacritics
	t := transform.Chain(norm.NFD, runes.Remove(runes.In(unicode.Mn)), norm.NFC)
	s, _, _ = transform.String(t, s)

	// Replace spaces with hyphens
	s = strings.ReplaceAll(s, " ", "-")

	// Remove non-alphanumeric characters
	s = nonAlphanumericRegex.ReplaceAllString(s, "-")

	// Replace multiple hyphens with single hyphen
	s = multipleHyphensRegex.ReplaceAllString(s, "-")

	// Trim hyphens from start and end
	s = strings.Trim(s, "-")

	return s
}

// MakeUnique creates a unique slug by appending a number if needed
func MakeUnique(s string, existsFn func(string) bool) string {
	slug := Make(s)
	originalSlug := slug

	counter := 1
	for existsFn(slug) {
		slug = fmt.Sprintf("%s-%d", originalSlug, counter)
		counter++
	}

	return slug
}
