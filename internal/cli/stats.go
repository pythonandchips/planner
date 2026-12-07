package cli

import (
	"fmt"
	"io"
	"os"
	"regexp"
	"strings"

	"github.com/pythonandchips/planner/internal/stats"
)

var statsHeading = regexp.MustCompile(`(?m)^## Stats$`)

// handOffWithStats hands off to the agent under a new session ID and times it. It then appends the session's
// usage to file, under a "## Stats" heading it adds when missing (with status in a table under it when status
// is not ""), or prints the usage to stderr when file is "". It skips a file that does not exist.
func handOffWithStats(env Env, file, status string, start func(sessionID string) (int, error)) error {
	id, err := stats.NewSessionID()
	if err != nil {
		return err
	}
	started := env.Now()
	code, err := start(id)
	finished := env.Now()
	if err != nil {
		return err
	}
	usage, found := stats.Find(env.Home, id)
	if !found {
		_, _ = fmt.Fprintf(env.Stderr, "[planner] no usage found for session %s\n", id)
	}
	table := stats.Table(started, finished, usage, found, code)
	if file == "" {
		_, _ = io.WriteString(env.Stderr, "\n### Usage\n\n"+table)
	} else if isFile(file) {
		if err := appendStats(file, status, table); err != nil {
			return err
		}
	}
	return handOff(code, nil)
}

// appendStats appends the usage table to file, adding the "## Stats" heading and status first when missing.
func appendStats(file, status, table string) error {
	content, err := os.ReadFile(file)
	if err != nil {
		return err
	}
	var text strings.Builder
	if len(content) > 0 && !strings.HasSuffix(string(content), "\n") {
		text.WriteString("\n")
	}
	if !statsHeading.Match(content) {
		text.WriteString("\n---\n\n## Stats\n")
		if status != "" {
			text.WriteString("\n| Field | Value |\n| --- | --- |\n| Status | " + status + " |\n")
		}
	}
	text.WriteString("\n### Usage\n\n" + table)
	f, err := os.OpenFile(file, os.O_APPEND|os.O_WRONLY, 0)
	if err != nil {
		return err
	}
	if _, err := f.WriteString(text.String()); err != nil {
		_ = f.Close()
		return err
	}
	return f.Close()
}
