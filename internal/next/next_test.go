package next

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// fakeGH returns canned gh JSON or an error and records the arguments it was called with.
type fakeGH struct {
	data  any
	err   error
	calls [][]string
}

func (g *fakeGH) JSON(v any, args ...string) error {
	g.calls = append(g.calls, args)
	if g.err != nil {
		return g.err
	}
	encoded, err := json.Marshal(g.data)
	if err != nil {
		return err
	}
	return json.Unmarshal(encoded, v)
}

const url = "https://github.com/o/r/issues/12"

func TestFetch(t *testing.T) {
	t.Run("asks gh for the issue's ID, number, title, body and URL", func(t *testing.T) {
		gh := &fakeGH{data: map[string]any{"id": "I_1", "number": 12, "title": "Add login", "body": "Users need to log in.",
			"url": url}}

		issue, err := Fetch(gh, url)

		require.NoError(t, err)
		assert.Equal(t, [][]string{{"issue", "view", url, "--json", "id,number,title,body,url"}}, gh.calls)
		assert.Equal(t, Issue{ID: "I_1", Number: 12, Title: "Add login", Body: "Users need to log in.", URL: url}, issue)
	})

	t.Run("returns gh's error", func(t *testing.T) {
		failure := errors.New("gh failed: not found")

		_, err := Fetch(&fakeGH{err: failure}, "12")

		assert.Equal(t, failure, err)
	})
}

func TestMarkdown(t *testing.T) {
	t.Run("quotes the body under the heading and URL", func(t *testing.T) {
		issue := Issue{Number: 12, Title: "Add login", URL: url, Body: "Users need to log in.\r\n\r\nUse OAuth.  \n"}

		assert.Equal(t, "# Issue #12: Add login\n\nhttps://github.com/o/r/issues/12\n\n"+
			"> Users need to log in.\n>\n> Use OAuth.\n", issue.Markdown())
	})

	t.Run("writes only the heading and URL when the body is blank", func(t *testing.T) {
		issue := Issue{Number: 12, Title: "Add login", URL: url, Body: "  \n\t"}

		assert.Equal(t, "# Issue #12: Add login\n\nhttps://github.com/o/r/issues/12\n", issue.Markdown())
	})
}

func TestCreate(t *testing.T) {
	t.Run("writes the content to the next iteration file and returns its path", func(t *testing.T) {
		dir := t.TempDir()
		require.NoError(t, os.WriteFile(filepath.Join(dir, "ITERATION-001.md"), nil, 0o644))

		path, err := Create(dir, "brief\n")

		require.NoError(t, err)
		assert.Equal(t, dir+"/ITERATION-002.md", path)
		content, err := os.ReadFile(path)
		require.NoError(t, err)
		assert.Equal(t, "brief\n", string(content))
	})

	t.Run("writes an empty file when the content is empty", func(t *testing.T) {
		path, err := Create(t.TempDir(), "")

		require.NoError(t, err)
		content, err := os.ReadFile(path)
		require.NoError(t, err)
		assert.Empty(t, content)
	})
}

// projectGH returns the given project items for the query, fails the query or the move when told to, and
// records the arguments it was called with.
type projectGH struct {
	items             []any
	queryErr, moveErr error
	calls             [][]string
}

func (g *projectGH) JSON(v any, args ...string) error {
	g.calls = append(g.calls, args)
	if slices.Contains(args, "query="+MoveMutation) {
		return g.moveErr
	}
	if g.queryErr != nil {
		return g.queryErr
	}
	encoded, err := json.Marshal(map[string]any{"data": map[string]any{"node": map[string]any{
		"projectItems": map[string]any{"nodes": g.items}}}})
	if err != nil {
		return err
	}
	return json.Unmarshal(encoded, v)
}

func projectItem(title, status string, options ...string) map[string]any {
	var field any
	if len(options) > 0 {
		opts := make([]any, len(options))
		for i, name := range options {
			opts[i] = map[string]any{"id": "opt-" + name, "name": name}
		}
		field = map[string]any{"id": "F_" + title, "options": opts}
	}
	return map[string]any{
		"id":               "PVTI_" + title,
		"project":          map[string]any{"id": "P_" + title, "title": title, "field": field},
		"fieldValueByName": map[string]any{"name": status},
	}
}

func moveArgs(title, option string) []string {
	return []string{"api", "graphql", "--hostname", "github.com", "-f", "query=" + MoveMutation, "-f",
		"project=P_" + title, "-f", "item=PVTI_" + title, "-f", "field=F_" + title, "-f", "option=opt-" + option}
}

func TestMove(t *testing.T) {
	issue := Issue{ID: "I_1", Number: 12, Title: "Add login", URL: url}
	twoProjects := func() []any {
		return []any{projectItem("Roadmap", "Todo", "Todo", "In progress"),
			projectItem("Bugs", "Todo", "Todo", "In progress")}
	}

	t.Run("asks gh for the issue's project items on the issue's host", func(t *testing.T) {
		gh := &projectGH{}

		require.NoError(t, Move(gh, issue, strings.NewReader(""), &bytes.Buffer{}))

		assert.Equal(t, []string{"api", "graphql", "--hostname", "github.com", "-f", "query=" + ProjectQuery, "-f",
			"id=I_1"}, gh.calls[0])
	})

	t.Run("does nothing when the issue is on no project", func(t *testing.T) {
		gh := &projectGH{}
		out := &bytes.Buffer{}

		require.NoError(t, Move(gh, issue, strings.NewReader(""), out))

		assert.Len(t, gh.calls, 1)
		assert.Empty(t, out.String())
	})

	t.Run("moves the card to the In progress status and says so", func(t *testing.T) {
		gh := &projectGH{items: []any{projectItem("Roadmap", "Todo", "Todo", "In Progress")}}
		out := &bytes.Buffer{}

		require.NoError(t, Move(gh, issue, strings.NewReader(""), out))

		assert.Equal(t, moveArgs("Roadmap", "In Progress"), gh.calls[1])
		assert.Equal(t, "Moved #12 to In Progress in Roadmap\n", out.String())
	})

	t.Run("leaves a card that is already In progress", func(t *testing.T) {
		gh := &projectGH{items: []any{projectItem("Roadmap", "in progress", "Todo", "In progress")}}
		out := &bytes.Buffer{}

		require.NoError(t, Move(gh, issue, strings.NewReader(""), out))

		assert.Len(t, gh.calls, 1)
		assert.Empty(t, out.String())
	})

	t.Run("returns an error when the project has no Status field", func(t *testing.T) {
		gh := &projectGH{items: []any{projectItem("Roadmap", "")}}

		err := Move(gh, issue, strings.NewReader(""), &bytes.Buffer{})

		require.EqualError(t, err, "Roadmap has no Status field")
		assert.Len(t, gh.calls, 1)
	})

	t.Run("asks which project when the issue is on several", func(t *testing.T) {
		gh := &projectGH{items: twoProjects()}
		out := &bytes.Buffer{}

		require.NoError(t, Move(gh, issue, strings.NewReader("2\n"), out))

		assert.Equal(t, moveArgs("Bugs", "In progress"), gh.calls[1])
		assert.Equal(t, "Which project should #12 move in?\n  1) Roadmap\n  2) Bugs\n  0) Do not move\n"+
			"Choice: Moved #12 to In progress in Bugs\n", out.String())
	})

	t.Run("asks again after a blank or invalid choice", func(t *testing.T) {
		gh := &projectGH{items: twoProjects()}
		out := &bytes.Buffer{}

		require.NoError(t, Move(gh, issue, strings.NewReader("\nx\n3\n1\n"), out))

		assert.Equal(t, 4, strings.Count(out.String(), "Which project should #12 move in?"))
		assert.Equal(t, moveArgs("Roadmap", "In progress"), gh.calls[1])
	})

	t.Run("does not move when the choice is 0", func(t *testing.T) {
		gh := &projectGH{items: twoProjects()}

		require.NoError(t, Move(gh, issue, strings.NewReader("0\n"), &bytes.Buffer{}))

		assert.Len(t, gh.calls, 1)
	})

	t.Run("does not move when the input ends", func(t *testing.T) {
		gh := &projectGH{items: twoProjects()}
		out := &bytes.Buffer{}

		require.NoError(t, Move(gh, issue, strings.NewReader(""), out))

		assert.Len(t, gh.calls, 1)
		assert.True(t, strings.HasSuffix(out.String(), "Choice: "))
	})

	t.Run("asks which status when the project has no In progress status", func(t *testing.T) {
		gh := &projectGH{items: []any{projectItem("Roadmap", "Todo", "Todo", "Doing", "Done")}}
		out := &bytes.Buffer{}

		require.NoError(t, Move(gh, issue, strings.NewReader("2\n"), out))

		assert.Equal(t, moveArgs("Roadmap", "Doing"), gh.calls[1])
		assert.Equal(t, "Roadmap has no In progress status. Which status should #12 move to?\n"+
			"  1) Todo\n  2) Doing\n  3) Done\n  0) Do not move\nChoice: Moved #12 to Doing in Roadmap\n",
			out.String())
	})

	t.Run("returns gh's error from the query", func(t *testing.T) {
		failure := errors.New("gh failed: missing scope")

		err := Move(&projectGH{queryErr: failure}, issue, strings.NewReader(""), &bytes.Buffer{})

		assert.Equal(t, failure, err)
	})

	t.Run("returns gh's error from the move", func(t *testing.T) {
		failure := errors.New("gh failed: missing scope")
		gh := &projectGH{items: []any{projectItem("Roadmap", "Todo", "Todo", "In progress")}, moveErr: failure}
		out := &bytes.Buffer{}

		err := Move(gh, issue, strings.NewReader(""), out)

		assert.Equal(t, failure, err)
		assert.Empty(t, out.String())
	})
}
