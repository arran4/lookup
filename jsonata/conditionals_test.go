package jsonata

import (
	"errors"
	"testing"

	"github.com/arran4/go-evaluator"
	"github.com/arran4/lookup"
)

type conditionalSpy struct {
	calls int
	err   error
}

func (s *conditionalSpy) Call(...interface{}) (interface{}, error) {
	s.calls++
	return nil, s.err
}

func TestConditionalBranches(t *testing.T) {
	failure := errors.New("selected function failed")
	for _, tc := range []struct {
		name  string
		expr  string
		want  interface{}
		calls int
	}{
		{"condition precedence", `1 + 2 = 3 or false ? 4 * 2 : $fail()`, float64(8), 0},
		{"else is nested", `false ? $fail() : true ? "selected" : $fail()`, "selected", 0},
		{"null is false", `null ? $fail() : null`, nil, 0},
		{"missing guarded", `missing ? $fail()`, Undefined{}, 0},
		{"empty object and array", `{} ? $fail() : [false, 0, ""] ? $fail() : true`, true, 0},
		{"constructor and postfix", `($ok ? {"selected": [2, 3]} : $fail()).selected[1]`, float64(3), 0},
		{"assignment precedence", `($v := $ok ? 2 : $fail(); $v + 1)`, float64(3), 0},
		{"selected branch error", `true ? $fail() : 0`, failure, 1},
		{"test error", `$fail() ? $fail() : $fail()`, failure, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ast, err := Parse(tc.expr)
			if err != nil {
				t.Fatal(err)
			}
			spy := &conditionalSpy{err: failure}
			ctx := &evaluator.Context{
				Functions: map[string]evaluator.Function{"$fail": spy},
				Variables: map[string]interface{}{"ok": true},
			}
			got := Compile(ast).Run(lookup.NewScopeWithContext(nil, lookup.Reflect(map[string]interface{}{}), ctx))
			if spy.calls != tc.calls {
				t.Fatalf("calls = %d, want %d", spy.calls, tc.calls)
			}
			if want, ok := tc.want.(error); ok {
				if inv, ok := got.(*lookup.Invalidor); !ok || !errors.Is(inv, want) {
					t.Fatalf("result = %v, want %v", got, want)
				}
			} else if got.Raw() != tc.want {
				t.Fatalf("result = %#v, want %#v", got.Raw(), tc.want)
			}
		})
	}
}
