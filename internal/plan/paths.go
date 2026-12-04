// Package plan holds the domain logic for plan folders: file names, numbering and paths.
package plan

import "strings"

// Join joins dir and name with one "/", as Ruby's File.join does: it removes trailing slashes from dir and
// keeps the rest of the path as typed, unlike filepath.Join, which cleans it.
func Join(dir, name string) string {
	trimmed := strings.TrimRight(dir, "/")
	if trimmed == "" {
		return "/" + strings.TrimLeft(name, "/")
	}
	return trimmed + "/" + strings.TrimLeft(name, "/")
}

// Dir returns everything before the last "/" of path, as Ruby's File.dirname does. It returns "." when path
// has no "/", and keeps the rest of the path as typed.
func Dir(path string) string {
	trimmed := strings.TrimRight(path, "/")
	if trimmed == "" {
		if path == "" {
			return "."
		}
		return "/"
	}
	i := strings.LastIndex(trimmed, "/")
	if i < 0 {
		return "."
	}
	dir := strings.TrimRight(trimmed[:i], "/")
	if dir == "" {
		return "/"
	}
	return dir
}

// Base returns the last element of path, as Ruby's File.basename does.
func Base(path string) string {
	trimmed := strings.TrimRight(path, "/")
	if trimmed == "" {
		if path == "" {
			return ""
		}
		return "/"
	}
	return trimmed[strings.LastIndex(trimmed, "/")+1:]
}

// TrimTrailingSlash removes exactly one trailing "/", as Ruby's chomp('/') does.
func TrimTrailingSlash(path string) string {
	return strings.TrimSuffix(path, "/")
}
