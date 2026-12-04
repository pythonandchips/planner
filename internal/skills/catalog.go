// Package skills holds the skills planner ships and installs them into .claude/skills.
package skills

import (
	"embed"
	"fmt"
	"io/fs"
	"path"
	"regexp"
	"sort"

	"gopkg.in/yaml.v3"
)

//go:embed all:catalog
var embedded embed.FS

var frontmatter = regexp.MustCompile(`(?s)\A---\n(.*?)\n---\n`)

// Skill is one skill: a folder holding a SKILL.md.
type Skill struct {
	Slug, Path, Description string
}

// Catalog returns the skills planner ships.
func Catalog() fs.FS {
	sub, err := fs.Sub(embedded, "catalog")
	if err != nil {
		panic(err)
	}
	return sub
}

// All returns the skills in fsys, sorted by slug: each top-level folder holding a SKILL.md. It returns none
// when fsys cannot be read.
func All(fsys fs.FS) ([]Skill, error) {
	entries, err := fs.ReadDir(fsys, ".")
	if err != nil {
		return nil, nil // a missing skills folder has no skills
	}
	var skills []Skill
	for _, entry := range entries {
		file := path.Join(entry.Name(), "SKILL.md")
		info, err := fs.Stat(fsys, file)
		if err != nil || !info.Mode().IsRegular() {
			continue
		}
		data, err := Frontmatter(fsys, file)
		if err != nil {
			return nil, err
		}
		skills = append(skills, Skill{Slug: entry.Name(), Path: entry.Name(), Description: toS(data["description"])})
	}
	sort.Slice(skills, func(i, j int) bool { return skills[i].Slug < skills[j].Slug })
	return skills, nil
}

// Frontmatter returns the YAML frontmatter of the file as a map, or an empty map when it is missing or cannot
// be read safely. As with Ruby's YAML.safe_load, dates and aliases are rejected.
func Frontmatter(fsys fs.FS, file string) (map[string]any, error) {
	content, err := fs.ReadFile(fsys, file)
	if err != nil {
		return nil, err
	}
	match := frontmatter.FindSubmatch(content)
	if match == nil {
		return map[string]any{}, nil
	}
	var node yaml.Node
	if err := yaml.Unmarshal(match[1], &node); err != nil || !safe(&node) {
		return map[string]any{}, nil // unreadable frontmatter has no fields
	}
	var data any
	if err := node.Decode(&data); err != nil {
		return map[string]any{}, nil // unreadable frontmatter has no fields
	}
	result, ok := data.(map[string]any)
	if !ok {
		return map[string]any{}, nil
	}
	return result, nil
}

// safe reports whether node holds only what Ruby's YAML.safe_load accepts: no dates and no aliases.
func safe(node *yaml.Node) bool {
	if node.Kind == yaml.AliasNode || node.ShortTag() == "!!timestamp" {
		return false
	}
	for _, child := range node.Content {
		if !safe(child) {
			return false
		}
	}
	return true
}

// toS formats a frontmatter value as Ruby's to_s would.
func toS(value any) string {
	switch v := value.(type) {
	case nil:
		return ""
	case string:
		return v
	default:
		return fmt.Sprint(v)
	}
}
