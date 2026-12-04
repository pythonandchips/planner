package cli

import (
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func writeSkill(t *testing.T, slug, description string, extra ...string) {
	t.Helper()
	write(t, "skills/"+slug+"/SKILL.md", "---\nname: "+slug+"\ndescription: "+description+"\n---\nBody\n")
	for _, file := range extra {
		write(t, "skills/"+slug+"/"+file, file+"\n")
	}
}

// tree maps every file under dir, dotfiles included, to its content.
func tree(t *testing.T, dir string) map[string]string {
	t.Helper()
	files := map[string]string{}
	err := filepath.WalkDir(dir, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		content, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(dir, path)
		files[rel] = string(content)
		return err
	})
	require.NoError(t, err)
	return files
}

func assertMissing(t *testing.T, path string) {
	t.Helper()
	_, err := os.Stat(path)
	assert.ErrorIs(t, err, fs.ErrNotExist, path)
}

func TestSkills(t *testing.T) {
	t.Run("dispatching", func(t *testing.T) {
		t.Run("raises UsageError with the skills usage for bad usage", func(t *testing.T) {
			h := newHarness(t)
			for _, args := range [][]string{{}, {"bogus"}, {"list", "extra"}, {"install", "--bogus"},
				{"install", "extra"}} {
				h.assertUsage(SkillsUsage, append([]string{"skills"}, args...)...)
			}
		})
	})

	t.Run("list", func(t *testing.T) {
		t.Run("says so when there are no skills", func(t *testing.T) {
			h := newHarness(t)
			require.Equal(t, 0, h.run("skills", "list"))

			assert.Equal(t, "No skills available.\n", h.stdout.String())
		})

		t.Run("prints each skill with its description", func(t *testing.T) {
			h := newHarness(t)
			writeSkill(t, "yarn", "Run yarn")
			writeSkill(t, "git-commit", "How to write commits")
			require.Equal(t, 0, h.run("skills", "list"))

			assert.Equal(t, "git-commit  How to write commits\nyarn        Run yarn\n", h.stdout.String())
		})

		t.Run("prints just the slug for a blank description", func(t *testing.T) {
			h := newHarness(t)
			writeSkill(t, "yarn", "")
			require.Equal(t, 0, h.run("skills", "list"))

			assert.Equal(t, "yarn\n", h.stdout.String())
		})
	})

	t.Run("install", func(t *testing.T) {
		setup := func(t *testing.T) *harness {
			h := newHarness(t)
			writeSkill(t, "yarn", "Run yarn")
			writeSkill(t, "git-commit", "How to write commits", "scripts/x.sh")
			return h
		}

		t.Run("says so and changes nothing when there are no skills", func(t *testing.T) {
			h := setup(t)
			require.NoError(t, os.RemoveAll("skills"))

			require.Equal(t, 0, h.run("skills", "install"))
			require.Equal(t, 0, h.run("skills", "install", "--only", "nope"))

			assert.Equal(t, "No skills available.\nNo skills available.\n", h.stdout.String())
			assertMissing(t, ".claude")
		})

		t.Run("copies every skill into an empty project", func(t *testing.T) {
			h := setup(t)
			require.Equal(t, 0, h.run("skills", "install"))

			assert.Equal(t, tree(t, "skills/git-commit"), tree(t, ".claude/skills/git-commit"))
			assert.Contains(t, tree(t, ".claude/skills/git-commit"), "scripts/x.sh")
			assert.Equal(t, tree(t, "skills/yarn"), tree(t, ".claude/skills/yarn"))
		})

		t.Run("prints one line per installed skill and no prompt", func(t *testing.T) {
			h := setup(t)
			require.Equal(t, 0, h.run("skills", "install"))

			assert.Equal(t, "installed git-commit -> .claude/skills/git-commit\ninstalled yarn -> .claude/skills/yarn\n",
				h.stdout.String())
		})

		t.Run("installs into the home directory with --global", func(t *testing.T) {
			h := setup(t)
			require.Equal(t, 0, h.run("skills", "install", "--global"))

			assert.Equal(t, tree(t, "skills/yarn"), tree(t, "home/.claude/skills/yarn"))
			assertMissing(t, ".claude")
			assert.Contains(t, h.stdout.String(), "installed yarn -> ~/.claude/skills/yarn")
		})

		for _, tc := range []struct {
			flags string
			slugs []string
		}{
			{"--only yarn", []string{"yarn"}},
			{"--only=yarn", []string{"yarn"}},
			{"--only git-commit --only yarn", []string{"git-commit", "yarn"}},
		} {
			t.Run("selects "+strings.Join(tc.slugs, " and ")+" with "+tc.flags, func(t *testing.T) {
				h := setup(t)
				require.Equal(t, 0, h.run(append([]string{"skills", "install"}, strings.Fields(tc.flags)...)...))

				entries, err := os.ReadDir(".claude/skills")
				require.NoError(t, err)
				var names []string
				for _, entry := range entries {
					names = append(names, entry.Name())
				}
				slices.Sort(names)
				assert.Equal(t, tc.slugs, names)
			})
		}

		t.Run("rejects unknown --only slugs before changing anything", func(t *testing.T) {
			h := setup(t)

			h.assertError("Unknown skill: nope, zzz", "skills", "install", "--only", "yarn,nope,zzz")
			assertMissing(t, ".claude")
		})

		t.Run("with an identical installed skill", func(t *testing.T) {
			t.Run("leaves it alone without asking", func(t *testing.T) {
				h := setup(t)
				require.Equal(t, 0, h.run("skills", "install", "--only", "yarn"))
				require.NoError(t, os.Chtimes(".claude/skills/yarn/SKILL.md", time.Unix(0, 0), time.Unix(0, 0)))
				h.reset()

				require.Equal(t, 0, h.run("skills", "install", "--only", "yarn"))

				assert.Equal(t, "unchanged yarn\n", h.stdout.String())
				info, err := os.Stat(".claude/skills/yarn/SKILL.md")
				require.NoError(t, err)
				assert.True(t, info.ModTime().Equal(time.Unix(0, 0)))
			})
		})

		t.Run("with a changed installed skill", func(t *testing.T) {
			changed := func(t *testing.T) *harness {
				h := setup(t)
				require.Equal(t, 0, h.run("skills", "install", "--only", "git-commit"))
				write(t, ".claude/skills/git-commit/extra.md", "extra")
				h.reset()
				return h
			}
			const prompt = "These skills already exist in .claude/skills and will be replaced:\n  git-commit\n" +
				"Overwrite? [y/N] "

			for _, answer := range []string{"y\n", "YES\n", " yes \n"} {
				t.Run("replaces it after "+strings.ReplaceAll(answer, "\n", `\n`), func(t *testing.T) {
					h := changed(t)
					h.stdin.WriteString(answer)

					require.Equal(t, 0, h.run("skills", "install"))

					assert.True(t, strings.HasPrefix(h.stdout.String(), prompt))
					assert.Contains(t, h.stdout.String(), "installed git-commit -> .claude/skills/git-commit")
					assert.Equal(t, tree(t, "skills/git-commit"), tree(t, ".claude/skills/git-commit"))
				})
			}

			for _, answer := range []string{"n\n", "\n", ""} {
				t.Run("installs nothing after "+strings.ReplaceAll(answer, "\n", `\n`), func(t *testing.T) {
					h := changed(t)
					h.stdin.WriteString(answer)

					h.assertError("Install cancelled", "skills", "install")
					_, err := os.Stat(".claude/skills/git-commit/extra.md")
					assert.NoError(t, err)
					assertMissing(t, ".claude/skills/yarn")
				})
			}

			t.Run("lists only changed existing skills in the prompt", func(t *testing.T) {
				h := changed(t)
				h.stdin.WriteString("y\n")

				require.Equal(t, 0, h.run("skills", "install"))

				var indented []string
				for _, line := range strings.SplitAfter(h.stdout.String(), "\n") {
					if strings.HasPrefix(line, "  ") {
						indented = append(indented, line)
					}
				}
				assert.Equal(t, []string{"  git-commit\n"}, indented)
			})
		})
	})
}
