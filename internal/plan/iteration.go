package plan

import (
	"fmt"
	"os"
	"regexp"
	"strconv"
)

var iterationName = regexp.MustCompile(`\AITERATION-(\d{3})\.md\z`)

// NextIteration is the path of the next ITERATION-<NNN>.md in folder: one past the highest ITERATION-NNN.md
// there, or 001 when there is none. Only regular files named exactly ITERATION-<three digits>.md count.
func NextIteration(folder string) (string, error) {
	entries, err := os.ReadDir(folder)
	if err != nil {
		return "", err
	}
	highest := 0
	for _, entry := range entries {
		if !isFile(Join(folder, entry.Name())) {
			continue
		}
		match := iterationName.FindStringSubmatch(entry.Name())
		if match == nil {
			continue
		}
		number, _ := strconv.Atoi(match[1])
		highest = max(highest, number)
	}
	return Join(folder, fmt.Sprintf("ITERATION-%03d.md", highest+1)), nil
}

func isFile(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.Mode().IsRegular()
}
