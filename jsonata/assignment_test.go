package jsonata

import (
	"errors"
	"strings"
	"testing"

	"github.com/arran4/go-evaluator"
	"github.com/arran4/lookup"
)

func TestAssignmentIsolatesConcurrentRuns(t *testing.T) {
	ast, err := Parse(`($x := $x + 1; ($x := missing); $x)`)
	if err != nil {
		t.Fatal(err)
	}
	runner := Compile(ast)
	bindings := &evaluator.Context{Variables: map[string]interface{}{"x": 10}}
	scope := lookup.NewScopeWithContext(nil, lookup.Reflect(map[string]interface{}{}), bindings)
	for range 8 {
		t.Run("evaluate", func(t *testing.T) {
			t.Parallel()
			if got := runner.Run(scope).Raw(); got != float64(11) {
				t.Fatalf("result = %#v, want 11", got)
			}
			if got := bindings.Variables["x"]; got != 10 {
				t.Fatalf("caller binding = %#v, want 10", got)
			}
		})
	}
}

func TestAssignmentUndefinedAndNull(t *testing.T) {
	for _, tc := range []struct {
		name string
		expr string
		want interface{}
	}{
		{"undefined shadows binding", `($v := 7; ($v := missing; $v))`, Undefined{}},
		{"explicit null", `($v := null; $v)`, nil},
		{"right association", `($a := $b := 4; $a + $b)`, float64(8)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ast, err := Parse(tc.expr)
			if err != nil {
				t.Fatal(err)
			}
			scope := lookup.NewScope(nil, lookup.Reflect(map[string]interface{}{}))
			if got := Compile(ast).Run(scope).Raw(); got != tc.want {
				t.Fatalf("result = %#v, want %#v", got, tc.want)
			}
		})
	}
}

func TestAssignmentErrors(t *testing.T) {
	for _, expr := range []string{`field := 1`, `($x) := 1`, `$x[0] := 1`, `$x.field := 1`, `$$ := 1`} {
		if _, err := Parse(expr); err == nil || !strings.Contains(err.Error(), "S0212") {
			t.Errorf("Parse(%q) = %v, want S0212", expr, err)
		}
	}
	ast, err := Parse(`($x := $fail(); $x)`)
	if err != nil {
		t.Fatal(err)
	}
	failure := errors.New("function failed")
	functions := map[string]evaluator.Function{"$fail": failingAssignmentFunction{failure}}
	context := &evaluator.Context{Functions: functions}
	root := lookup.Reflect(nil)
	got := Compile(ast).Run(lookup.NewScopeWithContext(nil, root, context))
	if inv, ok := got.(*lookup.Invalidor); !ok || !errors.Is(inv, failure) {
		t.Fatalf("result = %v, want function error", got)
	}
}

type failingAssignmentFunction struct{ err error }

func (f failingAssignmentFunction) Call(...interface{}) (interface{}, error) { return nil, f.err }
