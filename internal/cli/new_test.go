package cli

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func assertDir(t *testing.T, path string) {
	t.Helper()
	info, err := os.Stat(path)
	if assert.NoError(t, err) {
		assert.True(t, info.IsDir(), path)
	}
}

func assertEmptyFile(t *testing.T, path string) {
	t.Helper()
	info, err := os.Stat(path)
	if assert.NoError(t, err) {
		assert.True(t, info.Mode().IsRegular(), path)
		assert.Equal(t, int64(0), info.Size())
	}
}

func TestNew(t *testing.T) {
	t.Run("creates the plan folder and prints the relative path of its ITERATION-001.md", func(t *testing.T) {
		h := newHarness(t)
		require.Equal(t, 0, h.run("new", "Hello World"))

		assertDir(t, filepath.Join(h.dir, "docs/plans/202610271216-hello-world"))
		assert.Equal(t, "docs/plans/202610271216-hello-world/ITERATION-001.md\n", h.stdout.String())
	})

	t.Run("creates an empty ITERATION-001.md in the plan folder", func(t *testing.T) {
		h := newHarness(t)
		require.Equal(t, 0, h.run("new", "Hello"))

		assertEmptyFile(t, filepath.Join(h.dir, "docs/plans/202610271216-hello/ITERATION-001.md"))
	})

	t.Run("creates an empty ITERATION-001.md in the --dir folder", func(t *testing.T) {
		h := newHarness(t)
		require.Equal(t, 0, h.run("new", "--dir", "work", "Hello"))

		assertEmptyFile(t, filepath.Join(h.dir, "work/202610271216-hello/ITERATION-001.md"))
	})

	t.Run("creates an empty DECISIONS.md and TABLE-OF-CONTENT.md in the plan folder", func(t *testing.T) {
		h := newHarness(t)
		require.Equal(t, 0, h.run("new", "Hello"))

		assertEmptyFile(t, filepath.Join(h.dir, "docs/plans/202610271216-hello/DECISIONS.md"))
		assertEmptyFile(t, filepath.Join(h.dir, "docs/plans/202610271216-hello/TABLE-OF-CONTENT.md"))
	})

	t.Run("creates an empty DECISIONS.md and TABLE-OF-CONTENT.md in the --dir folder", func(t *testing.T) {
		h := newHarness(t)
		require.Equal(t, 0, h.run("new", "--dir", "work", "Hello"))

		assertEmptyFile(t, filepath.Join(h.dir, "work/202610271216-hello/DECISIONS.md"))
		assertEmptyFile(t, filepath.Join(h.dir, "work/202610271216-hello/TABLE-OF-CONTENT.md"))
	})

	t.Run("ignores extra args", func(t *testing.T) {
		h := newHarness(t)
		require.Equal(t, 0, h.run("new", "Hello", "extra"))

		assert.Equal(t, "docs/plans/202610271216-hello/ITERATION-001.md\n", h.stdout.String())
	})

	t.Run("creates the folder under --dir and prints its path", func(t *testing.T) {
		h := newHarness(t)
		require.Equal(t, 0, h.run("new", "--dir", "work/plans", "Hello"))

		assertDir(t, filepath.Join(h.dir, "work/plans/202610271216-hello"))
		assert.Equal(t, "work/plans/202610271216-hello/ITERATION-001.md\n", h.stdout.String())
	})

	t.Run("accepts -d", func(t *testing.T) {
		h := newHarness(t)
		require.Equal(t, 0, h.run("new", "-d", "work", "Hello"))

		assert.Equal(t, "work/202610271216-hello/ITERATION-001.md\n", h.stdout.String())
	})

	t.Run("accepts the option after the name", func(t *testing.T) {
		h := newHarness(t)
		require.Equal(t, 0, h.run("new", "Hello", "--dir", "work"))

		assert.Equal(t, "work/202610271216-hello/ITERATION-001.md\n", h.stdout.String())
	})

	t.Run("with a project folder", func(t *testing.T) {
		project := func(t *testing.T) *harness {
			h := newHarness(t)
			h.env.Root = filepath.Join(h.dir, "project")
			mkdir(t, h.env.Root)
			return h
		}

		t.Run("creates the folder in an absolute --dir and prints the absolute path", func(t *testing.T) {
			h := project(t)
			elsewhere := filepath.Join(h.dir, "elsewhere")
			require.Equal(t, 0, h.run("new", "--dir", elsewhere, "Hello"))

			assertDir(t, filepath.Join(h.dir, "elsewhere/202610271216-hello"))
			assert.Equal(t, elsewhere+"/202610271216-hello/ITERATION-001.md\n", h.stdout.String())
		})

		t.Run("creates the folder in a relative --dir outside the root", func(t *testing.T) {
			h := project(t)
			require.Equal(t, 0, h.run("new", "--dir", "../outside", "Hello"))

			assertDir(t, filepath.Join(h.dir, "outside/202610271216-hello"))
			assert.Equal(t, "../outside/202610271216-hello/ITERATION-001.md\n", h.stdout.String())
		})
	})

	t.Run("raises UsageError for an empty --dir", func(t *testing.T) {
		newHarness(t).assertUsage(Usage, "new", "--dir", "", "Hello")
	})

	t.Run("raises UsageError for --dir without a value", func(t *testing.T) {
		newHarness(t).assertUsage(Usage, "new", "Hello", "--dir")
	})

	t.Run("raises UsageError for an unknown option", func(t *testing.T) {
		newHarness(t).assertUsage(Usage, "new", "--nope", "Hello")
	})

	t.Run("raises UsageError without a name", func(t *testing.T) {
		newHarness(t).assertUsage(Usage, "new")
	})

	t.Run("raises UsageError for an empty name", func(t *testing.T) {
		newHarness(t).assertUsage(Usage, "new", "")
	})

	t.Run("raises Error when the name has no usable characters", func(t *testing.T) {
		newHarness(t).assertError("'!!!' does not contain any usable characters", "new", "!!!")
	})

	t.Run("raises Error when the folder already exists", func(t *testing.T) {
		h := newHarness(t)
		require.Equal(t, 0, h.run("new", "Hello"))

		h.assertError(h.dir+"/docs/plans/202610271216-hello already exists", "new", "Hello")
	})

	t.Run("names the --dir folder when it already exists", func(t *testing.T) {
		h := newHarness(t)
		require.Equal(t, 0, h.run("new", "--dir", "work", "Hello"))

		h.assertError(h.dir+"/work/202610271216-hello already exists", "new", "--dir", "work", "Hello")
	})
}

func TestPathnamePlus(t *testing.T) {
	for _, tc := range []struct{ a, b, want string }{
		{"docs/plans", "x", "docs/plans/x"},
		{"./x", "y", "./x/y"},
		{".", "y", "y"},
		{"x/.", "y", "x/y"},
		{"/a/project", "../outside/y", "/a/outside/y"},
		{"/a/project", "/abs/y", "/abs/y"},
		{"work/", "y", "work/y"},
	} {
		assert.Equal(t, tc.want, pathnamePlus(tc.a, tc.b), "%s + %s", tc.a, tc.b)
	}
}
