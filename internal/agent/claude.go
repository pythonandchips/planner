package agent

// The models and tools claude is run with.
const (
	PlanModel             = "opus"
	DefaultRunModel       = "sonnet"
	DefaultReviewModel    = "opus"
	ReviewTools           = "Read,Grep,Glob,Write"
	DefaultExploreModel   = "opus"
	ExploreTools          = "Read,Grep,Glob,Write,WebFetch"
	ExploreDeepTools      = "Read,Grep,Glob,Write,Edit,WebFetch,WebSearch,Bash,Agent,Skill"
	DefaultSummariseModel = "opus"
	SummariseTools        = "Read,Grep,Glob,Write,Bash,WebFetch,Skill"
	DefaultTOCModel       = "haiku"
	TOCTools              = "Read,Grep,Glob,Write"
)

// RunTools are the tools a run needs.
var RunTools = []string{"Bash", "Read", "Edit", "Write", "Glob", "Grep", "Skill"}

// installCommands always ask for permission in a deep explore.
var installCommands = []string{"bundle install", "bundle add", "gem install", "npm install", "yarn add",
	"pip install"}

// Claude wraps the claude CLI. Exec runs it and returns its exit code.
type Claude struct {
	Exec func(name string, args []string) (int, error)
}

// New returns a Claude that runs claude as a child process.
func New() Claude { return Claude{Exec: Exec} }

// Plan hands the plan prompt to claude.
func (c Claude) Plan(prompt, sessionID string) (int, error) {
	return c.Exec("claude", []string{"--model", PlanModel, "--session-id", sessionID, prompt})
}

// Run hands the run prompt to claude with model.
func (c Claude) Run(prompt, model, sessionID string) (int, error) {
	return c.Exec("claude", []string{"--model", model, "--session-id", sessionID, prompt})
}

// Review hands the review prompt to claude with read-only tools and only the report, source and table of
// contents writable.
func (c Claude) Review(prompt, model, reportFile, sourceFile, tocFile, sessionID string) (int, error) {
	return c.Exec("claude", []string{"--model", model, "--session-id", sessionID, "--tools=" + ReviewTools,
		"--allowedTools=Edit(" + reportFile + "),Edit(" + sourceFile + "),Edit(" + tocFile + ")", prompt})
}

// Explore hands the explore prompt to claude with read-only tools plus WebFetch, and the findings file and
// table of contents writable.
func (c Claude) Explore(prompt, model, findingsFile, tocFile, sessionID string) (int, error) {
	return c.Exec("claude", []string{"--model", model, "--session-id", sessionID, "--tools=" + ExploreTools,
		"--allowedTools=Edit(" + findingsFile + "),Edit(" + tocFile + "),WebFetch", prompt})
}

// ExploreDeep hands the deep explore prompt to claude with web search, a shell, spike subagents and the push
// of the branches starting with branchPrefix allowed.
func (c Claude) ExploreDeep(prompt, model, findingsFile, tocFile, branchPrefix, sessionID string) (int, error) {
	push := "git push -u origin " + branchPrefix + "-*"
	return c.Exec("claude", []string{"--model", model, "--session-id", sessionID, "--tools=" + ExploreDeepTools,
		"--allowedTools=Edit(" + findingsFile + "),Edit(" + tocFile + "),WebFetch,WebSearch,Bash(" + push + ")",
		"--disallowedTools=mcp__*", "--settings=" + generate(settings(push)),
		"--agents=" + generate(agents()), prompt})
}

// Summarise hands the summarise prompt to claude with only the summary paths and table of contents
// writable.
func (c Claude) Summarise(prompt, model, summaryBase, tocFile, sessionID string) (int, error) {
	return c.Exec("claude", []string{"--model", model, "--session-id", sessionID, "--tools=" + SummariseTools,
		"--allowedTools=Edit(" + summaryBase + ".*),Edit(" + summaryBase + "/**),Edit(" + tocFile + ")", prompt})
}

// TOC hands the toc prompt to claude headless with only the table of contents writable.
func (c Claude) TOC(prompt, model, tocFile, sessionID string) (int, error) {
	return c.Exec("claude", []string{"-p", "--model", model, "--session-id", sessionID, "--tools=" + TOCTools,
		"--allowedTools=Edit(" + tocFile + ")", prompt})
}

// RunTools returns the tools a run needs.
func (Claude) RunTools() []string { return RunTools }

// DefaultRunModel returns the model a run uses by default.
func (Claude) DefaultRunModel() string { return DefaultRunModel }

// DefaultReviewModel returns the model a review uses by default.
func (Claude) DefaultReviewModel() string { return DefaultReviewModel }

// DefaultExploreModel returns the model an explore uses by default.
func (Claude) DefaultExploreModel() string { return DefaultExploreModel }

// DefaultSummariseModel returns the model a summarise uses by default.
func (Claude) DefaultSummariseModel() string { return DefaultSummariseModel }

// DefaultTOCModel returns the model a toc uses by default.
func (Claude) DefaultTOCModel() string { return DefaultTOCModel }
