// Command planner manages a four-step workflow for working with a coding agent.
package main

import (
	"fmt"
	"os"
	"time"

	"github.com/pythonandchips/planner/internal/agent"
	"github.com/pythonandchips/planner/internal/cli"
	"github.com/pythonandchips/planner/internal/gh"
	"github.com/pythonandchips/planner/internal/skills"
)

func main() {
	root, err := os.Getwd()
	if err != nil {
		fmt.Fprintf(os.Stderr, "[planner] %s\n", err)
		os.Exit(1)
	}
	home, err := os.UserHomeDir()
	if err != nil {
		fmt.Fprintf(os.Stderr, "[planner] %s\n", err)
		os.Exit(1)
	}
	env := cli.Env{
		Root:   root,
		Home:   home,
		Stdin:  os.Stdin,
		Stdout: os.Stdout,
		Stderr: os.Stderr,
		Now:    time.Now,
		Agent:  agent.New(),
		Skills: skills.Catalog(),
		GH:     gh.Client{},
	}
	os.Exit(cli.Execute(env, os.Args[1:]))
}
