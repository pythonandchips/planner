package plan

// DecisionsFile lists the decisions in force in a plan folder and the ones a later plan replaced.
const DecisionsFile = "DECISIONS.md"

// DecisionsPath is the decisions file in folder.
func DecisionsPath(folder string) string { return Join(folder, DecisionsFile) }
