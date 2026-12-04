package plan

import (
	"errors"
	"fmt"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// name matches any numbered plan folder file: its kind, number and letters.
var name = regexp.MustCompile(`\A([A-Z]+)-(\d+)(?:-([a-z]+))?\.md\z`)

// Latest returns path itself when it is not a folder. Otherwise it returns the folder's file whose name matches
// accepted with the highest number, then the last letters. kinds names the accepted files in errors, for
// example "PLAN-<N>.md".
func Latest(path string, accepted *regexp.Regexp, kinds string) (string, error) {
	info, err := os.Stat(path)
	if err != nil || !info.IsDir() {
		return path, nil
	}
	entries, err := os.ReadDir(path)
	if err != nil {
		return "", err
	}
	var names []string
	for _, entry := range entries {
		if isFile(Join(path, entry.Name())) && accepted.MatchString(entry.Name()) {
			names = append(names, entry.Name())
		}
	}
	if len(names) == 0 {
		return "", fmt.Errorf("%s has no %s file", path, kinds)
	}
	latest := latestPerKind(names)
	if len(latest) > 1 {
		slices.Sort(latest)
		return "", errors.New(path + " has more than one latest file: " + strings.Join(latest, ", ") +
			"; give the file instead")
	}
	return Join(path, latest[0]), nil
}

type parsed struct {
	name, kind, letters string
	number              int
}

// latestPerKind returns the last name of each kind among those with the highest number.
func latestPerKind(names []string) []string {
	var all []parsed
	highest := -1
	for _, n := range names {
		match := name.FindStringSubmatch(n)
		if match == nil {
			continue
		}
		number, _ := strconv.Atoi(match[2])
		all = append(all, parsed{name: n, kind: match[1], number: number, letters: match[3]})
		highest = max(highest, number)
	}
	var kinds []string
	last := map[string]parsed{}
	for _, p := range all {
		if p.number != highest {
			continue
		}
		current, ok := last[p.kind]
		if !ok {
			kinds = append(kinds, p.kind)
			last[p.kind] = p
			continue
		}
		if lettersAfter(p.letters, current.letters) {
			last[p.kind] = p
		}
	}
	latest := make([]string, 0, len(kinds))
	for _, kind := range kinds {
		latest = append(latest, last[kind].name)
	}
	return latest
}

// lettersAfter reports whether a sorts after b: the base name first, then by letter length, then
// alphabetically.
func lettersAfter(a, b string) bool {
	if len(a) != len(b) {
		return len(a) > len(b)
	}
	return a > b
}
