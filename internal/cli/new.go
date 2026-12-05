package cli

import (
	"errors"
	"fmt"
	"os"
	"regexp"
	"strings"

	"github.com/pythonandchips/planner/internal/plan"
	"github.com/spf13/cobra"
)

const (
	defaultPlansDir = "docs/plans"
	firstIteration  = "ITERATION-001.md"
)

func newNew(env Env) *cobra.Command {
	var dir string
	cmd := &cobra.Command{
		Use:   "new [--dir <folder>] <given-name>",
		Short: "Create a plan folder with an empty ITERATION-001.md, DECISIONS.md and TABLE-OF-CONTENT.md, and print the ITERATION-001.md path",
		Args:  cobra.ArbitraryArgs,
		RunE: func(_ *cobra.Command, args []string) error {
			if dir == "" || len(args) == 0 || args[0] == "" {
				return UsageError{}
			}
			name := args[0]
			slug := plan.Slug(name)
			if slug == "" {
				return fmt.Errorf("'%s' does not contain any usable characters", name)
			}
			folder := pathnamePlus(dir, env.Now().Format("200601021504")+"-"+slug)
			path := pathnamePlus(env.Root, folder)
			if isDir(path) {
				return errors.New(path + " already exists")
			}
			if err := os.MkdirAll(path, 0o755); err != nil {
				return err
			}
			for _, name := range []string{firstIteration, plan.DecisionsFile, plan.TOCFile} {
				if err := os.WriteFile(pathnamePlus(path, name), nil, 0o644); err != nil {
					return err
				}
			}
			_, err := fmt.Fprintln(env.Stdout, pathnamePlus(folder, firstIteration))
			return err
		},
	}
	cmd.Flags().StringVarP(&dir, "dir", "d", defaultPlansDir,
		"create the plan folder under this folder, relative to the project root")
	return cmd
}

var separators = regexp.MustCompile(`\A/?\z`)

// chopBasename splits path into everything before its basename and the basename, as Ruby's
// Pathname#chop_basename does. ok is false when the basename is empty or "/".
func chopBasename(path string) (prefix, base string, ok bool) {
	base = plan.Base(path)
	if separators.MatchString(base) {
		return "", "", false
	}
	return path[:strings.LastIndex(path, base)], base, true
}

// pathnamePlus joins path2 onto path1 as Ruby's Pathname#+ does: it keeps a leading "./" of path1, skips "."
// components and resolves ".." components of path2 against path1.
func pathnamePlus(path1, path2 string) string {
	prefix2 := path2
	var indexList2 []int
	var basenameList2 []string
	for {
		prefix, base, ok := chopBasename(prefix2)
		if !ok {
			break
		}
		prefix2 = prefix
		indexList2 = append([]int{len(prefix)}, indexList2...)
		basenameList2 = append([]string{base}, basenameList2...)
	}
	if prefix2 != "" {
		return path2
	}
	prefix1 := path1
	for {
		for len(basenameList2) > 0 && basenameList2[0] == "." {
			indexList2 = indexList2[1:]
			basenameList2 = basenameList2[1:]
		}
		prefix, base1, ok := chopBasename(prefix1)
		if !ok {
			break
		}
		prefix1 = prefix
		if base1 == "." {
			continue
		}
		if base1 == ".." || len(basenameList2) == 0 || basenameList2[0] != ".." {
			prefix1 += base1
			break
		}
		indexList2 = indexList2[1:]
		basenameList2 = basenameList2[1:]
	}
	_, _, r1 := chopBasename(prefix1)
	if !r1 && strings.Contains(plan.Base(prefix1), "/") {
		r1 = true
		for len(basenameList2) > 0 && basenameList2[0] == ".." {
			indexList2 = indexList2[1:]
			basenameList2 = basenameList2[1:]
		}
	}
	if len(basenameList2) > 0 {
		suffix2 := path2[indexList2[0]:]
		if r1 {
			return plan.Join(prefix1, suffix2)
		}
		return prefix1 + suffix2
	}
	if r1 {
		return prefix1
	}
	return plan.Dir(prefix1)
}
