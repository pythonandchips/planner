// Package next creates the next iteration file in a plan folder, optionally from a GitHub issue.
package next

import (
	"fmt"
	"os"
	"strings"

	"github.com/pythonandchips/planner/internal/plan"
)

// GH runs gh and unmarshals its JSON output into v.
type GH interface {
	JSON(v any, args ...string) error
}

// Issue is what `gh issue view --json number,title,body,url` prints.
type Issue struct {
	Number int    `json:"number"`
	Title  string `json:"title"`
	Body   string `json:"body"`
	URL    string `json:"url"`
}

// rubyWhitespace is what Ruby's String#strip removes.
const rubyWhitespace = " \t\n\v\f\r\x00"

// Fetch asks gh for the issue ref, which is anything `gh issue view` accepts.
func Fetch(client GH, ref string) (Issue, error) {
	var issue Issue
	if err := client.JSON(&issue, "issue", "view", ref, "--json", "number,title,body,url"); err != nil {
		return Issue{}, err
	}
	return issue, nil
}

// Markdown renders the issue as the body of an iteration file.
func (i Issue) Markdown() string {
	header := fmt.Sprintf("# Issue #%d: %s\n\n%s\n", i.Number, i.Title, i.URL)
	body := strings.Trim(strings.ReplaceAll(i.Body, "\r\n", "\n"), rubyWhitespace)
	if body == "" {
		return header
	}
	lines := strings.Split(body, "\n")
	for n, line := range lines {
		lines[n] = strings.TrimRight("> "+line, rubyWhitespace)
	}
	return header + "\n" + strings.Join(lines, "\n") + "\n"
}

// Create writes content to the next ITERATION-<NNN>.md in folder and returns its path.
func Create(folder, content string) (string, error) {
	path, err := plan.NextIteration(folder)
	if err != nil {
		return "", err
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		return "", err
	}
	return path, nil
}
