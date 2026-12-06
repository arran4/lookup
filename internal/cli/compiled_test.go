package cli_test

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

type commandResult struct {
	stdout string
	stderr string
	status int
}

func TestCompiledLookupCommands(t *testing.T) {
	binDir := t.TempDir()
	build := exec.CommandContext(t.Context(), "go", "build", "-o", binDir+string(os.PathSeparator),
		"./cmd/a4lookup", "./cmd/json-simple-path", "./cmd/json-simpe-path",
		"./cmd/yaml-simple-path", "./cmd/yaml-simpe-path")
	build.Dir = "../.."
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build commands: %v\n%s", err, output)
	}

	t.Run("legacy parity", func(t *testing.T) {
		for _, format := range []struct {
			name, input, extension string
		}{
			{"json", `{"name":"a","other":"b","help":42,"-literal":7}`, "json"},
			{"yaml", "name: a\nother: b\nhelp: 42\n-literal: 7\n", "yaml"},
		} {
			file := fixtureFile(t, "input."+format.extension, format.input)
			for _, args := range [][]string{
				{"-strict", "-n", "-raw", "-e", "name", "-e", "other", "help"},
				{"-f", file, "-0", "-json", "name", "other"},
				{"-f", file, "-count", "-grep", "a", "-v", "name", "other"},
				{"-yaml", "-d", ",", "name", "other"},
				{"-h"}, {"--", "-literal"}, {"help"}, {"-strict", "absent"},
				{"-strict", "bad["}, {"-strict", "-raw", "-json", "name"},
				{"-unknown"}, {},
			} {
				got := invoke(t, binDir, "a4lookup", format.input, append([]string{format.name}, args...)...)
				for _, suffix := range []string{"-simple-path", "-simpe-path"} {
					binary := format.name + suffix
					want := invoke(t, binDir, binary, format.input, args...)
					want.stderr = strings.ReplaceAll(want.stderr, binary, format.name+"-simple-path")
					if got != want {
						t.Errorf("%s %q = %#v, want %#v from %s", format.name, args, got, want, binary)
					}
				}
			}
		}
	})

	t.Run("JSONata accepts files, streams and external bindings", func(t *testing.T) {
		input := fixtureFile(t, "input.json", "{\"price\":12,\"quantity\":3}\n")
		bindings := fixtureFile(t, "bindings.json", `{"label":"inventory"}`)
		got := invoke(t, binDir, "a4lookup", "", "jsonata", "-f", input, "-b", bindings,
			"-e", `{"label": $label, "total": price * quantity}`, "missing", "null")
		want := commandResult{stdout: "{\"label\":\"inventory\",\"total\":36}\nnull\n"}
		if got != want {
			t.Fatalf("result = %#v, want %#v", got, want)
		}
		got = invoke(t, binDir, "a4lookup", "{\"price\":2}\n{\"price\":3}\n", "jsonata", "price")
		if got != (commandResult{stdout: "2\n3\n"}) {
			t.Fatalf("stream result = %#v", got)
		}
	})

	t.Run("JSONata failures", func(t *testing.T) {
		badBindings := fixtureFile(t, "bindings.json", "{} {}")
		for _, tc := range []struct {
			input      string
			args       []string
			diagnostic string
		}{
			{"{}", []string{"missing["}, "parse"},
			{"{", []string{"missing"}, "decode JSON input"},
			{"{}", []string{"1/0"}, "evaluate"},
			{"{}", []string{"-b", badBindings, "missing"}, "exactly one JSON object"},
		} {
			got := invoke(t, binDir, "a4lookup", tc.input, append([]string{"jsonata"}, tc.args...)...)
			if got.status != 1 || got.stdout != "" || !strings.Contains(got.stderr, tc.diagnostic) {
				t.Errorf("%q = %#v, want status 1 and diagnostic %q", tc.args, got, tc.diagnostic)
			}
		}
	})
}

func fixtureFile(t *testing.T, name, contents string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, []byte(contents), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func invoke(t *testing.T, binDir, name, input string, args ...string) commandResult {
	t.Helper()
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	cmd := exec.CommandContext(t.Context(), filepath.Join(binDir, name), args...)
	cmd.Stdin = strings.NewReader(input)
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	status := 0
	if err := cmd.Run(); err != nil {
		exit, ok := err.(*exec.ExitError)
		if !ok {
			t.Fatalf("run %s: %v", name, err)
		}
		status = exit.ExitCode()
	}
	return commandResult{stdout.String(), stderr.String(), status}
}
