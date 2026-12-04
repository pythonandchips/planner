package cli

// UsageError is bad command-line usage. Execute prints Usage, or the root USAGE when it is empty, to stderr.
type UsageError struct {
	Usage string
}

func (UsageError) Error() string { return "bad usage" }

// ExitError is the non-zero exit code of the agent. Execute returns Code and prints nothing.
type ExitError struct {
	Code int
}

func (e ExitError) Error() string { return "exit status " + itoa(e.Code) }
