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
			if err := cli.Run("json-simpe-path", c.args, strings.NewReader(exampleJSON), &out, io.Discard, "JSON"); err != nil {
				t.Fatal(err)
			}
			if got := strings.TrimSpace(out.String()); got != c.want {
				t.Errorf("want %q, got %q", c.want, got)
			}
		})
	}
}
