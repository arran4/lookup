package cli_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/arran4/lookup/internal/cli"
)

const (
	simplePathJSONFixture         = `{"name":"foo","spec":{"replicas":3},"metadata":{"name":"prod-service"}}`
	simplePathMultiDocJSONFixture = "{\"A\":1,\"B\":2}\n{\"A\":3}\n"
	simplePathYAMLFixture         = "name: foo\nspec:\n  replicas: 3\nmetadata:\n  name: prod-service\n"
	simplePathMultiDocYAMLFixture = "---\nname: alpha\nreplicas: 1\n---\nother: beta\n"
)

func TestRunSimplePath(t *testing.T) {
	cases := []struct {
		name  string
		input string
		opts  cli.SimplePathOptions
		want  string
	}{
		{
			name:  "json field",
			input: simplePathJSONFixture,
			opts:  cli.SimplePathOptions{InputFormat: "json", Paths: []string{".spec.replicas"}},
			want:  "3\n",
		},
		{
			name:  "json raw",
			input: simplePathJSONFixture,
			opts:  cli.SimplePathOptions{InputFormat: "json", RawOut: true, Paths: []string{".metadata.name"}},
			want:  "prod-service\n",
		},
		{
			name:  "json grep and count",
			input: simplePathJSONFixture,
			opts:  cli.SimplePathOptions{InputFormat: "json", Grep: "^prod", CountOnly: true, Paths: []string{".metadata.name", ".name"}},
			want:  "1\n",
		},
		{
			name:  "json invert grep numbered with custom delimiter",
			input: simplePathJSONFixture,
			opts:  cli.SimplePathOptions{InputFormat: "json", Grep: "^prod", Invert: true, Number: true, Delimiter: ",", RawOut: true, Seen: map[string]bool{"delimiter": true}, Expressions: []string{".metadata.name"}, Paths: []string{".name"}},
			want:  "0:foo\n",
		},
		{
			name:  "json explicit empty delimiter",
			input: simplePathJSONFixture,
			opts:  cli.SimplePathOptions{InputFormat: "json", Delimiter: "", RawOut: true, Seen: map[string]bool{"delimiter": true}, Expressions: []string{".name"}, Paths: []string{".spec.replicas"}},
			want:  "foo3\n",
		},
		{
			name:  "json to yaml output",
			input: simplePathJSONFixture,
			opts:  cli.SimplePathOptions{InputFormat: "json", YAMLOut: true, Paths: []string{".spec.replicas"}},
			want:  "3\n",
		},
		{
			name:  "json non-strict skips missing path across multiple documents",
			input: simplePathMultiDocJSONFixture,
			opts:  cli.SimplePathOptions{InputFormat: "json", Paths: []string{"B"}},
			want:  "2\n",
		},
		{
			name:  "yaml field",
			input: simplePathYAMLFixture,
			opts:  cli.SimplePathOptions{InputFormat: "yaml", Paths: []string{".spec.replicas"}},
			want:  "3\n",
		},
		{
			name:  "yaml to json output",
			input: simplePathYAMLFixture,
			opts:  cli.SimplePathOptions{InputFormat: "yaml", JSONOut: true, Paths: []string{".metadata.name"}},
			want:  "\"prod-service\"\n",
		},
		{
			name:  "yaml non-strict skips missing document field",
			input: simplePathMultiDocYAMLFixture,
			opts:  cli.SimplePathOptions{InputFormat: "yaml", RawOut: true, Paths: []string{"name"}},
			want:  "alpha\n",
		},
		{
			name:  "null delimiter across multiple queries",
			input: simplePathJSONFixture,
			opts:  cli.SimplePathOptions{InputFormat: "json", NullDelim: true, RawOut: true, Expressions: []string{".name"}, Paths: []string{".metadata.name"}},
			want:  "foo\x00prod-service\n",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var out bytes.Buffer
			if err := cli.RunSimplePath(strings.NewReader(tc.input), &out, tc.opts); err != nil {
				t.Fatalf("RunSimplePath failed: %v", err)
			}
			if got := out.String(); got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestRunSimplePathErrors(t *testing.T) {
	cases := []struct {
		name    string
		input   string
		opts    cli.SimplePathOptions
		wantErr string
	}{
		{
			name:    "no query",
			input:   simplePathJSONFixture,
			opts:    cli.SimplePathOptions{InputFormat: "json"},
			wantErr: "no query provided",
		},
		{
			name:    "strict missing path",
			input:   simplePathJSONFixture,
			opts:    cli.SimplePathOptions{InputFormat: "json", Strict: true, Paths: []string{".spec.missing"}},
			wantErr: "evaluation error",
		},
		{
			name:    "strict invalid syntax",
			input:   simplePathJSONFixture,
			opts:    cli.SimplePathOptions{InputFormat: "json", Strict: true, Paths: []string{".spec[0"}},
			wantErr: "compile",
		},
		{
			name:    "strict missing second query",
			input:   `{"A":1,"B":2}`,
			opts:    cli.SimplePathOptions{InputFormat: "json", Strict: true, Expressions: []string{"A", "C"}},
			wantErr: "evaluation error",
		},
		{
			name:    "strict missing path in second document",
			input:   "{\"A\":1}\n{\"B\":2}\n",
			opts:    cli.SimplePathOptions{InputFormat: "json", Strict: true, Paths: []string{"A"}},
			wantErr: "evaluation error",
		},
		{
			name:    "strict conflicting output flags",
			input:   `{"A":1}`,
			opts:    cli.SimplePathOptions{InputFormat: "json", Strict: true, JSONOut: true, YAMLOut: true, Paths: []string{"A"}},
			wantErr: "conflicting output flags",
		},
		{
			name:    "yaml strict missing path",
			input:   simplePathYAMLFixture,
			opts:    cli.SimplePathOptions{InputFormat: "yaml", Strict: true, Paths: []string{".spec.missing"}},
			wantErr: "evaluation error",
		},
		{
			name:    "yaml strict missing path in second document",
			input:   simplePathMultiDocYAMLFixture,
			opts:    cli.SimplePathOptions{InputFormat: "yaml", Strict: true, Paths: []string{"name"}},
			wantErr: "evaluation error",
		},
		{
			name:    "invalid regex",
			input:   simplePathJSONFixture,
			opts:    cli.SimplePathOptions{InputFormat: "json", Grep: "[", Paths: []string{".name"}},
			wantErr: "invalid regex",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var out bytes.Buffer
			err := cli.RunSimplePath(strings.NewReader(tc.input), &out, tc.opts)
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("got err=%v, want substring %q", err, tc.wantErr)
			}
		})
	}
}
