// Package main is a command `a4lookup` -- Query JSON and YAML with SimplePath or JSONata.
package cli

//go:generate go run github.com/arran4/go-subcommand/cmd/gosubc@v0.0.35 generate --dir ../.. --path internal/cli --man-dir ../../man --force --timestamp=false --project-provenance=false --emit-go-generate=false --prov-version v0.0.35 --replace-template cli-gen

import (
	"fmt"
	"os"

	"github.com/arran4/lookup/cmd"
)

// JSON is a subcommand `a4lookup json` -- Query JSON using SimplePath. Run a4lookup json -h for flags.
//
// Flags:
//
//	args: ... SimplePath flags followed by one or more paths
func JSON(args ...string) error {
	return simplePath("json-simple-path", "JSON", args)
}

// YAML is a subcommand `a4lookup yaml` -- Query YAML using SimplePath. Run a4lookup yaml -h for flags.
//
// Flags:
//
//	args: ... SimplePath flags followed by one or more paths
func YAML(args ...string) error {
	return simplePath("yaml-simple-path", "YAML", args)
}

func simplePath(name, format string, args []string) error {
	if err := Run(name, args, os.Stdin, os.Stdout, os.Stderr, format); err != nil {
		_, _ = fmt.Fprintln(os.Stderr, err)
		return &cmd.ErrExitCode{Code: 1}
	}
	return nil
}

// CompatibilityArgs preserves the tail for the two SimplePath actions. The
// generated router handles command selection. The two compatibility
// commands must receive the original tail, including help, repeated flags
// and any explicit -- delimiter. Their shared legacy parser owns that tail.
func CompatibilityArgs(args []string) []string {
	if len(args) > 0 && (args[0] == "json" || args[0] == "yaml") {
		return append([]string{args[0], "--"}, args[1:]...)
	}
	return args
}
