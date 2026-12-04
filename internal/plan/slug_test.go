package plan

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSlug(t *testing.T) {
	for input, want := range map[string]string{
		"Hello World":     "hello-world",
		"  --Foo__Bar!! ": "foo-bar",
		"!!!":             "",
		"Café":            "caf",
	} {
		t.Run(fmt.Sprintf("turns %q into %q", input, want), func(t *testing.T) {
			assert.Equal(t, want, Slug(input))
		})
	}
}
