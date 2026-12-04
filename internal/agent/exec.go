// Package agent hands prompts to the claude CLI.
package agent

import (
	"errors"
	"os"
	"os/exec"
	"os/signal"
	"syscall"
)

// ErrNotInstalled is returned when claude is not on the PATH.
var ErrNotInstalled = errors.New("claude is not installed; see https://docs.claude.com/en/docs/claude-code")

// Exec runs name with args as a child process with planner's stdin, stdout and stderr, ignoring SIGINT while
// it runs, and returns its exit code: 128 plus the signal number when a signal killed it.
func Exec(name string, args []string) (int, error) {
	path, err := exec.LookPath(name)
	if errors.Is(err, exec.ErrNotFound) {
		return 0, ErrNotInstalled
	}
	if err != nil {
		return 0, err
	}
	cmd := exec.Command(path, args...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	interrupts := make(chan os.Signal, 1)
	signal.Notify(interrupts, os.Interrupt)
	done := make(chan struct{})
	go func() {
		for {
			select {
			case <-interrupts:
			case <-done:
				return
			}
		}
	}()
	defer func() {
		signal.Stop(interrupts)
		close(done)
	}()

	if err := cmd.Start(); err != nil {
		return 0, err
	}
	err = cmd.Wait()
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		if status, ok := exitErr.Sys().(syscall.WaitStatus); ok && status.Signaled() {
			return 128 + int(status.Signal()), nil
		}
		return exitErr.ExitCode(), nil
	}
	if err != nil {
		return 0, err
	}
	return 0, nil
}
