package skills

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
)

// Installer copies skills from Source into Dest, shown to the user as Shown, asking on Stdin before it
// replaces a changed skill.
type Installer struct {
	Source fs.FS
	Dest   string
	Shown  string
	Stdin  io.Reader
	Stdout io.Writer
}

// Destination returns the folder to install into and how to show it: $HOME/.claude/skills for global,
// otherwise <root>/.claude/skills.
func Destination(root, home string, global bool) (dest, shown string) {
	if global {
		return filepath.Join(home, ".claude", "skills"), "~/.claude/skills"
	}
	return filepath.Join(root, ".claude", "skills"), ".claude/skills"
}

// Install installs the skills named in only, or every skill when only is nil.
func (in Installer) Install(only []string) error {
	all, err := All(in.Source)
	if err != nil {
		return err
	}
	if len(all) == 0 {
		_, err := fmt.Fprintln(in.Stdout, "No skills available.")
		return err
	}
	chosen, err := choose(all, only)
	if err != nil {
		return err
	}
	return in.install(chosen)
}

func choose(all []Skill, only []string) ([]Skill, error) {
	if only == nil {
		return all, nil
	}
	var unknown []string
	for _, slug := range only {
		if !slices.ContainsFunc(all, func(s Skill) bool { return s.Slug == slug }) {
			unknown = append(unknown, slug)
		}
	}
	if len(unknown) > 0 {
		return nil, errors.New("Unknown skill: " + strings.Join(unknown, ", "))
	}
	var chosen []Skill
	for _, skill := range all {
		if slices.Contains(only, skill.Slug) {
			chosen = append(chosen, skill)
		}
	}
	return chosen, nil
}

func (in Installer) install(chosen []Skill) error {
	unchanged := map[string]bool{}
	var conflicts []Skill
	for _, skill := range chosen {
		target := filepath.Join(in.Dest, skill.Slug)
		same, err := in.identical(skill.Path, target)
		if err != nil {
			return err
		}
		if same {
			unchanged[skill.Slug] = true
			continue
		}
		if _, err := os.Stat(target); err == nil {
			conflicts = append(conflicts, skill)
		}
	}
	if err := in.confirm(conflicts); err != nil {
		return err
	}
	if err := os.MkdirAll(in.Dest, 0o755); err != nil {
		return err
	}
	for _, skill := range chosen {
		if err := in.copy(skill, unchanged[skill.Slug]); err != nil {
			return err
		}
	}
	return nil
}

func (in Installer) confirm(conflicts []Skill) error {
	if len(conflicts) == 0 {
		return nil
	}
	var text strings.Builder
	fmt.Fprintf(&text, "These skills already exist in %s and will be replaced:\n", in.Shown)
	for _, skill := range conflicts {
		fmt.Fprintf(&text, "  %s\n", skill.Slug)
	}
	text.WriteString("Overwrite? [y/N] ")
	if _, err := io.WriteString(in.Stdout, text.String()); err != nil {
		return err
	}
	answer, _ := bufio.NewReader(in.Stdin).ReadString('\n')
	answer = strings.ToLower(strings.Trim(answer, " \t\n\v\f\r\x00"))
	if answer != "y" && answer != "yes" {
		return errors.New("Install cancelled")
	}
	return nil
}

func (in Installer) copy(skill Skill, unchanged bool) error {
	if unchanged {
		_, err := fmt.Fprintf(in.Stdout, "unchanged %s\n", skill.Slug)
		return err
	}
	target := filepath.Join(in.Dest, skill.Slug)
	if err := os.RemoveAll(target); err != nil {
		return err
	}
	err := fs.WalkDir(in.Source, skill.Path, func(name string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel := strings.TrimPrefix(strings.TrimPrefix(name, skill.Path), "/")
		dest := filepath.Join(target, filepath.FromSlash(rel))
		if entry.IsDir() {
			return os.MkdirAll(dest, 0o755)
		}
		content, err := fs.ReadFile(in.Source, name)
		if err != nil {
			return err
		}
		return os.WriteFile(dest, content, 0o644)
	})
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(in.Stdout, "installed %s -> %s/%s\n", skill.Slug, in.Shown, skill.Slug)
	return err
}

// identical reports whether target is a folder with the same sorted list of relative files as the skill at
// source in Source, and the same bytes in every file.
func (in Installer) identical(source, target string) (bool, error) {
	info, err := os.Stat(target)
	if err != nil || !info.IsDir() {
		return false, nil
	}
	sourceFiles, err := sourceFiles(in.Source, source)
	if err != nil {
		return false, err
	}
	targetFiles, err := targetFiles(target)
	if err != nil {
		return false, err
	}
	if !slices.Equal(sourceFiles, targetFiles) {
		return false, nil
	}
	for _, file := range sourceFiles {
		want, err := fs.ReadFile(in.Source, path.Join(source, file))
		if err != nil {
			return false, err
		}
		got, err := os.ReadFile(filepath.Join(target, filepath.FromSlash(file)))
		if err != nil || !bytes.Equal(want, got) {
			return false, nil
		}
	}
	return true, nil
}

func sourceFiles(fsys fs.FS, root string) ([]string, error) {
	var files []string
	err := fs.WalkDir(fsys, root, func(name string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !entry.IsDir() {
			files = append(files, strings.TrimPrefix(name, root+"/"))
		}
		return nil
	})
	slices.Sort(files)
	return files, err
}

func targetFiles(root string) ([]string, error) {
	var files []string
	err := filepath.WalkDir(root, func(name string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			return nil
		}
		info, err := os.Stat(name)
		if err == nil && info.IsDir() {
			return nil
		}
		rel, err := filepath.Rel(root, name)
		if err != nil {
			return err
		}
		files = append(files, filepath.ToSlash(rel))
		return nil
	})
	slices.Sort(files)
	return files, err
}
