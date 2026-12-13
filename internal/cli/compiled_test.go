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

func TestCompiledA4Lookup(t *testing.T) {
	binDir := t.TempDir()
	binName := "a4lookup"
	if runtime.GOOS == "windows" {
		binName += ".exe"
	}
	binPath := filepath.Join(binDir, binName)

	build := exec.CommandContext(t.Context(), "go", "build", "-o", binPath, "./cmd/a4lookup")
	build.Dir = "../.."
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build a4lookup: %v\n%s", err, output)
	}

	t.Run("simple-path json and yaml", func(t *testing.T) {
		jsonFile := writeTempFixture(t, "input.json", `{"name":"a","other":"b","-literal":7}`)
		yamlFile := writeTempFixture(t, "input.yaml", "name: a\nother: b\n-literal: 7\n")

		got := invokeCLI(t, binPath, `{"name":"a"}`, "simple-path", "json", "--strict", "-n", "-r", "-e", "name", "--", "-literal", "-f")
		if got.status != 1 {
			t.Fatalf("expected failure when -f follows -- as positional path, got %#v", got)
		}

		got = invokeCLI(t, binPath, "", "simple-path", "json", "-f", jsonFile, "--strict", "-n", "-r", "--", "name", "-literal")
		want := commandResult{stdout: "0:a\n1:7\n"}
		if got != want {
			t.Fatalf("json file = %#v, want %#v", got, want)
		}

		got = invokeCLI(t, binPath, "name: a\nother: b\n", "simple-path", "yaml", "--json", "-d", ",", "name", "other")
		want = commandResult{stdout: "\"a\",\"b\"\n"}
		if got != want {
			t.Fatalf("yaml stdin = %#v, want %#v", got, want)
		}

		got = invokeCLI(t, binPath, "", "simple-path", "yaml", "-f", yamlFile, "--strict", "missing")
		if got.status != 1 || got.stdout != "" || !strings.Contains(got.stderr, "evaluation error") {
			t.Fatalf("yaml strict error = %#v", got)
		}

		got = invokeCLI(t, binPath, `{"name":"stdin-doc"}`, "simple-path", "json", "-f", jsonFile, "-f", "-", "-r", "name")
		want = commandResult{stdout: "a\nstdin-doc\n"}
		if got != want {
			t.Fatalf("multi-stream file + stdin = %#v, want %#v", got, want)
		}
	})

	t.Run("jsonata files, expr-file, bindings and streams", func(t *testing.T) {
		input := writeTempFixture(t, "input.json", "{\"price\":12,\"quantity\":3}\n")
		bindings := writeTempFixture(t, "bindings.json", `{"label":"inventory"}`)
		exprFile := writeTempFixture(t, "query.jsonata", `{"label": $label, "total": price * quantity}`)

		got := invokeCLI(t, binPath, "", "jsonata", "-f", input, "-b", bindings, "-E", exprFile, "missing", "null")
		want := commandResult{stdout: "{\"label\":\"inventory\",\"total\":36}\nnull\n"}
		if got != want {
			t.Fatalf("jsonata file = %#v, want %#v", got, want)
		}

		got = invokeCLI(t, binPath, "{\"price\":2}\n{\"price\":3}\n", "jsonata", "price")
		want = commandResult{stdout: "2\n3\n"}
		if got != want {
			t.Fatalf("jsonata stream = %#v, want %#v", got, want)
		}

		got = invokeCLI(t, binPath, "", "jsonata", "-n", "--bind", "who=world", `"hello " & $who`)
		want = commandResult{stdout: "\"hello world\"\n"}
		if got != want {
			t.Fatalf("jsonata null-input = %#v, want %#v", got, want)
		}
	})

	t.Run("jsonata errors and exit codes", func(t *testing.T) {
		badBindings := writeTempFixture(t, "bad_bindings.json", "{} {}")
		for _, tc := range []struct {
			input      string
			args       []string
			diagnostic string
		}{
			{"{}", []string{"missing["}, "parse"},
			{"{", []string{"missing"}, "decode json input"},
			{"{}", []string{"1/0"}, "evaluate"},
			{"{}", []string{"-u", "error", "missing"}, "undefined"},
			{"{}", []string{"-b", badBindings, "missing"}, "exactly one JSON object"},
		} {
			got := invokeCLI(t, binPath, tc.input, append([]string{"jsonata"}, tc.args...)...)
			if got.status != 1 || got.stdout != "" || !strings.Contains(got.stderr, tc.diagnostic) {
				t.Errorf("%q = %#v, want status 1 and diagnostic %q", tc.args, got, tc.diagnostic)
			}
		}
	})

	t.Run("help and subcommand routing", func(t *testing.T) {
		for _, args := range [][]string{
			{"--help"},
			{"simple-path", "--help"},
			{"simple-path", "json", "--help"},
			{"simple-path", "yaml", "--help"},
			{"jsonata", "--help"},
			{"dev", "jsonata-import", "--help"},
		} {
			got := invokeCLI(t, binPath, "", args...)
			if got.status != 0 {
				t.Errorf("help %q failed: %#v", args, got)
			}
		}
		got := invokeCLI(t, binPath, "", "unknown-cmd")
		if got.status != 1 || !strings.Contains(got.stderr, "unknown command") {
			t.Errorf("unknown command = %#v", got)
		}
	})
}

func writeTempFixture(t *testing.T, name, contents string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, []byte(contents), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func invokeCLI(t *testing.T, binPath, input string, args ...string) commandResult {
	t.Helper()
	cmd := exec.CommandContext(t.Context(), binPath, args...)
	cmd.Stdin = strings.NewReader(input)
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	status := 0
	if err := cmd.Run(); err != nil {
		exit, ok := err.(*exec.ExitError)
		if !ok {
			t.Fatalf("run %s: %v", binPath, err)
		}
		status = exit.ExitCode()
	}
	return commandResult{stdout.String(), stderr.String(), status}
}
