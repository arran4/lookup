package jsonata

import (
	"encoding/json"
	"errors"
	"io/fs"
	"path"
	"reflect"
	"sort"
	"strings"
	"testing"

	"github.com/arran4/go-evaluator"
	"github.com/arran4/lookup"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/tools/txtar"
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

func TestBinaryOperators(t *testing.T) {
	tests := []struct {
		name     string
		expr     string
		expected interface{}
	}{
		{"Multiply", "2 * 3", 6.0},
		{"Divide", "6 / 2", 3.0},
		{"Modulo", "10 % 3", 1},
		{"Subtract", "5 - 2", 3.0},
		{"Equals", "5 = 5", true},
		{"NotEquals", "5 != 3", true},
		{"GreaterThan", "5 > 3", true},
		{"LessThan", "3 < 5", true},
		{"GreaterThanOrEqual", "5 >= 5", true},
		{"LessThanOrEqual", "3 <= 5", true},
		{"In", "5 in [1, 2, 5]", true},
		{"And", "true and true", true},
		{"Or", "false or true", true},
		{"Precedence Mult Add", "1 + 2 * 3", 7.0},
		{"Precedence Add Compare", "1 + 1 = 2", true},
		{"And Number", "1 and 2", true},
		{"Or Number", "0 or 1", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ast, err := Parse(tt.expr)
			if err != nil {
				t.Fatalf("Parse error: %v", err)
			}
			r := Compile(ast)
			// Empty data
			rootVal := lookup.Reflect(map[string]interface{}{})
			root := lookup.NewScope(rootVal, rootVal)
			res := r.Run(root)
			got := res.Raw()

			if assert.NotNil(t, got) {
				// Handle numeric type differences (int vs float)
				if val, ok := got.(int); ok {
					got = float64(val)
				} else if val, ok := got.(int64); ok {
					got = float64(val)
				}

				expected := tt.expected
				if val, ok := expected.(int); ok {
					expected = float64(val)
				}

				assert.Equal(t, expected, got)
			}
		})
	}
}

func TestBlockSemantics(t *testing.T) {
	tests := []struct {
		name          string
		expr          string
		expected      interface{}
		expectErr     bool
		expectedErrIs error
	}{
		{
			name:     "Empty block returns undefined",
			expr:     "()",
			expected: Undefined{},
		},
		{
			name:     "Block evaluates sequentially and returns last",
			expr:     "(1; 2; 3)",
			expected: float64(3),
		},
		{
			name:     "Trailing semicolon",
			expr:     "(1; 2; 3;)",
			expected: float64(3),
		},
		{
			name:     "Preservation of ordinary grouping",
			expr:     "(1 + 2)",
			expected: float64(3),
		},
		{
			name:      "Genuine error propagation",
			expr:      "(1; 1/0; 3)",
			expectErr: true,
			// Just check expectErr for now
		},
		{
			name:     "Earlier undefined doesn't prevent later execution",
			expr:     "(nonexistent; 42)",
			expected: float64(42),
		},
		{
			name:     "Postfix composition behavior preservation",
			expr:     "([1, 2, 3])[1]",
			expected: float64(2),
		},
		{
			name:     "Postfix composition on block",
			expr:     "(1; 2; [3, 4])[1]",
			expected: float64(4),
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ast, err := Parse(tc.expr)
			if err != nil {
				t.Fatalf("Parse error: %v", err)
			}

			runner := Compile(ast)
			scope := lookup.NewScope(nil, nil)
			res := runner.Run(scope)

			if inv, ok := res.(*lookup.Invalidor); ok {
				if !tc.expectErr {
					t.Fatalf("Unexpected execution error: %v", inv.Unwrap())
				}

				return
			}

			if tc.expectErr {
				t.Fatalf("Expected execution error but got none")
			}

			var val interface{}
			if res != nil {
				val = res.Raw()
			}
			val = Materialize(val)

			if !reflect.DeepEqual(val, tc.expected) {
				t.Errorf("Expected %#v, got %#v", tc.expected, val)
			}
		})
	}
}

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

func TestRangeExecution(t *testing.T) {
	tests := []struct {
		name     string
		expr     string
		expected interface{}
	}{
		{
			name:     "Simple range",
			expr:     "1..5",
			expected: []interface{}{1, 2, 3, 4, 5},
		},
		{
			name: "Single item range",
			expr: "1..1",
			// A range produces a Sequence, so a singleton materializes as a scalar.
			expected: 1,
		},
		{
			name:     "Empty range (descending)",
			expr:     "5..1",
			expected: Undefined{},
		},
		{
			name:     "Range with arithmetic LHS",
			expr:     "1+1..5",
			expected: []interface{}{2, 3, 4, 5},
		},
		{
			name:     "Range with arithmetic RHS",
			expr:     "1..2+2",
			expected: []interface{}{1, 2, 3, 4},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			node, err := Parse(tt.expr)
			if err != nil {
				t.Fatalf("Parse error: %v", err)
			}
			runner := Compile(node)
			scope := &lookup.Scope{
				// Position: lookup.NewConstantor("", nil), // Optional?
			}

			res := runner.Run(scope)

			if invalid, ok := res.(*lookup.Invalidor); ok {
				t.Fatalf("Runtime error: %v", invalid)
			}

			val := res.Raw()

			// Check types and values
			if !reflect.DeepEqual(val, tt.expected) {
				// Handle empty slice vs nil slice difference
				vVal := reflect.ValueOf(val)
				vExp := reflect.ValueOf(tt.expected)
				if vVal.Kind() == reflect.Slice && vExp.Kind() == reflect.Slice {
					if vVal.Len() == 0 && vExp.Len() == 0 {
						return // OK
					}
				}

				t.Errorf("Expected %v, got %v", tt.expected, val)
			}
		})
	}
}

func TestRangePrecedence(t *testing.T) {
	expr := `"a" & 1..3`
	node, err := Parse(expr)
	if err != nil {
		t.Fatalf("Parse error: %v", err)
	}
	runner := Compile(node)
	scope := &lookup.Scope{}
	res := runner.Run(scope)

	val := res.Raw()
	if s, ok := val.(string); ok {
		// Go json.Marshal is compact: [1,2,3]
		// So "a[1,2,3]"
		if s != "a[1,2,3]" {
			t.Errorf("Expected 'a[1,2,3]', got '%s'", s)
		}
	} else {
		t.Errorf("Expected string, got %T: %v", val, val)
	}
}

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

func TestSemanticMissingPropertyVsNull(t *testing.T) {
	data := `{"a": 1, "b": null}`
	var v interface{}
	if err := json.Unmarshal([]byte(data), &v); err != nil {
		t.Fatalf("failed to unmarshal test data: %v", err)
	}
	root := lookup.Reflect(v)

	// Missing property
	astC, err := Parse("c")
	require.NoError(t, err)
	runnerC := Compile(astC)
	resC := runnerC.Run(lookup.NewScope(nil, root))
	matC := Materialize(resC.Raw())

	assert.IsType(t, Undefined{}, matC)

	// Property with null
	astB, err := Parse("b")
	require.NoError(t, err)
	runnerB := Compile(astB)
	resB := runnerB.Run(lookup.NewScope(nil, root))
	matB := Materialize(resB.Raw())
	assert.Nil(t, matB) // Materialize should yield nil for JSON null
}

func TestSemanticSequenceFlatteningAndArrayPreservation(t *testing.T) {
	// Nested sequence flattens
	// We'll construct nested sequences directly to test Materialize
	nestedSeq := &Sequence{Values: []interface{}{&Sequence{Values: []interface{}{1, 2}}, 3}}
	flatSeq := FlattenSequence(nestedSeq)
	matSeq := Materialize(flatSeq)
	assert.Equal(t, []interface{}{1, 2, 3}, matSeq)

	// Array doesn't flatten when inside sequence
	nestedArr := &Sequence{Values: []interface{}{&Array{Elements: []interface{}{1, 2}}, 3}}
	flatArrSeq := FlattenSequence(nestedArr) // FlattenSequence doesn't flatten Arrays
	matArr := Materialize(flatArrSeq)
	assert.Equal(t, []interface{}{[]interface{}{1, 2}, 3}, matArr)
}

func TestSemanticSingletonSequence(t *testing.T) {
	seq := &Sequence{Values: []interface{}{1}}
	mat := Materialize(seq)
	assert.Equal(t, 1, mat) // Singleton unwrapped

	arr := &Array{Elements: []interface{}{1}}
	matArr := Materialize(arr)
	assert.Equal(t, []interface{}{1}, matArr) // Array preserved
}

func TestGenuineErrorSurvival(t *testing.T) {
	data := `{"a": [1, 2, 3]}`
	var v interface{}
	if err := json.Unmarshal([]byte(data), &v); err != nil {
		t.Fatalf("failed to unmarshal test data: %v", err)
	}
	root := lookup.Reflect(v)

	// In jsonata missing function evaluates to an error. Let's see.
	ast, err := Parse("a.$missing_func()")
	require.NoError(t, err)
	runner := Compile(ast)
	res := runner.Run(lookup.NewScope(nil, root))

	// This should be an error Invalidor, not Undefined
	_, ok := res.(*lookup.Invalidor)
	assert.True(t, ok, "Expected Invalidor for genuine error")
}

func TestRegressionStringConcatSingleton(t *testing.T) {
	runner := &jsonataBinaryRunner{operator: "&",
		left:  lookup.Constant(&Sequence{Values: []interface{}{"hello"}}),
		right: lookup.Constant(&Sequence{Values: []interface{}{"world"}}),
	}
	res := runner.Run(lookup.NewScope(nil, nil))
	require.Equal(t, "helloworld", res.Raw())
}

func TestRegressionPathFlattening(t *testing.T) {
	for _, tc := range []struct {
		name, expr  string
		input, want interface{}
	}{
		{"mapped arrays", "rows.v", map[string]interface{}{"rows": []interface{}{map[string]interface{}{"v": []interface{}{1, 2}}, map[string]interface{}{"v": []interface{}{3, 4}}}}, []interface{}{1, 2, 3, 4}},
		{"typed singleton", "rows.v", map[string]interface{}{"rows": []map[string]interface{}{{"v": []int{1}}}}, 1},
		{"typed multiple", "rows.v", map[string]interface{}{"rows": []map[string]interface{}{{"v": []int{1, 2}}, {"v": []int{3, 4}}}}, []interface{}{1, 2, 3, 4}},
		{"nested JSON arrays", "a", map[string]interface{}{"a": []interface{}{[]interface{}{1, 2}, []interface{}{3, 4}}}, []interface{}{[]interface{}{1, 2}, []interface{}{3, 4}}},
		{"explicit Array in mapped sequence", "rows.v", map[string]interface{}{"rows": []map[string]interface{}{{"v": &Array{Elements: []interface{}{&Array{Elements: []interface{}{1, 2}}}}}, {"v": 3}}}, []interface{}{[]interface{}{[]interface{}{1, 2}}, 3}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ast, err := Parse(tc.expr)
			require.NoError(t, err)
			res := Compile(ast).Run(lookup.NewScope(nil, lookup.Reflect(tc.input)))
			require.NotNil(t, res)
			require.Equal(t, tc.want, res.Raw()) // public result, without another Materialize call
		})
	}
}

func TestRegressionUndefinedInSequence(t *testing.T) {
	// Undefined members disappear during sequence construction
	seq := &Sequence{Values: []interface{}{1, Undefined{}, 2}}
	flat := FlattenSequence(seq)
	mat := Materialize(flat)
	assert.Equal(t, []interface{}{1, 2}, mat)
}

func TestRegressionArrayPreservationInsidePath(t *testing.T) {
	// nested JSON arrays remain nested inside sequences
	seq := &Sequence{Values: []interface{}{1, &Array{Elements: []interface{}{2, 3}}}}
	flat := FlattenSequence(seq)
	mat := Materialize(flat)
	assert.Equal(t, []interface{}{1, []interface{}{2, 3}}, mat)
}

func TestTruthyDirectRecursive(t *testing.T) {
	cases := []struct {
		name     string
		in       interface{}
		expected bool
	}{
		{"Array{}", &Array{}, false},
		{"Array{false, 0, \"\"}", &Array{Elements: []interface{}{false, 0, ""}}, false},
		{"Array{false, 1}", &Array{Elements: []interface{}{false, 1}}, true},
		{"Sequence{}", &Sequence{}, false},
		{"Sequence{false, 0, \"\"}", &Sequence{Values: []interface{}{false, 0, ""}}, false},
		{"Sequence{false, 1}", &Sequence{Values: []interface{}{false, 1}}, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			out := Truthy(tc.in)
			if out != tc.expected {
				t.Fatalf("Truthy(%v) = %v, expected %v", tc.in, out, tc.expected)
			}
		})
	}
}

func TestJsonataValuesEqualDirect(t *testing.T) {
	cases := []struct {
		name     string
		a        interface{}
		b        interface{}
		expected bool
	}{
		{"Nested numbers", []interface{}{1}, []interface{}{1.0}, true},
		{"Shape mismatch", []interface{}{1}, 1, false},
		{"Value mismatch", 1, 2, false},
		{"Large integer", json.Number("9007199254740993"), int64(9007199254740993), true},
		{"Adjacent large integer", json.Number("9007199254740993"), int64(9007199254740992), false},
		{"Unsigned integer", json.Number("18446744073709551615"), uint64(18446744073709551615), true},
		{"Float32", json.Number("1.5"), float32(1.5), true},
		{"Nested objects", map[string]interface{}{"v": []interface{}{json.Number("2"), json.Number("3.5")}}, map[string]interface{}{"v": []interface{}{int32(2), float64(3.5)}}, true},
		{"Missing object key", map[string]interface{}{"v": nil}, map[string]interface{}{"w": nil}, false},
		{"Array length", []int{1}, []int{1, 2}, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.expected, jsonataValuesEqual(tc.b, tc.a), "reverse comparison")
			out := jsonataValuesEqual(tc.a, tc.b)
			if out != tc.expected {
				t.Fatalf("jsonataValuesEqual(%v, %v) = %v, expected %v", tc.a, tc.b, out, tc.expected)
			}
		})
	}
}

func TestHarnessUndefinedDistinction(t *testing.T) {
	// missing input -> undefined
	v, undef := materializeHarnessValue(Undefined{})
	if v != nil || !undef {
		t.Fatalf("materializeHarnessValue(Undefined{}) = %v, %v, expected nil, true", v, undef)
	}

	// explicit null -> JSON null
	v, undef = materializeHarnessValue(nil)
	if v != nil || undef {
		t.Fatalf("materializeHarnessValue(nil) = %v, %v, expected nil, false", v, undef)
	}
}

func TestSemanticObjectConstructor(t *testing.T) {
	// A helper to compile and run an expression and return its Raw result.
	runExpr := func(expr string, input interface{}) (interface{}, error) {
		ast, err := Parse(expr)
		if err != nil {
			return nil, err
		}
		runner := Compile(ast)
		scope := lookup.NewScope(nil, nil).Nest(lookup.Reflect(input))
		res := runner.Run(scope)
		if inv, ok := res.(*lookup.Invalidor); ok {
			return nil, inv
		}
		return res.Raw(), nil
	}

	t.Run("empty object", func(t *testing.T) {
		res, err := runExpr(`{}`, nil)
		require.NoError(t, err)
		assert.Equal(t, map[string]interface{}{}, res)
	})

	t.Run("single property", func(t *testing.T) {
		res, err := runExpr(`{"key": "value"}`, nil)
		require.NoError(t, err)
		assert.Equal(t, map[string]interface{}{"key": "value"}, res)
	})

	t.Run("multiple properties", func(t *testing.T) {
		res, err := runExpr(`{"one": 1, "two": 2}`, nil)
		require.NoError(t, err)
		assert.Equal(t, map[string]interface{}{"one": float64(1), "two": float64(2)}, res)
	})

	t.Run("nested object", func(t *testing.T) {
		res, err := runExpr(`{"one": 1, "two": {"three": 3, "four": "4"}}`, nil)
		require.NoError(t, err)
		assert.Equal(t, map[string]interface{}{
			"one": float64(1),
			"two": map[string]interface{}{
				"three": float64(3),
				"four":  "4",
			},
		}, res)
	})

	t.Run("array in object", func(t *testing.T) {
		res, err := runExpr(`{"one": 1, "two": [3, "four"]}`, nil)
		require.NoError(t, err)
		assert.Equal(t, map[string]interface{}{
			"one": float64(1),
			"two": []interface{}{float64(3), "four"},
		}, res)
	})

	t.Run("explicit null preservation", func(t *testing.T) {
		res, err := runExpr(`{"a": null}`, nil)
		require.NoError(t, err)
		assert.Equal(t, map[string]interface{}{"a": nil}, res)
	})

	t.Run("missing/undefined property omission", func(t *testing.T) {
		res, err := runExpr(`{"a": 1, "b": doesnotexist}`, map[string]interface{}{"a": 1})
		require.NoError(t, err)
		assert.Equal(t, map[string]interface{}{"a": float64(1)}, res)
	})

	t.Run("propagation of genuine evaluation error", func(t *testing.T) {
		_, err := runExpr(`{"a": 1, "b": 1 + "foo"}`, nil)
		require.Error(t, err)
	})

	t.Run("no mutation of caller/current evaluation context", func(t *testing.T) {
		input := map[string]interface{}{"foo": 42}
		res, err := runExpr(`{"new": foo}`, input)
		require.NoError(t, err)
		assert.Equal(t, map[string]interface{}{"new": 42}, res)
		assert.Equal(t, map[string]interface{}{"foo": 42}, input)
	})

	t.Run("evaluated dynamic key", func(t *testing.T) {
		input := map[string]interface{}{"type": "home", "number": "0203"}
		res, err := runExpr(`{type: number}`, input)
		require.NoError(t, err)
		assert.Equal(t, map[string]interface{}{"home": "0203"}, res)
	})

	t.Run("non string key error", func(t *testing.T) {
		input := map[string]interface{}{"type": 1, "number": "0203"}
		_, err := runExpr(`{type: number}`, input)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "must evaluate to a string")
	})

	t.Run("missing/undefined dynamic key omitted", func(t *testing.T) {
		input := map[string]interface{}{}
		res, err := runExpr(`{missing: "value"}`, input)
		require.NoError(t, err)
		assert.Equal(t, map[string]interface{}{}, res)
	})
}

func TestNativeScenarios(t *testing.T) {
	entries, err := fs.ReadDir(testData, "testdata/scenarios")
	require.NoError(t, err)
	require.NotEmpty(t, entries)

	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".txtar") {
			continue
		}
		t.Run(strings.TrimSuffix(entry.Name(), ".txtar"), func(t *testing.T) {
			raw, err := fs.ReadFile(testData, path.Join("testdata/scenarios", entry.Name()))
			require.NoError(t, err)
			archive := txtar.Parse(raw)
			files := make(map[string]string, len(archive.Files))
			for _, f := range archive.Files {
				files[f.Name] = strings.TrimSpace(string(f.Data))
			}

			if exprText, ok := files["expr.jsonata"]; ok {
				runNativeScenarioCase(t, files["input.json"], exprText, files["bindings.json"], files["expected.json"], "", "")
				return
			}

			var prefixes []string
			for name := range files {
				if strings.HasSuffix(name, ".jsonata") {
					prefixes = append(prefixes, strings.TrimSuffix(name, ".jsonata"))
				}
			}
			sort.Strings(prefixes)
			require.NotEmpty(t, prefixes)
			for _, p := range prefixes {
				t.Run(p, func(t *testing.T) {
					_, expectUndef := files[p+"_undefined"]
					wantUndef := ""
					if expectUndef {
						wantUndef = "true"
					}
					runNativeScenarioCase(t, files[p+".json"], files[p+".jsonata"], files[p+"_bindings.json"], files[p+"_expected.json"], wantUndef, files[p+"_error.txt"])
				})
			}
		})
	}
}

func runNativeScenarioCase(t *testing.T, inputJSON, expr, bindingsJSON, expectedJSON, expectUndefined, expectedErr string) {
	t.Helper()
	input, err := parseJSON(inputJSON)
	require.NoError(t, err)

	var vars map[string]interface{}
	if bindingsJSON != "" {
		b, err := parseJSON(bindingsJSON)
		require.NoError(t, err)
		vars = b.(map[string]interface{})
	}
	ctx := &evaluator.Context{
		Functions: GetStandardFunctions(),
		Variables: vars,
	}

	ast, err := Parse(expr)
	require.NoError(t, err)
	got := Compile(ast).Run(lookup.NewScopeWithContext(nil, lookup.Reflect(input), ctx))

	if expectedErr != "" {
		inv, ok := got.(*lookup.Invalidor)
		require.True(t, ok, "expected Invalidor error, got %#v", got.Raw())
		require.Contains(t, inv.Error(), expectedErr)
		return
	}
	if inv, ok := got.(*lookup.Invalidor); ok {
		t.Fatalf("unexpected evaluation error: %v", inv)
	}
	val, isUndef := materializeHarnessValue(got.Raw())
	if expectUndefined == "true" {
		require.True(t, isUndef, "expected undefined, got %#v", val)
		return
	}
	require.False(t, isUndef, "expected defined result, got undefined")
	want, err := parseJSON(expectedJSON)
	require.NoError(t, err)
	require.True(t, jsonataValuesEqual(want, val), "got %#v, want %#v", val, want)
}
