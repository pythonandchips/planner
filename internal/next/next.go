// Package next creates the next iteration file in a plan folder, optionally from a GitHub issue.
package next

import (
	"bufio"
	"fmt"
	"io"
	neturl "net/url"
	"os"
	"strconv"
	"strings"

	"github.com/pythonandchips/planner/internal/plan"
)

// GH runs gh and unmarshals its JSON output into v.
type GH interface {
	JSON(v any, args ...string) error
}

// Issue is what `gh issue view --json id,number,title,body,url` prints.
type Issue struct {
	ID     string `json:"id"`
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
	if err := client.JSON(&issue, "issue", "view", ref, "--json", "id,number,title,body,url"); err != nil {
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

// ProjectQuery asks for the Projects v2 items of the issue with node ID $id, with each project's Status field
// and options and the item's current status.
const ProjectQuery = `query($id: ID!) {
  node(id: $id) {
    ... on Issue {
      projectItems(first: 100, includeArchived: false) {
        nodes {
          id
          project {
            id
            title
            field(name: "Status") {
              ... on ProjectV2SingleSelectField { id options { id name } }
            }
          }
          fieldValueByName(name: "Status") {
            ... on ProjectV2ItemFieldSingleSelectValue { name }
          }
        }
      }
    }
  }
}`

// MoveMutation sets a project item's single-select field to an option.
const MoveMutation = `mutation($project: ID!, $item: ID!, $field: ID!, $option: String!) {
  updateProjectV2ItemFieldValue(input: {projectId: $project, itemId: $item, fieldId: $field,
    value: {singleSelectOptionId: $option}}) {
    projectV2Item { id }
  }
}`

type option struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type item struct {
	ID      string `json:"id"`
	Project struct {
		ID    string `json:"id"`
		Title string `json:"title"`
		Field struct {
			ID      string   `json:"id"`
			Options []option `json:"options"`
		} `json:"field"`
	} `json:"project"`
	Status struct {
		Name string `json:"name"`
	} `json:"fieldValueByName"`
}

type projectItems struct {
	Data struct {
		Node struct {
			ProjectItems struct {
				Nodes []item `json:"nodes"`
			} `json:"projectItems"`
		} `json:"node"`
	} `json:"data"`
}

const inProgress = "In progress"

// Move moves the issue's project card to "In progress", asking on in which project or status to use when that
// is not clear, and writing prompts and a message to out. It returns why the card was not moved, if it was not.
func Move(client GH, issue Issue, in io.Reader, out io.Writer) error {
	parsed, err := neturl.Parse(issue.URL)
	if err != nil {
		return err
	}
	host := parsed.Host
	var resp projectItems
	if err := client.JSON(&resp, "api", "graphql", "--hostname", host, "-f", "query="+ProjectQuery, "-f",
		"id="+issue.ID); err != nil {
		return err
	}
	items := resp.Data.Node.ProjectItems.Nodes
	if len(items) == 0 {
		return nil
	}
	reader := bufio.NewReader(in)
	chosen := items[0]
	if len(items) > 1 {
		titles := make([]string, len(items))
		for i, it := range items {
			titles[i] = it.Project.Title
		}
		n := choose(reader, out, fmt.Sprintf("Which project should #%d move in?", issue.Number), titles)
		if n == 0 {
			return nil
		}
		chosen = items[n-1]
	}
	title := chosen.Project.Title
	if chosen.Project.Field.ID == "" {
		return fmt.Errorf("%s has no Status field", title)
	}
	if strings.EqualFold(chosen.Status.Name, inProgress) {
		return nil
	}
	options := chosen.Project.Field.Options
	var picked *option
	for i := range options {
		if strings.EqualFold(options[i].Name, inProgress) {
			picked = &options[i]
			break
		}
	}
	if picked == nil {
		names := make([]string, len(options))
		for i, o := range options {
			names[i] = o.Name
		}
		n := choose(reader, out, fmt.Sprintf("%s has no %s status. Which status should #%d move to?", title,
			inProgress, issue.Number), names)
		if n == 0 {
			return nil
		}
		picked = &options[n-1]
	}
	var moved any
	if err := client.JSON(&moved, "api", "graphql", "--hostname", host, "-f", "query="+MoveMutation, "-f",
		"project="+chosen.Project.ID, "-f", "item="+chosen.ID, "-f", "field="+chosen.Project.Field.ID, "-f",
		"option="+picked.ID); err != nil {
		return err
	}
	_, _ = fmt.Fprintf(out, "Moved #%d to %s in %s\n", issue.Number, picked.Name, title)
	return nil
}

// choose asks question with names as a numbered list and returns the chosen number, or 0 for do not move.
func choose(reader *bufio.Reader, out io.Writer, question string, names []string) int {
	for {
		_, _ = fmt.Fprint(out, question+"\n")
		for i, name := range names {
			_, _ = fmt.Fprintf(out, "  %d) %s\n", i+1, name)
		}
		_, _ = fmt.Fprint(out, "  0) Do not move\nChoice: ")
		line, err := reader.ReadString('\n')
		if n, convErr := strconv.Atoi(strings.Trim(line, rubyWhitespace)); convErr == nil && n >= 0 && n <= len(names) {
			return n
		}
		if err != nil {
			return 0
		}
	}
}
