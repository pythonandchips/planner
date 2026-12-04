package agent

import (
	"os"
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const helperEnv = "PLANNER_AGENT_EXEC_HELPER_EXIT"

// TestMain lets the test binary stand in for claude: run with helperEnv set, it exits with that code.
func TestMain(m *testing.M) {
	if code := os.Getenv(helperEnv); code != "" {
		n, err := strconv.Atoi(code)
		if err != nil {
			os.Exit(100)
		}
		os.Exit(n)
	}
	os.Exit(m.Run())
}

func TestExec(t *testing.T) {
	t.Run("returns the exit code of the child", func(t *testing.T) {
		t.Setenv(helperEnv, "3")

		code, err := Exec(os.Args[0], []string{"-test.run=^$"})
		require.NoError(t, err)
		assert.Equal(t, 3, code)
	})

	t.Run("returns 0 when the child succeeds", func(t *testing.T) {
		t.Setenv(helperEnv, "0")

		code, err := Exec(os.Args[0], []string{"-test.run=^$"})
		require.NoError(t, err)
		assert.Equal(t, 0, code)
	})

	t.Run("returns ErrNotInstalled for a missing binary", func(t *testing.T) {
		t.Setenv("PATH", t.TempDir())

		_, err := Exec("claude", []string{"x"})
		assert.ErrorIs(t, err, ErrNotInstalled)
		assert.EqualError(t, err, "claude is not installed; see https://docs.claude.com/en/docs/claude-code")
	})
}
