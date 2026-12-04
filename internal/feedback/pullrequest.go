// Package feedback turns a pull request's open review feedback into markdown for an iteration file.
package feedback

import (
	"errors"
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// GH runs gh and unmarshals its JSON output into v.
type GH interface {
	JSON(v any, args ...string) error
}

var url = regexp.MustCompile(`\Ahttps?://([^/]+)/([^/]+)/([^/]+)/pull/\d+`)

var states = map[string]string{
	"APPROVED":          "Approved",
	"CHANGES_REQUESTED": "Changes requested",
	"COMMENTED":         "Commented",
	"DISMISSED":         "Dismissed",
}

// Query is the GraphQL query for a pull request's review threads, reviews and comments.
const Query = `query($owner: String!, $name: String!, $number: Int!) {
  repository(owner: $owner, name: $name) {
    pullRequest(number: $number) {
      reviewThreads(first: 100) {
        pageInfo { hasNextPage }
        nodes {
          isResolved
          isOutdated
          path
          line
          comments(first: 100) {
            pageInfo { hasNextPage }
            nodes { author { login } body state }
          }
        }
      }
      reviews(first: 100) {
        pageInfo { hasNextPage }
        nodes { author { login } state body }
      }
      comments(first: 100) {
        pageInfo { hasNextPage }
        nodes { author { login } body }
      }
    }
  }
}
`

// View is what `gh pr view --json number,title,url` prints.
type View struct {
	Number int    `json:"number"`
	Title  string `json:"title"`
	URL    string `json:"url"`
}

// PageInfo says whether a list has another page.
type PageInfo struct {
	HasNextPage bool `json:"hasNextPage"`
}

// Author is a comment's author; it is nil for a deleted account.
type Author struct {
	Login string `json:"login"`
}

// Node is a comment, review or thread comment.
type Node struct {
	Author *Author `json:"author"`
	Body   string  `json:"body"`
	State  string  `json:"state"`
}

// Nodes is one page of comments.
type Nodes struct {
	PageInfo PageInfo `json:"pageInfo"`
	Nodes    []Node   `json:"nodes"`
}

// Thread is an inline review thread.
type Thread struct {
	IsResolved bool   `json:"isResolved"`
	IsOutdated bool   `json:"isOutdated"`
	Path       string `json:"path"`
	Line       *int   `json:"line"`
	Comments   Nodes  `json:"comments"`
}

// Threads is one page of review threads.
type Threads struct {
	PageInfo PageInfo `json:"pageInfo"`
	Nodes    []Thread `json:"nodes"`
}

// Pull is the pull request in the GraphQL response.
type Pull struct {
	ReviewThreads Threads `json:"reviewThreads"`
	Reviews       Nodes   `json:"reviews"`
	Comments      Nodes   `json:"comments"`
}

// Response is the GraphQL response.
type Response struct {
	Data struct {
		Repository struct {
			PullRequest Pull `json:"pullRequest"`
		} `json:"repository"`
	} `json:"data"`
}

type keptThread struct {
	Thread
	kept []Node
}

// PullRequest is a pull request's open review feedback.
type PullRequest struct {
	pr       string
	view     View
	threads  []keptThread
	reviews  []Node
	comments []Node
}

// Fetch asks gh for the pull request pr, then for its review threads, reviews and comments.
func Fetch(client GH, pr string) (*PullRequest, error) {
	var view View
	if err := client.JSON(&view, "pr", "view", pr, "--json", "number,title,url"); err != nil {
		return nil, err
	}
	match := url.FindStringSubmatch(view.URL)
	if match == nil {
		return nil, errors.New("gh returned an unexpected pull request URL: " + view.URL)
	}
	var data Response
	err := client.JSON(&data, "api", "graphql", "--hostname", match[1], "-f", "query="+Query,
		"-f", "owner="+match[2], "-f", "name="+match[3], "-F", "number="+strconv.Itoa(view.Number))
	if err != nil {
		return nil, err
	}
	return New(pr, view, data.Data.Repository.PullRequest)
}

// New filters the feedback in pull. It fails when a list has more than one page.
func New(pr string, view View, pull Pull) (*PullRequest, error) {
	if tooMany(pull) {
		return nil, fmt.Errorf("%s has more than 100 review threads, reviews, comments or replies in one list; "+
			"planner cannot fetch them all", pr)
	}
	return &PullRequest{pr: pr, view: view, threads: threads(pull), reviews: reviews(pull),
		comments: comments(pull)}, nil
}

func tooMany(pull Pull) bool {
	if pull.ReviewThreads.PageInfo.HasNextPage || pull.Reviews.PageInfo.HasNextPage ||
		pull.Comments.PageInfo.HasNextPage {
		return true
	}
	for _, thread := range pull.ReviewThreads.Nodes {
		if thread.Comments.PageInfo.HasNextPage {
			return true
		}
	}
	return false
}

// rubyWhitespace is what Ruby's String#strip removes.
const rubyWhitespace = " \t\n\v\f\r\x00"

func blank(node Node) bool { return strings.Trim(node.Body, rubyWhitespace) == "" }

func threads(pull Pull) []keptThread {
	var kept []keptThread
	for _, thread := range pull.ReviewThreads.Nodes {
		if thread.IsResolved || thread.IsOutdated {
			continue
		}
		var nodes []Node
		for _, node := range thread.Comments.Nodes {
			if !blank(node) && node.State != "PENDING" {
				nodes = append(nodes, node)
			}
		}
		if len(nodes) > 0 {
			kept = append(kept, keptThread{Thread: thread, kept: nodes})
		}
	}
	sort.SliceStable(kept, func(i, j int) bool {
		if kept[i].Path != kept[j].Path {
			return kept[i].Path < kept[j].Path
		}
		return line(kept[i].Thread) < line(kept[j].Thread)
	})
	return kept
}

func line(thread Thread) int {
	if thread.Line == nil {
		return 0
	}
	return *thread.Line
}

func reviews(pull Pull) []Node {
	var kept []Node
	for _, node := range pull.Reviews.Nodes {
		if _, ok := states[node.State]; ok && !blank(node) {
			kept = append(kept, node)
		}
	}
	return kept
}

func comments(pull Pull) []Node {
	var kept []Node
	for _, node := range pull.Comments.Nodes {
		if !blank(node) {
			kept = append(kept, node)
		}
	}
	return kept
}

// Empty reports whether no feedback is left after filtering.
func (p *PullRequest) Empty() bool {
	return len(p.threads) == 0 && len(p.reviews) == 0 && len(p.comments) == 0
}

// Markdown renders the feedback as the body of an iteration file.
func (p *PullRequest) Markdown() string {
	parts := []string{p.header()}
	for _, section := range []string{p.inlineSection(), p.reviewsSection(), p.conversationSection()} {
		if section != "" {
			parts = append(parts, section)
		}
	}
	return strings.Join(parts, "\n\n") + "\n"
}

func (p *PullRequest) header() string {
	return fmt.Sprintf("# Review feedback — PR #%d: %s\n\n%s\n\nAddress the review comments below.",
		p.view.Number, p.view.Title, p.view.URL)
}

func (p *PullRequest) inlineSection() string {
	if len(p.threads) == 0 {
		return ""
	}
	blocks := make([]string, 0, len(p.threads))
	for _, thread := range p.threads {
		heading := thread.Path
		if thread.Line != nil {
			heading = fmt.Sprintf("%s:%d", thread.Path, *thread.Line)
		}
		entries := make([]string, 0, len(thread.kept))
		for _, node := range thread.kept {
			entries = append(entries, entry(node, ""))
		}
		blocks = append(blocks, "### "+heading+"\n\n"+strings.Join(entries, "\n"))
	}
	return "## Inline comments\n\n" + strings.Join(blocks, "\n\n")
}

func (p *PullRequest) reviewsSection() string {
	if len(p.reviews) == 0 {
		return ""
	}
	entries := make([]string, 0, len(p.reviews))
	for _, node := range p.reviews {
		entries = append(entries, entry(node, states[node.State]))
	}
	return "## Reviews\n\n" + strings.Join(entries, "\n")
}

func (p *PullRequest) conversationSection() string {
	if len(p.comments) == 0 {
		return ""
	}
	entries := make([]string, 0, len(p.comments))
	for _, node := range p.comments {
		entries = append(entries, entry(node, ""))
	}
	return "## Conversation\n\n" + strings.Join(entries, "\n")
}

func entry(node Node, label string) string {
	author := "ghost"
	if node.Author != nil {
		author = node.Author.Login
	}
	first := "- **" + author + "**:"
	if label != "" {
		first = "- **" + author + "** (" + label + "):"
	}
	lines := []string{first}
	body := strings.Trim(strings.ReplaceAll(node.Body, "\r\n", "\n"), rubyWhitespace)
	for _, l := range strings.Split(body, "\n") {
		lines = append(lines, strings.TrimRight("  > "+l, rubyWhitespace))
	}
	return strings.Join(lines, "\n")
}
