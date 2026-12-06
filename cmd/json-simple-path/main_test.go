package main

import (
	"bytes"
	"io"
	"strings"
	"testing"

	"github.com/arran4/lookup/internal/cli"
)

const exampleJSON = `{"name":"foo","spec":{"replicas":3},"metadata":{"name":"prod-service"}}`

func TestExamples(t *testing.T) {
	cases := []struct {
		name string
		args []string
		want string
	}{
		{"field", []string{".spec.replicas"}, "3"},
		{"raw", []string{"-raw", ".spec.replicas"}, "3"},
		{"grep", []string{"-grep", "^prod", "-raw", ".metadata.name"}, "prod-service"},
		{"count", []string{"-count", ".metadata.name"}, "1"},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var out bytes.Buffer
			if err := cli.Run("json-simple-path", c.args, strings.NewReader(exampleJSON), &out, io.Discard, "JSON"); err != nil {
				t.Fatal(err)
			}
			if got := strings.TrimSpace(out.String()); got != c.want {
				t.Errorf("want %q, got %q", c.want, got)
			}
		})
	}
}

func TestStrictExamples(t *testing.T) {
	// Should fail with strict mode due to missing path
	var out bytes.Buffer
	err := cli.Run("json-simple-path", []string{"-strict", ".spec.missing"}, strings.NewReader(exampleJSON), &out, io.Discard, "JSON")
	if err == nil {
		t.Fatalf("expected error in strict mode for missing path, got nil")
	}

	// Should fail with strict mode due to syntax error
	err = cli.Run("json-simple-path", []string{"-strict", ".spec[0"}, strings.NewReader(exampleJSON), &out, io.Discard, "JSON")
	if err == nil {
		t.Fatalf("expected error in strict mode for malformed syntax, got nil")
	}
}

func TestStrictMultipleQueries(t *testing.T) {
	const input = `{"A": 1, "B": 2}`

	var out bytes.Buffer
	err := cli.Run("json-simple-path", []string{"-strict", "-e", "A", "-e", "C"}, strings.NewReader(input), &out, io.Discard, "JSON")
	if err == nil {
		t.Fatalf("expected error for missing second query in strict mode")
	}
}

func TestStrictMultipleDocuments(t *testing.T) {
	const input = `{"A": 1}
{"B": 2}`

	var out bytes.Buffer
	err := cli.Run("json-simple-path", []string{"-strict", "A"}, strings.NewReader(input), &out, io.Discard, "JSON")
	if err == nil {
		t.Fatalf("expected error for missing path in second document in strict mode")
	}
}

func TestStrictConflictingFlags(t *testing.T) {
	const input = `{"A": 1}`

	var out bytes.Buffer
	err := cli.Run("json-simple-path", []string{"-strict", "-json", "-yaml", "A"}, strings.NewReader(input), &out, io.Discard, "JSON")
	if err == nil || !strings.Contains(err.Error(), "conflicting output flags") {
		t.Fatalf("expected conflicting flags error, got: %v", err)
	}
}
