// Package gh runs the GitHub CLI and parses its JSON output.
package gh

import (
	"bytes"
	"encoding/json"
	"errors"
	"os/exec"
	"strings"
)

// NotInstalled is the error message when gh is not on the PATH.
const NotInstalled = "gh is not installed; see https://cli.github.com"

// Client runs gh. Run defaults to running the command with its output captured.
type Client struct {
	Run func(name string, args ...string) (stdout, stderr []byte, err error)
}

// JSON runs gh with args and unmarshals what it prints into v.
func (c Client) JSON(v any, args ...string) error {
	run := c.Run
	if run == nil {
		run = capture
	}
	stdout, stderr, err := run("gh", args...)
	if errors.Is(err, exec.ErrNotFound) {
		return errors.New(NotInstalled)
	}
	if err != nil {
		return errors.New("gh failed: " + strings.TrimSpace(string(stderr)))
	}
	return json.Unmarshal(stdout, v)
}

func capture(name string, args ...string) (stdout, stderr []byte, err error) {
	var out, errOut bytes.Buffer
	cmd := exec.Command(name, args...)
	cmd.Stdout = &out
	cmd.Stderr = &errOut
	err = cmd.Run()
	return out.Bytes(), errOut.Bytes(), err
}
