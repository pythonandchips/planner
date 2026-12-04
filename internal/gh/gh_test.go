package gh

import (
	"errors"
	"os/exec"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestJSON(t *testing.T) {
	t.Run("parses the JSON gh prints and passes the arguments after gh", func(t *testing.T) {
		var calls [][]string
		client := Client{Run: func(name string, args ...string) ([]byte, []byte, error) {
			calls = append(calls, append([]string{name}, args...))
			return []byte(`{"a":1}`), nil, nil
		}}

		var out map[string]any
		require.NoError(t, client.JSON(&out, "pr", "view", "42"))
		assert.Equal(t, map[string]any{"a": float64(1)}, out)
		assert.Equal(t, [][]string{{"gh", "pr", "view", "42"}}, calls)
	})

	t.Run("when gh exits non-zero", func(t *testing.T) {
		t.Run("raises with the stderr", func(t *testing.T) {
			client := Client{Run: func(string, ...string) ([]byte, []byte, error) {
				return nil, []byte("not logged in\n"), errors.New("exit status 1")
			}}

			assert.EqualError(t, client.JSON(&map[string]any{}, "pr"), "gh failed: not logged in")
		})
	})

	t.Run("when gh is not installed", func(t *testing.T) {
		t.Run("raises a helpful error", func(t *testing.T) {
			client := Client{Run: func(string, ...string) ([]byte, []byte, error) {
				return nil, nil, &exec.Error{Name: "gh", Err: exec.ErrNotFound}
			}}

			assert.EqualError(t, client.JSON(&map[string]any{}, "pr"), "gh is not installed; see https://cli.github.com")
		})
	})
}
