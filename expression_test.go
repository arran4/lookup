package lookup

import (
	"errors"
	"github.com/google/go-cmp/cmp"
	"testing"
)

func TestToBool_WithRunner(t *testing.T) {
	scope := NewScope(nil, NewConstantor("", false))
	got := ToBool(Constant("true")).Run(scope)
	if diff := cmp.Diff(true, got.Raw()); diff != "" {
		t.Fatalf("unexpected result: %v", diff)
	}
}

func TestTruthy_WithRunner(t *testing.T) {
	scope := NewScope(nil, NewConstantor("", false))
	got := Truthy(Constant(1)).Run(scope)
	if diff := cmp.Diff(true, got.Raw()); diff != "" {
		t.Fatalf("unexpected result: %v", diff)
	}
}

func TestEvaluatorErrorIntegrity(t *testing.T) {
	errRunner := Error(errors.New("intentional error"))

	tests := []struct {
		name      string
		runner    Runner
		expectErr bool
	}{
		// Comparison error propagation
		{"GreaterThan with error runner", GreaterThan(errRunner), true},
		{"LessThan with error runner", LessThan(errRunner), true},
		{"GreaterThanOrEqual with error runner", GreaterThanOrEqual(errRunner), true},
		{"LessThanOrEqual with error runner", LessThanOrEqual(errRunner), true},
		{"NotEquals with error runner", NotEquals(errRunner), true},
		{"Equals with error runner", Equals(errRunner), true},

		// Boolean helpers error propagation
		{"Truthy with error runner", Truthy(errRunner), true},
		{"ToBool with error runner", ToBool(errRunner), true},
		{"Not with error runner", Not(errRunner), true},

		// Boolean helpers type mismatch
		{"Truthy unparsable bool", Truthy(Constant("invalid-bool")), true},
		{"ToBool unparsable bool", ToBool(Constant("invalid-bool")), true},
		{"Not unparsable bool", Not(Constant("invalid-bool")), true},

		// Match
		{"Match with error runner", Match(errRunner), true},
		{"Match legacy string compat", Match(Constant("valid-but-not-bool")), false},
		{"Match empty string fails", Match(Constant("")), true},
	}

	scope := NewScope(nil, Constant(5)) // Base value is 5 for comparison

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res := tt.runner.Run(scope)
			_, isInvalidor := res.(*Invalidor)

			if tt.expectErr && !isInvalidor {
				t.Errorf("Expected an Invalidor error, but got %T (value: %v)", res, res.Raw())
			} else if !tt.expectErr && isInvalidor {
				t.Errorf("Did not expect an error, but got %v", res.Raw())
			}
		})
	}
}

func TestEvaluatorComparisonErrorIntegrity(t *testing.T) {
	errRunner := Error(errors.New("intentional error"))

	tests := []struct {
		name      string
		runner    Runner
		expectErr bool
	}{
		{"BinaryEquals left error", BinaryEquals(errRunner, Constant(1)), true},
		{"BinaryEquals right error", BinaryEquals(Constant(1), errRunner), true},
		{"BinaryNotEquals left error", BinaryNotEquals(errRunner, Constant(1)), true},
		{"BinaryNotEquals right error", BinaryNotEquals(Constant(1), errRunner), true},
		{"BinaryGreaterThan left error", BinaryGreaterThan(errRunner, Constant(1)), true},
		{"BinaryGreaterThan right error", BinaryGreaterThan(Constant(1), errRunner), true},
		{"BinaryLessThan left error", BinaryLessThan(errRunner, Constant(1)), true},
		{"BinaryLessThan right error", BinaryLessThan(Constant(1), errRunner), true},
		{"BinaryGreaterThanOrEqual left error", BinaryGreaterThanOrEqual(errRunner, Constant(1)), true},
		{"BinaryGreaterThanOrEqual right error", BinaryGreaterThanOrEqual(Constant(1), errRunner), true},
		{"BinaryLessThanOrEqual left error", BinaryLessThanOrEqual(errRunner, Constant(1)), true},
		{"BinaryLessThanOrEqual right error", BinaryLessThanOrEqual(Constant(1), errRunner), true},
	}

	scope := NewScope(nil, Constant(5)) // Base value is 5 for comparison

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res := tt.runner.Run(scope)
			_, isInvalidor := res.(*Invalidor)

			if tt.expectErr && !isInvalidor {
				t.Errorf("Expected an Invalidor error, but got %T (value: %v)", res, res.Raw())
			} else if !tt.expectErr && isInvalidor {
				t.Errorf("Did not expect an error, but got %v", res.Raw())
			}
		})
	}
}

func TestEvaluatorIfErrorIntegrity(t *testing.T) {
	errRunner := Error(errors.New("intentional error"))

	tests := []struct {
		name      string
		runner    Runner
		expectErr bool
	}{
		{"If condition error", If(errRunner, Constant(1), Constant(2)), true},
		// NOTE: In the evaluator library, BoolType is forgiving and treats non-nil objects (like an array) as true.
		// There is no explicit "type mismatch error" generated from Evaluate() for a boolean truthiness check on an array.
		{"If condition type mismatch", If(Constant([]int{1, 2, 3}), Constant(1), Constant(2)), false},
	}

	scope := NewScope(nil, Constant(5)) // Base value is 5 for comparison

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res := tt.runner.Run(scope)
			_, isInvalidor := res.(*Invalidor)

			if tt.expectErr && !isInvalidor {
				t.Errorf("Expected an Invalidor error, but got %T (value: %v)", res, res.Raw())
			} else if !tt.expectErr && isInvalidor {
				t.Errorf("Did not expect an error, but got %v", res.Raw())
			}
		})
	}
}

// A custom test runner that acts as an evaluator comparison target and deliberately returns an error.
type errorComparator struct {
	err error
}

func (e errorComparator) Compare(other interface{}) (int, error) {
	return 0, e.err
}

func TestEvaluatorComparatorErrorIntegrity(t *testing.T) {
	errComp := errorComparator{errors.New("intentional comparison error")}
	invalidTypeRunner := Constant(errComp)

	tests := []struct {
		name      string
		runner    Runner
		expectErr bool
	}{
		// Comparison error propagation through evaluator.Compare (errComp is LHS here)
		{"GreaterThan comparator error", GreaterThan(Constant(5)), true},
		{"LessThan comparator error", LessThan(Constant(5)), true},
		{"GreaterThanOrEqual comparator error", GreaterThanOrEqual(Constant(5)), true},
		{"LessThanOrEqual comparator error", LessThanOrEqual(Constant(5)), true},
		{"NotEquals comparator error", NotEquals(Constant(5)), true},
		// For equals, we can put it on either side if it's BinaryEquals or we flip it for unary Equals. Unary equals: scope is RHS, runner is LHS.
		{"Equals comparator error", Equals(invalidTypeRunner), true},
	}

	scope := NewScope(nil, invalidTypeRunner) // Make errComp the base LHS value

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res := tt.runner.Run(scope)
			_, isInvalidor := res.(*Invalidor)

			if tt.expectErr && !isInvalidor {
				t.Errorf("Expected an Invalidor error, but got %T (value: %v)", res, res.Raw())
			} else if !tt.expectErr && isInvalidor {
				t.Errorf("Did not expect an error, but got %v", res.Raw())
			}
		})
	}
}

func TestEvaluatorMatchNamedStringCompat(t *testing.T) {
	type MyString string

	tests := []struct {
		name      string
		runner    Runner
		expectErr bool
	}{
		{"Match legacy named string compat (non-empty)", Match(Constant(MyString("valid-but-not-bool"))), false},
		{"Match legacy named string compat (empty)", Match(Constant(MyString(""))), true},
	}

	scope := NewScope(nil, Constant(5))

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res := tt.runner.Run(scope)
			_, isInvalidor := res.(*Invalidor)

			if tt.expectErr && !isInvalidor {
				t.Errorf("Expected an Invalidor error, but got %T (value: %v)", res, res.Raw())
			} else if !tt.expectErr && isInvalidor {
				t.Errorf("Did not expect an error, but got %v", res.Raw())
			}
		})
	}
}

func TestFallbackPaths(t *testing.T) {
	data := map[string]interface{}{
		"a": 1,
		"c": 3,
	}

	r := Reflect(data)

	// Test case 1: Primary path exists
	res := r.Find("a", FallbackPaths("b", "c"))
	if res.Raw() != 1 {
		t.Errorf("Expected 1, got %v", res.Raw())
	}

	// Test case 2: Primary path missing, first fallback exists
	res = r.Find("b", FallbackPaths("c"))
	if res.Raw() != 3 {
		t.Errorf("Expected 3, got %v", res.Raw())
	}

	// Test case 3: Primary path missing, first fallback missing, second fallback exists
	res = r.Find("b", FallbackPaths("d", "c"))
	if res.Raw() != 3 {
		t.Errorf("Expected 3, got %v", res.Raw())
	}

	// Test case 4: All paths missing
	res = r.Find("b", FallbackPaths("d", "e"))
	if _, ok := res.(*Invalidor); !ok {
		t.Errorf("Expected Invalidor, got %T", res)
	}
}

func TestIf(t *testing.T) {
	type data struct{ Value bool }

	trueObj := &data{Value: true}
	falseObj := &data{Value: false}

	tests := []struct {
		name      string
		obj       *data
		cond      Runner
		then      Runner
		otherwise Runner
		want      interface{}
		fail      bool
	}{
		{name: "constant true", obj: trueObj, cond: Constant(true), then: Constant("yes"), otherwise: Constant("no"), want: "yes"},
		{name: "constant false", obj: trueObj, cond: Constant(false), then: Constant("yes"), otherwise: Constant("no"), want: "no"},
		{name: "scope true", obj: trueObj, cond: ToBool(This()), then: Constant("yes"), otherwise: Constant("no"), want: "yes"},
		{name: "scope false", obj: falseObj, cond: ToBool(This()), then: Constant("yes"), otherwise: Constant("no"), want: "no"},
		{name: "invalid condition", obj: trueObj, cond: Constant("bad"), then: Constant("yes"), otherwise: Constant("no"), fail: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := Reflect(tt.obj).Find("Value", If(tt.cond, tt.then, tt.otherwise))
			if tt.fail {
				if _, ok := r.(*Invalidor); !ok {
					t.Errorf("expected invalid result, got %#v", r.Raw())
				}
				return
			}
			if diff := cmp.Diff(tt.want, r.Raw()); diff != "" {
				t.Errorf("If() mismatch: %s", diff)
			}
		})
	}
}
