package cli_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/arran4/lookup/internal/cli"
)

const (
	jsonataPriceStreamFixture = "{\"price\":12,\"qty\":3}\n{\"price\":5,\"qty\":4}\n"
	jsonataOrderFixture       = `{"price":10,"qty":2}`
	jsonataYAMLItemsFixture   = "items:\n  - name: Ada\n  - name: Grace\n"
)

func TestRunJSONata(t *testing.T) {
	cases := []struct {
		name  string
		input string
		opts  cli.JSONataOptions
		want  string
	}{
		{
			name:  "streamed arithmetic and useNumber",
			input: jsonataPriceStreamFixture,
			opts:  cli.JSONataOptions{Args: []string{"price * qty"}},
			want:  "36\n20\n",
		},
		{
			name:  "large integer precision preserved",
			input: `{"id":9007199254740993}`,
			opts:  cli.JSONataOptions{Args: []string{"id"}},
			want:  "9007199254740993\n",
		},
		{
			name:  "undefined omitted vs explicit null preserved",
			input: `{"a":null}`,
			opts:  cli.JSONataOptions{Expressions: []string{"missing", "a"}},
			want:  "null\n",
		},
		{
			name:  "undefined rendered as null when configured",
			input: `{"a":1}`,
			opts:  cli.JSONataOptions{UndefinedMode: "null", Expressions: []string{"missing", "a"}},
			want:  "null\n1\n",
		},
		{
			name:  "bindings string and json",
			input: jsonataOrderFixture,
			opts: cli.JSONataOptions{
				BindStrings: []string{"label=book", "$currency=AUD"},
				BindJSON:    []string{"tax=1.5"},
				Args:        []string{`{"label": $label, "currency": $currency, "total": price * qty + $tax}`},
			},
			want: "{\"currency\":\"AUD\",\"label\":\"book\",\"total\":21.5}\n",
		},
		{
			name:  "null input mode",
			input: "",
			opts: cli.JSONataOptions{
				NullInput:   true,
				BindStrings: []string{"name=Ada"},
				Args:        []string{`"Hello, " & $name`},
			},
			want: "\"Hello, Ada\"\n",
		},
		{
			name:  "slurp mode",
			input: "{\"price\":2}\n{\"price\":3}\n{\"price\":5}\n",
			opts:  cli.JSONataOptions{Slurp: true, Expressions: []string{"$count(price)", "$sum($.(price * 1))"}},
			want:  "3\n10\n",
		},
		{
			name:  "yaml input and raw output",
			input: jsonataYAMLItemsFixture,
			opts:  cli.JSONataOptions{InputFormat: "yaml", OutputFormat: "raw", Args: []string{"items[-1].name"}},
			want:  "Grace\n",
		},
		{
			name:  "yaml output normalizes json number",
			input: `{"n":42}`,
			opts:  cli.JSONataOptions{OutputFormat: "yaml", Args: []string{"n"}},
			want:  "42\n",
		},
		{
			name:  "pretty output and nul delimiter",
			input: `{"a":1,"b":2}`,
			opts:  cli.JSONataOptions{OutputFormat: "pretty", NullDelim: true, Expressions: []string{`{"a":a}`, `b`}},
			want:  "{\n  \"a\": 1\n}\x002\n",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var out bytes.Buffer
			if err := cli.RunJSONata(strings.NewReader(tc.input), &out, tc.opts); err != nil {
				t.Fatalf("RunJSONata failed: %v", err)
			}
			if got := out.String(); got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestRunJSONataErrors(t *testing.T) {
	cases := []struct {
		name    string
		input   string
		opts    cli.JSONataOptions
		wantErr string
	}{
		{
			name:    "missing expression",
			input:   "{}",
			opts:    cli.JSONataOptions{},
			wantErr: "provide a JSONata expression",
		},
		{
			name:    "parse error",
			input:   "{}",
			opts:    cli.JSONataOptions{Args: []string{"missing["}},
			wantErr: "parse",
		},
		{
			name:    "decode error",
			input:   "{",
			opts:    cli.JSONataOptions{Args: []string{"missing"}},
			wantErr: "decode json input",
		},
		{
			name:    "evaluation error",
			input:   "{}",
			opts:    cli.JSONataOptions{Args: []string{"1/0"}},
			wantErr: "evaluate",
		},
		{
			name:    "undefined error mode",
			input:   "{}",
			opts:    cli.JSONataOptions{UndefinedMode: "error", Args: []string{"missing"}},
			wantErr: "undefined",
		},
		{
			name:    "missing expression file",
			input:   "{}",
			opts:    cli.JSONataOptions{ExprFiles: []string{"/nonexistent/query.jsonata"}},
			wantErr: "read expression file",
		},
		{
			name:    "missing bindings file",
			input:   "{}",
			opts:    cli.JSONataOptions{BindingsFile: "/nonexistent/bindings.json", Args: []string{"$"}},
			wantErr: "open bindings",
		},
		{
			name:    "invalid bind flag",
			input:   "{}",
			opts:    cli.JSONataOptions{BindStrings: []string{"missing_equals"}, Args: []string{"$"}},
			wantErr: "expected name=value",
		},
		{
			name:    "invalid bind-json flag",
			input:   "{}",
			opts:    cli.JSONataOptions{BindJSON: []string{"x={bad"}, Args: []string{"$"}},
			wantErr: "invalid --bind-json",
		},
		{
			name:    "null input with slurp",
			input:   "{}",
			opts:    cli.JSONataOptions{NullInput: true, Slurp: true, Args: []string{"$"}},
			wantErr: "cannot be used together",
		},
		{
			name:    "null input with file",
			input:   "{}",
			opts:    cli.JSONataOptions{NullInput: true, Files: []string{"-"}, Args: []string{"$"}},
			wantErr: "cannot be combined with --file",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var out bytes.Buffer
			err := cli.RunJSONata(strings.NewReader(tc.input), &out, tc.opts)
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("got err=%v, want substring %q", err, tc.wantErr)
			}
		})
	}
}
