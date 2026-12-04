package main

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/pythonandchips/planner/internal/cli"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// binary is the planner binary TestMain builds once for every test.
var binary string

func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "planner-test-")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	binary = filepath.Join(dir, "planner")
	build := exec.Command("go", "build", "-o", binary, ".")
	build.Stdout = os.Stdout
	build.Stderr = os.Stderr
	if err := build.Run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		_ = os.RemoveAll(dir)
		os.Exit(1)
	}
	code := m.Run()
	_ = os.RemoveAll(dir)
	os.Exit(code)
}

// planner runs the binary with args in the current directory and returns stdout, stderr and the exit code.
func planner(t *testing.T, args ...string) (stdout, stderr string, code int) {
	t.Helper()
	var out, errOut bytes.Buffer
	cmd := exec.Command(binary, args...)
	cmd.Stdout = &out
	cmd.Stderr = &errOut
	err := cmd.Run()
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		return out.String(), errOut.String(), exitErr.ExitCode()
	}
	require.NoError(t, err)
	return out.String(), errOut.String(), 0
}

func isFile(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.Mode().IsRegular()
}

func TestPlanner(t *testing.T) {
	t.Run("prints usage and exits 1 with no args", func(t *testing.T) {
		t.Chdir(t.TempDir())
		_, stderr, code := planner(t)

		assert.Equal(t, 1, code)
		assert.Equal(t, cli.Usage, stderr)
	})

	t.Run("creates a plan folder with an ITERATION-001.md with new", func(t *testing.T) {
		t.Chdir(t.TempDir())
		stdout, _, code := planner(t, "new", "Hello World")

		assert.Equal(t, 0, code)
		assert.Regexp(t, regexp.MustCompile(`\Adocs/plans/\d{12}-hello-world/ITERATION-001\.md\n\z`), stdout)
		assert.True(t, isFile(strings.TrimSuffix(stdout, "\n")))
	})

	t.Run("creates the next iteration file with next", func(t *testing.T) {
		t.Chdir(t.TempDir())
		stdout, _, _ := planner(t, "new", "Next Test")
		stdout, _, code := planner(t, "next", filepath.Dir(strings.TrimSuffix(stdout, "\n")))

		assert.Equal(t, 0, code)
		assert.Regexp(t, regexp.MustCompile(`\Adocs/plans/\d{12}-next-test/ITERATION-002\.md\n\z`), stdout)
		assert.True(t, isFile(strings.TrimSuffix(stdout, "\n")))
	})

	t.Run("lists the shipped skills", func(t *testing.T) {
		t.Chdir(t.TempDir())
		stdout, _, code := planner(t, "skills", "list")

		assert.Equal(t, 0, code)
		assert.Regexp(t, regexp.MustCompile(`\Acommit-message +\S`), stdout)
	})

	t.Run("reports a missing iteration file", func(t *testing.T) {
		t.Chdir(t.TempDir())
		_, stderr, code := planner(t, "plan", "ITERATION-001.md")

		assert.Equal(t, 1, code)
		assert.Equal(t, "[planner] ITERATION-001.md does not exist\n", stderr)
	})

	t.Run("reports a missing iteration file for explore", func(t *testing.T) {
		t.Chdir(t.TempDir())
		_, stderr, code := planner(t, "explore", "ITERATION-001.md")

		assert.Equal(t, 1, code)
		assert.Equal(t, "[planner] ITERATION-001.md does not exist\n", stderr)
	})

	t.Run("reports a missing plan file for summarise", func(t *testing.T) {
		t.Chdir(t.TempDir())
		_, stderr, code := planner(t, "summarise", "PLAN-001.md")

		assert.Equal(t, 1, code)
		assert.Equal(t, "[planner] PLAN-001.md does not exist\n", stderr)
	})

	t.Run("prints the version", func(t *testing.T) {
		t.Chdir(t.TempDir())
		stdout, _, code := planner(t, "--version")

		assert.Equal(t, 0, code)
		assert.Equal(t, "planner version 0.2.0\n", stdout)
	})

	t.Run("reports claude missing from the PATH", func(t *testing.T) {
		t.Chdir(t.TempDir())
		require.NoError(t, os.WriteFile("ITERATION-001.md", []byte("x"), 0o644))
		t.Setenv("PATH", t.TempDir())
		_, stderr, code := planner(t, "plan", "ITERATION-001.md")

		assert.Equal(t, 1, code)
		assert.Equal(t, "[planner] claude is not installed; see https://docs.claude.com/en/docs/claude-code\n", stderr)
	})
}
