package plan

// TOCFile is the table of contents a plan folder can have.
const TOCFile = "TABLE-OF-CONTENT.md"

// TOCPath is the table of contents file in folder.
func TOCPath(folder string) string { return Join(folder, TOCFile) }
