package jsonata

import (
	"errors"
	"reflect"
	"testing"

	"github.com/arran4/go-evaluator"
	"github.com/arran4/lookup"
)

func TestContextInNestedMapping(t *testing.T) {
	root := lookup.Reflect(map[string]interface{}{
		"prefix": "root",
		"rows": []interface{}{
			map[string]interface{}{"name": "keep", "values": []int{1, 2, 3}},
			map[string]interface{}{"name": "skip", "values": []int{4, 5}},
		},
	})
	caller := lookup.Reflect(map[string]interface{}{"prefix": "caller"})
	bindings := &evaluator.Context{Variables: map[string]interface{}{"separator": ":"}}
	scope := lookup.NewScopeWithContext(caller, root, bindings)
	ast, err := Parse(`rows[name="keep"].($row := $.name; values.($$.prefix & $separator & $row & $separator & $))`)
	if err != nil {
		t.Fatal(err)
	}
	want := []interface{}{"root:keep:1", "root:keep:2", "root:keep:3"}
	if got := Compile(ast).Run(scope).Raw(); !reflect.DeepEqual(got, want) {
		t.Fatalf("result = %#v, want %#v", got, want)
	}
	if scope.Parent.Current != caller || len(bindings.Variables) != 1 {
		t.Fatal("evaluation changed caller scope or bindings")
	}
}

func TestContextPreservesMissingAndErrors(t *testing.T) {
	failure := errors.New("projection failed")
	ctx := &evaluator.Context{Functions: map[string]evaluator.Function{"$fail": failingAssignmentFunction{failure}}}
	root := lookup.Reflect(map[string]interface{}{
		"rows": []interface{}{map[string]interface{}{"value": 1, "$": "literal"}},
	})
	for _, tc := range []struct {
		expr string
		want interface{}
	}{
		{`rows.($.missing)`, Undefined{}},
		{`rows."$"`, "literal"},
		{`rows.($fail())`, failure},
	} {
		ast, err := Parse(tc.expr)
		if err != nil {
			t.Fatal(err)
		}
		got := Compile(ast).Run(lookup.NewScopeWithContext(nil, root, ctx))
		if want, ok := tc.want.(error); ok {
			if inv, ok := got.(*lookup.Invalidor); !ok || !errors.Is(inv, want) {
				t.Errorf("%s = %v, want %v", tc.expr, got, want)
			}
		} else if got.Raw() != tc.want {
			t.Errorf("%s = %#v, want %#v", tc.expr, got.Raw(), tc.want)
		}
	}
}
