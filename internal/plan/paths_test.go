package plan

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNextLetters(t *testing.T) {
	for in, want := range map[string]string{"a": "b", "y": "z", "z": "aa", "az": "ba", "zz": "aaa"} {
		assert.Equal(t, want, NextLetters(in), in)
	}
}

func TestFreeName(t *testing.T) {
	taken := map[string]bool{"x": true, "x-a": true}
	assert.Equal(t, "x-b", FreeName("x", func(name string) bool { return taken[name] }))
	assert.Equal(t, "y", FreeName("y", func(name string) bool { return taken[name] }))
}

func TestJoin(t *testing.T) {
	for _, tc := range []struct{ dir, name, want string }{
		{"./x", "a", "./x/a"},
		{"x/", "a", "x/a"},
		{"x//", "a", "x/a"},
		{".", "a", "./a"},
		{"/", "a", "/a"},
	} {
		assert.Equal(t, tc.want, Join(tc.dir, tc.name), "%q + %q", tc.dir, tc.name)
	}
}

func TestDir(t *testing.T) {
	for path, want := range map[string]string{
		"./x/a": "./x", "x/a/": "x", "a": ".", "/a": "/", "x//a": "x", "": ".", "./a": ".",
	} {
		assert.Equal(t, want, Dir(path), path)
	}
}

func TestTrimTrailingSlash(t *testing.T) {
	assert.Equal(t, "x", TrimTrailingSlash("x/"))
	assert.Equal(t, "x/", TrimTrailingSlash("x//"))
	assert.Equal(t, "x", TrimTrailingSlash("x"))
}

func TestNextIteration(t *testing.T) {
	inTempDir(t)
	writeNames(t, "ITERATION-001.md", "ITERATION-004.md", "ITERATION-9.md")
	require.NoError(t, os.MkdirAll("x/ITERATION-007.md", 0o755))

	path, err := NextIteration("x")
	require.NoError(t, err)
	assert.Equal(t, "x/ITERATION-005.md", path)
}
