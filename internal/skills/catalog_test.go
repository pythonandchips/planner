package skills

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func writeSkill(t *testing.T, slug, content string, extra ...string) {
	t.Helper()
	require.NoError(t, os.MkdirAll(filepath.Join("skills", slug), 0o755))
	require.NoError(t, os.WriteFile(filepath.Join("skills", slug, "SKILL.md"), []byte(content), 0o644))
	for _, file := range extra {
		path := filepath.Join("skills", slug, file)
		require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o755))
		require.NoError(t, os.WriteFile(path, []byte("x"), 0o644))
	}
}

func descriptionOf(t *testing.T, content string) string {
	t.Helper()
	writeSkill(t, "s", content)
	all, err := All(os.DirFS("skills"))
	require.NoError(t, err)
	require.Len(t, all, 1)
	return all[0].Description
}

func TestAll(t *testing.T) {
	t.Run("returns no skills for a missing dir", func(t *testing.T) {
		t.Chdir(t.TempDir())

		all, err := All(os.DirFS("skills"))
		require.NoError(t, err)
		assert.Empty(t, all)
	})

	t.Run("with several folders", func(t *testing.T) {
		t.Run("finds the folders with a SKILL.md, sorted by slug", func(t *testing.T) {
			t.Chdir(t.TempDir())
			writeSkill(t, "b", "---\nname: b\ndescription: Bee\n---\nBody\n")
			writeSkill(t, "a", "---\nname: a\ndescription: Ay\n---\nBody\n", "scripts/x.sh")
			require.NoError(t, os.MkdirAll("skills/c", 0o755))
			require.NoError(t, os.WriteFile("skills/notes.md", []byte("notes"), 0o644))

			all, err := All(os.DirFS("skills"))
			require.NoError(t, err)
			var slugs, descriptions, paths []string
			for _, skill := range all {
				slugs = append(slugs, skill.Slug)
				descriptions = append(descriptions, skill.Description)
				paths = append(paths, skill.Path)
			}
			assert.Equal(t, []string{"a", "b"}, slugs)
			assert.Equal(t, []string{"Ay", "Bee"}, descriptions)
			assert.Equal(t, []string{"a", "b"}, paths)
		})
	})

	t.Run("gives a blank description when it cannot read one", func(t *testing.T) {
		for _, content := range []string{
			"# No frontmatter\n",
			"---\ndescription: [\n---\nBody\n",
			"---\ndescription: Dated\ncreated: 2026-01-01\n---\nBody\n",
			"---\nname: s\n---\nBody\n",
		} {
			t.Chdir(t.TempDir())
			assert.Equal(t, "", descriptionOf(t, content), content)
		}
	})

	t.Run("every shipped skill names itself and has a description", func(t *testing.T) {
		catalog := Catalog()
		all, err := All(catalog)
		require.NoError(t, err)
		require.NotEmpty(t, all)
		for _, skill := range all {
			data, err := Frontmatter(catalog, skill.Path+"/SKILL.md")
			require.NoError(t, err)
			assert.Equal(t, skill.Slug, data["name"])
			assert.NotEmpty(t, strings.TrimSpace(skill.Description))
		}
	})
}
