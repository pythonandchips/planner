package plan

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestDecisionsPath(t *testing.T) {
	t.Run("puts the file in the folder", func(t *testing.T) {
		assert.Equal(t, "docs/plans/x/DECISIONS.md", DecisionsPath("docs/plans/x"))
	})
}
