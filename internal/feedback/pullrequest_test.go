package feedback

import (
	"encoding/json"
	"regexp"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// fakeGH returns canned gh JSON and records the arguments it was called with.
type fakeGH struct {
	view, graphql any
	calls         [][]string
}

func (g *fakeGH) JSON(v any, args ...string) error {
	g.calls = append(g.calls, args)
	data := g.graphql
	if args[0] == "pr" {
		data = g.view
	}
	encoded, err := json.Marshal(data)
	if err != nil {
		return err
	}
	return json.Unmarshal(encoded, v)
}

type m = map[string]any

func page(nodes []any, more bool) m { return m{"pageInfo": m{"hasNextPage": more}, "nodes": nodes} }

func author(login *string) any {
	if login == nil {
		return nil
	}
	return m{"login": *login}
}

func str(s string) *string { return &s }

func comment(login *string, body string, state ...string) m {
	s := "SUBMITTED"
	if len(state) > 0 {
		s = state[0]
	}
	return m{"author": author(login), "body": body, "state": s}
}

func node(login *string, body string) m { return m{"author": author(login), "body": body} }

func review(login, state, body string) m {
	return m{"author": author(&login), "state": state, "body": body}
}

type threadOpts struct{ resolved, outdated, more bool }

func thread(path string, line any, comments []any, opts threadOpts) m {
	return m{"isResolved": opts.resolved, "isOutdated": opts.outdated, "path": path, "line": line,
		"comments": page(comments, opts.more)}
}

type fixture struct {
	url                        string
	threads, reviews, comments []any
	moreThreads                bool
}

func (f fixture) gh() *fakeGH {
	url := f.url
	if url == "" {
		url = "https://github.com/o/r/pull/42"
	}
	pull := m{"reviewThreads": page(f.threads, f.moreThreads), "reviews": page(f.reviews, false),
		"comments": page(f.comments, false)}
	return &fakeGH{view: m{"number": 42, "title": "Add login", "url": url},
		graphql: m{"data": m{"repository": m{"pullRequest": pull}}}}
}

func fetch(t *testing.T, f fixture) *PullRequest {
	t.Helper()
	pull, err := Fetch(f.gh(), "42")
	require.NoError(t, err)
	return pull
}

func TestPullRequest(t *testing.T) {
	t.Run("with every kind of comment", func(t *testing.T) {
		t.Run("renders the feedback as markdown", func(t *testing.T) {
			f := fixture{
				threads: []any{
					thread("lib/foo.rb", 12, []any{comment(str("alice"), "Rename this method."),
						comment(str("bob"), "Agreed.")}, threadOpts{}),
					thread("README.md", nil, []any{comment(str("carol"), "Add a usage section.")}, threadOpts{}),
				},
				reviews:  []any{review("alice", "CHANGES_REQUESTED", "Needs specs.\r\n\r\nSee lib/foo.rb.")},
				comments: []any{node(nil, "Can we update the README?")},
			}

			assert.Equal(t, `# Review feedback — PR #42: Add login

https://github.com/o/r/pull/42

Address the review comments below.

## Inline comments

### README.md

- **carol**:
  > Add a usage section.

### lib/foo.rb:12

- **alice**:
  > Rename this method.
- **bob**:
  > Agreed.

## Reviews

- **alice** (Changes requested):
  > Needs specs.
  >
  > See lib/foo.rb.

## Conversation

- **ghost**:
  > Can we update the README?
`, fetch(t, f).Markdown())
		})
	})

	t.Run("asks gh for the pull request, then for its comments", func(t *testing.T) {
		gh := fixture{}.gh()
		_, err := Fetch(gh, "42")
		require.NoError(t, err)

		assert.Equal(t, []string{"pr", "view", "42", "--json", "number,title,url"}, gh.calls[0])
		last := gh.calls[len(gh.calls)-1]
		assert.Equal(t, []string{"api", "graphql", "--hostname", "github.com"}, last[:4])
		for _, arg := range []string{"owner=o", "name=r", "number=42"} {
			assert.Contains(t, last, arg)
		}
	})

	t.Run("with a GitHub Enterprise URL", func(t *testing.T) {
		t.Run("passes the host as --hostname", func(t *testing.T) {
			gh := fixture{url: "https://git.example.com/o/r/pull/42"}.gh()
			_, err := Fetch(gh, "42")
			require.NoError(t, err)

			last := gh.calls[len(gh.calls)-1]
			found := false
			for i := 0; i+1 < len(last); i++ {
				found = found || (last[i] == "--hostname" && last[i+1] == "git.example.com")
			}
			assert.True(t, found)
		})
	})

	t.Run("with resolved and outdated threads", func(t *testing.T) {
		t.Run("leaves them out", func(t *testing.T) {
			f := fixture{threads: []any{
				thread("a.rb", 1, []any{comment(str("a"), "x")}, threadOpts{resolved: true}),
				thread("b.rb", 1, []any{comment(str("a"), "x")}, threadOpts{outdated: true}),
			}}

			assert.True(t, fetch(t, f).Empty())
		})
	})

	t.Run("with pending, blank, approved and dismissed reviews", func(t *testing.T) {
		t.Run("keeps only the submitted reviews with a body, labelled", func(t *testing.T) {
			f := fixture{reviews: []any{review("a", "PENDING", "draft"), review("b", "COMMENTED", "  \n"),
				review("c", "APPROVED", "LGTM"), review("d", "DISMISSED", "Stale")}}
			markdown := fetch(t, f).Markdown()

			assert.Contains(t, markdown, "- **c** (Approved):")
			assert.Contains(t, markdown, "- **d** (Dismissed):")
			assert.NotRegexp(t, regexp.MustCompile(`\*\*[ab]\*\*`), markdown)
		})
	})

	t.Run("with blank comments", func(t *testing.T) {
		t.Run("leaves them out and drops a thread with none left", func(t *testing.T) {
			f := fixture{
				threads: []any{
					thread("a.rb", 1, []any{comment(str("a"), " ")}, threadOpts{}),
					thread("b.rb", 2, []any{comment(str("a"), ""), comment(str("b"), "Keep")}, threadOpts{}),
				},
				comments: []any{node(str("c"), "\n")},
			}
			markdown := fetch(t, f).Markdown()

			assert.Contains(t, markdown, "### b.rb:2")
			assert.Contains(t, markdown, "- **b**:")
			for _, part := range []string{"a.rb", "- **a**", "- **c**"} {
				assert.NotContains(t, markdown, part)
			}
		})
	})

	t.Run("with pending thread comments", func(t *testing.T) {
		t.Run("leaves them out, keeping submitted ones, and drops a thread with none left", func(t *testing.T) {
			f := fixture{threads: []any{
				thread("a.rb", 1, []any{comment(str("a"), "draft", "PENDING")}, threadOpts{}),
				thread("b.rb", 2, []any{comment(str("b"), "draft", "PENDING"), comment(str("c"), "sent")}, threadOpts{}),
			}}
			markdown := fetch(t, f).Markdown()

			assert.Contains(t, markdown, "### b.rb:2")
			assert.Contains(t, markdown, "- **c**:")
			for _, part := range []string{"a.rb", "- **a**", "- **b**"} {
				assert.NotContains(t, markdown, part)
			}
		})
	})

	t.Run("with only conversation comments", func(t *testing.T) {
		t.Run("leaves out the empty sections", func(t *testing.T) {
			markdown := fetch(t, fixture{comments: []any{node(str("a"), "Hi")}}).Markdown()

			assert.Contains(t, markdown, "## Conversation")
			assert.NotContains(t, markdown, "## Inline comments")
			assert.NotContains(t, markdown, "## Reviews")
		})
	})

	t.Run("with everything resolved, outdated, pending or blank", func(t *testing.T) {
		t.Run("is empty", func(t *testing.T) {
			f := fixture{
				threads:  []any{thread("a.rb", 1, []any{comment(str("a"), "x")}, threadOpts{resolved: true})},
				reviews:  []any{review("a", "PENDING", "x")},
				comments: []any{node(str("a"), " ")},
			}

			assert.True(t, fetch(t, f).Empty())
		})
	})

	t.Run("when reviewThreads has another page", func(t *testing.T) {
		t.Run("raises", func(t *testing.T) {
			_, err := Fetch(fixture{moreThreads: true}.gh(), "42")

			require.Error(t, err)
			assert.Regexp(t, `42 has more than 100 review threads`, err.Error())
		})
	})

	t.Run("when one thread has more comments than a page", func(t *testing.T) {
		t.Run("raises", func(t *testing.T) {
			f := fixture{threads: []any{thread("a.rb", 1, []any{comment(str("a"), "x")}, threadOpts{more: true})}}
			_, err := Fetch(f.gh(), "42")

			require.Error(t, err)
			assert.Regexp(t, `42 has more than 100 review threads`, err.Error())
		})
	})

	t.Run("with an unexpected URL", func(t *testing.T) {
		t.Run("raises", func(t *testing.T) {
			_, err := Fetch(fixture{url: "nonsense"}.gh(), "42")

			assert.EqualError(t, err, "gh returned an unexpected pull request URL: nonsense")
		})
	})
}
