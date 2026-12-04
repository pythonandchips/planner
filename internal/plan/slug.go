package plan

import (
	"regexp"
	"strings"
)

var nonSlug = regexp.MustCompile(`[^a-z0-9]+`)

// Slug turns a given name into a folder-safe slug: ASCII capitals are lowercased, every run of other
// characters becomes "-", then one leading and one trailing "-" are removed.
func Slug(name string) string {
	lower := strings.Map(func(r rune) rune {
		if r >= 'A' && r <= 'Z' {
			return r + ('a' - 'A')
		}
		return r
	}, name)
	slug := nonSlug.ReplaceAllString(lower, "-")
	slug = strings.TrimPrefix(slug, "-")
	return strings.TrimSuffix(slug, "-")
}
