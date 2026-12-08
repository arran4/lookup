package jsonata

import (
	"errors"
	"reflect"
	"testing"

	"github.com/arran4/go-evaluator"
	"github.com/arran4/lookup"
)

func TestExpressionSelectors(t *testing.T) {
	root := lookup.Reflect(map[string]interface{}{
		"threshold": 2,
		"rows": []map[string]interface{}{
			{"name": "first", "meta": map[string]int{"rank": 2}, "values": []int{3, 4}},
			{"name": "second", "meta": map[string]int{"rank": 4}, "values": []int{5, 6}},
			{"name": "third", "meta": map[string]int{"rank": 0}, "values": []int{7, 8}},
		},
	})
	failure := errors.New("selector failed")
	ctx := &evaluator.Context{
		Functions: map[string]evaluator.Function{"$fail": failingAssignmentFunction{failure}},
		Variables: map[string]interface{}{"offset": 1},
	}
	for _, tc := range []struct {
		expr string
		want interface{}
	}{
		{`rows[meta.rank >= $$.threshold and $.name != "second"].name`, "first"},
		{`rows[1 + $offset].name`, "third"},
		{`rows[-0.5].name`, "third"},
		{`rows[[0, -1, 0]].name`, []interface{}{"first", "third"}},
		{`rows[100000000000000000000]`, Undefined{}},
		{`rows[99]`, Undefined{}},
		{`rows[meta.rank > 0].values[$offset][0]`, []interface{}{4, 6}},
		{`[[1, 2], [3, 4]][true][1][0]`, float64(3)},
		{`[null, false][0]`, nil},
		{`rows[missing]`, Undefined{}},
		{`rows[$fail()]`, failure},
	} {
		t.Run(tc.expr, func(t *testing.T) {
			ast, err := Parse(tc.expr)
			if err != nil {
				t.Fatal(err)
			}
			got := Compile(ast).Run(lookup.NewScopeWithContext(nil, root, ctx))
			if want, ok := tc.want.(error); ok {
				if inv, ok := got.(*lookup.Invalidor); !ok || !errors.Is(inv, want) {
					t.Fatalf("result = %v, want %v", got, want)
				}
			} else if !reflect.DeepEqual(got.Raw(), tc.want) {
				t.Fatalf("result = %#v, want %#v", got.Raw(), tc.want)
			}
		})
	}
}
