package main

import (
	"bytes"
	"io"
	"strings"
	"testing"

	"github.com/arran4/lookup/internal/cli"
)

const exampleYAML = `name: foo
spec:
  replicas: 3
metadata:
  name: prod-service`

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
			if err := cli.Run("yaml-simple-path", c.args, strings.NewReader(exampleYAML), &out, io.Discard, "YAML"); err != nil {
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
	err := cli.Run("yaml-simple-path", []string{"-strict", ".spec.missing"}, strings.NewReader(exampleYAML), &out, io.Discard, "YAML")
	if err == nil {
		t.Fatalf("expected error in strict mode for missing path, got nil")
	}

	// Should fail with strict mode due to syntax error
	err = cli.Run("yaml-simple-path", []string{"-strict", ".spec[0"}, strings.NewReader(exampleYAML), &out, io.Discard, "YAML")
	if err == nil {
		t.Fatalf("expected error in strict mode for malformed syntax, got nil")
	}
}
