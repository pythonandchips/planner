package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// call is one hand-off to the fake agent: the method, the prompt, the model and the other arguments in order.
type call struct {
	Method, Prompt, Model string
	Args                  []string
}

// fakeAgent records calls and session IDs instead of launching a coding agent. When transcript is set, each
// hand-off writes it as the session's transcript under home.
type fakeAgent struct {
	calls      []call
	sessionIDs []string
	home       string
	transcript string
	code       int
	err        error
}

func (a *fakeAgent) record(c call, sessionID string) (int, error) {
	a.calls = append(a.calls, c)
	a.sessionIDs = append(a.sessionIDs, sessionID)
	if a.transcript != "" {
		dir := filepath.Join(a.home, ".claude", "projects", "-repo")
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return 0, err
		}
		if err := os.WriteFile(filepath.Join(dir, sessionID+".jsonl"), []byte(a.transcript), 0o644); err != nil {
			return 0, err
		}
	}
	return a.code, a.err
}

func (a *fakeAgent) Plan(prompt, sessionID string) (int, error) {
	return a.record(call{Method: "plan", Prompt: prompt}, sessionID)
}

func (a *fakeAgent) Run(prompt, model, sessionID string) (int, error) {
	return a.record(call{Method: "run", Prompt: prompt, Model: model}, sessionID)
}

func (a *fakeAgent) Review(prompt, model, reportFile, sourceFile, tocFile, sessionID string) (int, error) {
	return a.record(call{"review", prompt, model, []string{reportFile, sourceFile, tocFile}}, sessionID)
}

func (a *fakeAgent) Explore(prompt, model, findingsFile, tocFile, sessionID string) (int, error) {
	return a.record(call{"explore", prompt, model, []string{findingsFile, tocFile}}, sessionID)
}

func (a *fakeAgent) ExploreDeep(prompt, model, findingsFile, tocFile, branchPrefix, sessionID string) (int, error) {
	return a.record(call{"explore_deep", prompt, model, []string{findingsFile, tocFile, branchPrefix}},
		sessionID)
}

func (a *fakeAgent) Summarise(prompt, model, summaryBase, tocFile, sessionID string) (int, error) {
	return a.record(call{"summarise", prompt, model, []string{summaryBase, tocFile}}, sessionID)
}

func (a *fakeAgent) TOC(prompt, model, tocFile, sessionID string) (int, error) {
	return a.record(call{"toc", prompt, model, []string{tocFile}}, sessionID)
}

func (*fakeAgent) RunTools() []string            { return []string{"Tool"} }
func (*fakeAgent) DefaultRunModel() string       { return "default-model" }
func (*fakeAgent) DefaultReviewModel() string    { return "default-review-model" }
func (*fakeAgent) DefaultExploreModel() string   { return "default-explore-model" }
func (*fakeAgent) DefaultSummariseModel() string { return "default-summarise-model" }
func (*fakeAgent) DefaultTOCModel() string       { return "default-toc-model" }

// fakeGH returns canned gh JSON and records the arguments it was called with.
type fakeGH struct {
	view, graphql, issue any
	err, graphqlErr      error
	calls                [][]string
}

func (g *fakeGH) JSON(v any, args ...string) error {
	g.calls = append(g.calls, args)
	if g.err != nil {
		return g.err
	}
	if g.graphqlErr != nil && args[0] == "api" {
		return g.graphqlErr
	}
	data := g.graphql
	switch args[0] {
	case "issue":
		data = g.issue
	case "pr":
		data = g.view
	}
	encoded, err := json.Marshal(data)
	if err != nil {
		return err
	}
	return json.Unmarshal(encoded, v)
}

// harness runs planner in a fresh temporary directory with fakes for the outside world.
type harness struct {
	t      *testing.T
	dir    string
	stdin  *bytes.Buffer
	stdout *bytes.Buffer
	stderr *bytes.Buffer
	agent  *fakeAgent
	gh     *fakeGH
	env    Env
}

func newHarness(t *testing.T) *harness {
	t.Helper()
	dir, err := filepath.EvalSymlinks(t.TempDir())
	require.NoError(t, err)
	t.Chdir(dir)
	h := &harness{t: t, dir: dir, stdin: &bytes.Buffer{}, stdout: &bytes.Buffer{}, stderr: &bytes.Buffer{},
		agent: &fakeAgent{}, gh: &fakeGH{}}
	h.env = Env{
		Root: dir, Home: filepath.Join(dir, "home"), Stdin: h.stdin, Stdout: h.stdout, Stderr: h.stderr,
		Now:   func() time.Time { return time.Date(2026, 10, 27, 12, 16, 0, 0, time.Local) },
		Agent: h.agent, Skills: os.DirFS(filepath.Join(dir, "skills")), GH: h.gh,
	}
	h.agent.home = h.env.Home
	return h
}

// run runs planner with args and returns its exit code.
func (h *harness) run(args ...string) int {
	return Execute(h.env, args)
}

// reset forgets the output and agent calls so far.
func (h *harness) reset() {
	h.stdout.Reset()
	h.stderr.Reset()
	h.agent.calls = nil
}

// call is the first agent call.
func (h *harness) call() call {
	h.t.Helper()
	require.NotEmpty(h.t, h.agent.calls)
	return h.agent.calls[0]
}

// prompt runs planner with args and returns the prompt handed to the agent.
func (h *harness) prompt(args ...string) string {
	h.t.Helper()
	h.reset()
	require.Equal(h.t, 0, h.run(args...), h.stderr.String())
	return h.call().Prompt
}

// assertUsage checks that args is bad usage: usage on stderr and exit code 1.
func (h *harness) assertUsage(usage string, args ...string) {
	h.t.Helper()
	h.reset()
	assert.Equal(h.t, 1, h.run(args...), "args %q", args)
	assert.Equal(h.t, usage, h.stderr.String(), "args %q", args)
}

// assertError checks that args fails with message: "[planner] <message>" on stderr and exit code 1.
func (h *harness) assertError(message string, args ...string) {
	h.t.Helper()
	h.reset()
	assert.Equal(h.t, 1, h.run(args...), "args %q", args)
	assert.Equal(h.t, "[planner] "+message+"\n", h.stderr.String(), "args %q", args)
}

func write(t *testing.T, path, content string) {
	t.Helper()
	require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o755))
	require.NoError(t, os.WriteFile(path, []byte(content), 0o644))
}

func mkdir(t *testing.T, path string) {
	t.Helper()
	require.NoError(t, os.MkdirAll(path, 0o755))
}

func assertIncludes(t *testing.T, s string, parts ...string) {
	t.Helper()
	for _, part := range parts {
		assert.Contains(t, s, part)
	}
}

func assertExcludes(t *testing.T, s string, parts ...string) {
	t.Helper()
	for _, part := range parts {
		assert.NotContains(t, s, part)
	}
}

func TestCLI(t *testing.T) {
	t.Run("prints usage and returns 1 with no args", func(t *testing.T) {
		h := newHarness(t)
		h.assertUsage(Usage)
	})

	t.Run("prints usage and returns 1 for an unknown command", func(t *testing.T) {
		h := newHarness(t)
		h.assertUsage(Usage, "bogus")
	})

	t.Run("prints usage and returns 1 when a command raises UsageError", func(t *testing.T) {
		h := newHarness(t)
		h.assertUsage(Usage, "new")
	})

	t.Run("prints the skills usage and returns 1 for a bad skills subcommand", func(t *testing.T) {
		h := newHarness(t)
		h.assertUsage(SkillsUsage, "skills", "bogus")
	})

	t.Run("prints the message and returns 1 when a command raises Error", func(t *testing.T) {
		h := newHarness(t)
		h.assertError("ITERATION-001.md does not exist", "plan", "ITERATION-001.md")
	})

	t.Run("dispatches explore", func(t *testing.T) {
		h := newHarness(t)
		h.assertError("ITERATION-001.md does not exist", "explore", "ITERATION-001.md")
	})

	t.Run("dispatches summarise", func(t *testing.T) {
		h := newHarness(t)
		h.assertError("PLAN-001.md does not exist", "summarise", "PLAN-001.md")
	})

	t.Run("dispatches toc", func(t *testing.T) {
		h := newHarness(t)
		h.assertError("nope is not a directory", "toc", "nope")
	})

	t.Run("dispatches next", func(t *testing.T) {
		h := newHarness(t)
		h.assertError("nope is not a directory", "next", "nope")
	})

	t.Run("dispatches feedback", func(t *testing.T) {
		h := newHarness(t)
		h.assertError("nope is not a directory", "feedback", "nope", "42")
	})

	t.Run("returns 0 on success", func(t *testing.T) {
		h := newHarness(t)
		assert.Equal(t, 0, h.run("new", "Hello"))
		assert.Equal(t, "docs/plans/202610271216-hello/ITERATION-001.md\n", h.stdout.String())
	})
}

func TestExecuteGoOnly(t *testing.T) {
	t.Run("returns the agent's exit code and prints nothing but the missing usage", func(t *testing.T) {
		h := newHarness(t)
		write(t, "ITERATION-001.md", "x")
		h.agent.code = 3

		assert.Equal(t, 3, h.run("plan", "ITERATION-001.md"))
		assert.Empty(t, h.stdout.String())
		assert.Equal(t, "[planner] no usage found for session "+h.agent.sessionIDs[0]+"\n", h.stderr.String())
	})

	t.Run("prefixes an agent error with [planner]", func(t *testing.T) {
		h := newHarness(t)
		write(t, "ITERATION-001.md", "x")
		h.agent.err = errors.New("claude is not installed; see https://docs.claude.com/en/docs/claude-code")

		assert.Equal(t, 1, h.run("plan", "ITERATION-001.md"))
		assert.Equal(t, "[planner] claude is not installed; see https://docs.claude.com/en/docs/claude-code\n",
			h.stderr.String())
	})

	t.Run("prints the version for --version", func(t *testing.T) {
		h := newHarness(t)

		assert.Equal(t, 0, h.run("--version"))
		assert.Equal(t, "planner version 0.2.0\n", h.stdout.String())
	})

	t.Run("treats -v as bad usage", func(t *testing.T) {
		h := newHarness(t)
		h.assertUsage(Usage, "-v")
	})

	t.Run("prints help to stdout and exits 0 for --help", func(t *testing.T) {
		h := newHarness(t)

		assert.Equal(t, 0, h.run("--help"))
		assert.Contains(t, h.stdout.String(), "Available Commands:")
		assert.Empty(t, h.stderr.String())

		h.reset()
		assert.Equal(t, 0, h.run("review", "--help"))
		assert.Contains(t, h.stdout.String(), "--lens")
	})

	t.Run("prints the skills usage for skills with no subcommand", func(t *testing.T) {
		h := newHarness(t)
		h.assertUsage(SkillsUsage, "skills")
	})

	t.Run("prints the skills usage for an unknown skills install flag", func(t *testing.T) {
		h := newHarness(t)
		h.assertUsage(SkillsUsage, "skills", "install", "--bogus")
	})

	t.Run("treats an unknown flag on a command without flags as bad usage", func(t *testing.T) {
		h := newHarness(t)
		h.assertUsage(Usage, "plan", "--x")
		assert.True(t, strings.HasPrefix(Usage, "usage: planner new"))
	})
}
