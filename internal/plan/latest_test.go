package plan

import (
	"os"
	"path/filepath"
	"regexp"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var (
	anyKind  = regexp.MustCompile(`\A(?:PLAN|ITERATION|FINDINGS|REVIEW)-\d+(?:-[a-z]+)?\.md\z`)
	planOnly = regexp.MustCompile(`\APLAN-\d+\.md\z`)
)

func inTempDir(t *testing.T) {
	t.Helper()
	t.Chdir(t.TempDir())
}

func writeNames(t *testing.T, names ...string) {
	t.Helper()
	require.NoError(t, os.MkdirAll("x", 0o755))
	for _, name := range names {
		require.NoError(t, os.WriteFile(filepath.Join("x", name), []byte("x"), 0o644))
	}
}

func resolve(t *testing.T, accepted *regexp.Regexp) (string, error) {
	t.Helper()
	return Latest("x", accepted, "PLAN-<N>.md")
}

func TestLatest(t *testing.T) {
	t.Run("returns a file path unchanged", func(t *testing.T) {
		inTempDir(t)
		require.NoError(t, os.WriteFile("PLAN-001.md", []byte("x"), 0o644))

		path, err := Latest("PLAN-001.md", planOnly, "PLAN-<N>.md")
		require.NoError(t, err)
		assert.Equal(t, "PLAN-001.md", path)
	})

	t.Run("returns a missing path unchanged", func(t *testing.T) {
		inTempDir(t)

		path, err := Latest("nope", planOnly, "PLAN-<N>.md")
		require.NoError(t, err)
		assert.Equal(t, "nope", path)
	})

	for _, tc := range []struct {
		name     string
		files    []string
		accepted *regexp.Regexp
		want     string
	}{
		{"picks the highest number, compared as integers", []string{"PLAN-009.md", "PLAN-010.md", "PLAN-002.md"},
			planOnly, "x/PLAN-010.md"},
		{"ignores files of other kinds", []string{"PLAN-002.md", "ITERATION-003.md"}, planOnly, "x/PLAN-002.md"},
		{"picks the last letter", []string{"FINDINGS-002.md", "FINDINGS-002-a.md", "FINDINGS-002-b.md"}, anyKind,
			"x/FINDINGS-002-b.md"},
		{"orders longer letters after shorter ones", []string{"FINDINGS-002-z.md", "FINDINGS-002-aa.md"}, anyKind,
			"x/FINDINGS-002-aa.md"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			inTempDir(t)
			writeNames(t, tc.files...)

			path, err := resolve(t, tc.accepted)
			require.NoError(t, err)
			assert.Equal(t, tc.want, path)
		})
	}

	t.Run("raises Error naming both files when two kinds share the highest number", func(t *testing.T) {
		inTempDir(t)
		writeNames(t, "REVIEW-003.md", "PLAN-003.md", "PLAN-002.md")

		_, err := resolve(t, anyKind)
		assert.EqualError(t, err,
			"x has more than one latest file: PLAN-003.md, REVIEW-003.md; give the file instead")
	})

	t.Run("raises Error when no file matches", func(t *testing.T) {
		inTempDir(t)
		writeNames(t, "ITERATION-001.md")

		_, err := resolve(t, planOnly)
		assert.EqualError(t, err, "x has no PLAN-<N>.md file")
	})

	t.Run("ignores a subfolder", func(t *testing.T) {
		inTempDir(t)
		writeNames(t, "PLAN-001.md")
		require.NoError(t, os.MkdirAll("x/PLAN-002.md", 0o755))

		path, err := resolve(t, planOnly)
		require.NoError(t, err)
		assert.Equal(t, "x/PLAN-001.md", path)
	})
}
