// Package stats reads a claude session's usage from its transcript and renders it as a markdown table.
package stats

import (
	"crypto/rand"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Usage is a session's totals from the transcript's cost-state line.
type Usage struct {
	Models                                                       []string
	InputTokens, OutputTokens, CacheReadTokens, CacheWriteTokens int64
	CostUSD                                                      float64
}

// NewSessionID returns a random version 4 UUID.
func NewSessionID() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	b[6] = b[6]&0x0f | 0x40
	b[8] = b[8]&0x3f | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:]), nil
}

// Find reads the usage from the last cost-state line of the session's transcript under home. It returns false
// when there is no transcript or no cost-state line.
func Find(home, sessionID string) (Usage, bool) {
	matches, err := filepath.Glob(filepath.Join(home, ".claude", "projects", "*", sessionID+".jsonl"))
	if err != nil || len(matches) == 0 {
		return Usage{}, false
	}
	content, err := os.ReadFile(matches[0])
	if err != nil {
		return Usage{}, false
	}
	type modelUsage struct {
		InputTokens              int64 `json:"inputTokens"`
		OutputTokens             int64 `json:"outputTokens"`
		CacheReadInputTokens     int64 `json:"cacheReadInputTokens"`
		CacheCreationInputTokens int64 `json:"cacheCreationInputTokens"`
	}
	type line struct {
		Type         string                `json:"type"`
		TotalCostUSD float64               `json:"totalCostUSD"`
		ModelUsage   map[string]modelUsage `json:"modelUsage"`
	}
	var last *line
	for _, text := range strings.Split(string(content), "\n") {
		if text == "" {
			continue
		}
		var l line
		if json.Unmarshal([]byte(text), &l) != nil {
			continue
		}
		if l.Type == "cost-state" {
			last = &l
		}
	}
	if last == nil {
		return Usage{}, false
	}
	usage := Usage{CostUSD: last.TotalCostUSD}
	for model, u := range last.ModelUsage {
		usage.Models = append(usage.Models, model)
		usage.InputTokens += u.InputTokens
		usage.OutputTokens += u.OutputTokens
		usage.CacheReadTokens += u.CacheReadInputTokens
		usage.CacheWriteTokens += u.CacheCreationInputTokens
	}
	sort.Strings(usage.Models)
	return usage, true
}

// Table renders the session's times, usage and exit code as a markdown table. Model, tokens and cost are
// unknown when found is false.
func Table(started, finished time.Time, usage Usage, found bool, exitCode int) string {
	elapsed := int64(finished.Sub(started).Truncate(time.Second) / time.Second)
	model, input, output, cacheRead, cacheWrite, cost := "unknown", "unknown", "unknown", "unknown", "unknown",
		"unknown"
	if found {
		model = strings.Join(usage.Models, ", ")
		input = commas(usage.InputTokens)
		output = commas(usage.OutputTokens)
		cacheRead = commas(usage.CacheReadTokens)
		cacheWrite = commas(usage.CacheWriteTokens)
		cost = fmt.Sprintf("$%.2f", usage.CostUSD)
	}
	rows := [][2]string{
		{"Started", started.UTC().Format(time.RFC3339)},
		{"Finished", finished.UTC().Format(time.RFC3339)},
		{"Elapsed", fmt.Sprintf("%dm %ds", elapsed/60, elapsed%60)},
		{"Model", model},
		{"Input tokens", input},
		{"Output tokens", output},
		{"Cache read tokens", cacheRead},
		{"Cache write tokens", cacheWrite},
		{"Cost", cost},
		{"Exit code", strconv.Itoa(exitCode)},
	}
	var b strings.Builder
	b.WriteString("| Field | Value |\n| --- | --- |\n")
	for _, row := range rows {
		b.WriteString("| " + row[0] + " | " + row[1] + " |\n")
	}
	return b.String()
}

// commas writes n with a comma every three digits.
func commas(n int64) string {
	digits := strconv.FormatInt(n, 10)
	sign := ""
	if strings.HasPrefix(digits, "-") {
		sign, digits = "-", digits[1:]
	}
	var b strings.Builder
	for i, d := range digits {
		if i > 0 && (len(digits)-i)%3 == 0 {
			b.WriteByte(',')
		}
		b.WriteRune(d)
	}
	return sign + b.String()
}
