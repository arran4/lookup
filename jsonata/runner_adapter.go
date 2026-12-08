package jsonata

import (
	"encoding/json"
	"github.com/arran4/lookup"
	"math/big"
	"reflect"
)

// materializeRunner wraps a generic lookup runner and ensures that any
// JSONata-specific semantics (Sequence/Array) are materialized into standard
// Go scalar/slice representations BEFORE passing into generic lookup runners.
type materializeRunner struct {
	inner lookup.Runner
}

func (r *materializeRunner) Run(scope *lookup.Scope) lookup.Pathor {
	raw, inv := jsonataResult(r.inner.Run(scope))
	if inv != nil {
		return inv
	}
	return lookup.Reflect(Materialize(raw))
}

// jsonataBinaryRunner intercepts Undefined values to enforce JSONata operator rules
// without permanently polluting the general lookup package.
type jsonataBinaryRunner struct {
	operator string
	left     lookup.Runner
	right    lookup.Runner
}

func (r *jsonataBinaryRunner) Run(scope *lookup.Scope) lookup.Pathor {
	lRaw, inv := jsonataResult(r.left.Run(scope))
	if inv != nil {
		return inv
	}
	rRaw, inv := jsonataResult(r.right.Run(scope))
	if inv != nil {
		return inv
	}
	lRaw, rRaw = Materialize(lRaw), Materialize(rRaw)

	_, lUndef := lRaw.(Undefined)
	_, rUndef := rRaw.(Undefined)

	if r.operator == "&" {
		if lUndef {
			lRaw = ""
		}
		if rUndef {
			rRaw = ""
		}
		return lookup.StringConcat(lookup.Constant(lRaw), lookup.Constant(rRaw)).Run(scope)
	}

	if r.operator == "+" || r.operator == "-" || r.operator == "*" || r.operator == "/" || r.operator == "%" {
		if lUndef || rUndef {
			return lookup.Reflect(Undefined{})
		}
		left, err := arithmeticOperand(lRaw)
		if err != nil {
			return lookup.NewInvalidor(scope.Path(), err)
		}
		right, err := arithmeticOperand(rRaw)
		if err != nil {
			return lookup.NewInvalidor(scope.Path(), err)
		}
		lRaw, rRaw = left, right
		switch r.operator {
		case "+":
			return lookup.Add(lookup.Constant(lRaw), lookup.Constant(rRaw)).Run(scope)
		case "-":
			return lookup.Subtract(lookup.Constant(lRaw), lookup.Constant(rRaw)).Run(scope)
		case "*":
			return lookup.Multiply(lookup.Constant(lRaw), lookup.Constant(rRaw)).Run(scope)
		case "/":
			return lookup.Divide(lookup.Constant(lRaw), lookup.Constant(rRaw)).Run(scope)
		case "%":
			return lookup.Modulo(lookup.Constant(lRaw), lookup.Constant(rRaw)).Run(scope)
		}
	}

	if r.operator == "=" || r.operator == "!=" || r.operator == ">" || r.operator == "<" || r.operator == ">=" || r.operator == "<=" || r.operator == "in" {
		if lUndef || rUndef {
			return lookup.Reflect(false)
		}
		switch r.operator {
		case "=":
			return lookup.BinaryEquals(lookup.Constant(lRaw), lookup.Constant(rRaw)).Run(scope)
		case "!=":
			return lookup.BinaryNotEquals(lookup.Constant(lRaw), lookup.Constant(rRaw)).Run(scope)
		case ">":
			return lookup.BinaryGreaterThan(lookup.Constant(lRaw), lookup.Constant(rRaw)).Run(scope)
		case "<":
			return lookup.BinaryLessThan(lookup.Constant(lRaw), lookup.Constant(rRaw)).Run(scope)
		case ">=":
			return lookup.BinaryGreaterThanOrEqual(lookup.Constant(lRaw), lookup.Constant(rRaw)).Run(scope)
		case "<=":
			return lookup.BinaryLessThanOrEqual(lookup.Constant(lRaw), lookup.Constant(rRaw)).Run(scope)
		case "in":
			return lookup.BinaryIn(lookup.Constant(lRaw), lookup.Constant(rRaw)).Run(scope)
		}
	}

	return lookup.NewInvalidor("", lookup.ErrEvalFail)
}

// JSON input decoded with UseNumber carries its number lexemes as json.Number.
// Convert at the arithmetic boundary so bindings retain the input value.
func arithmeticOperand(value interface{}) (interface{}, error) {
	if n, ok := value.(json.Number); ok {
		return n.Float64()
	}
	return value, nil
}

// jsonataSequenceRunner wraps a generic sequence (like range) and ensures its output is a JSONata Sequence.
type jsonataSequenceRunner struct {
	inner lookup.Runner
}

func (r *jsonataSequenceRunner) Run(scope *lookup.Scope) lookup.Pathor {
	raw, inv := jsonataResult(r.inner.Run(scope))
	if inv != nil {
		return inv
	}
	return lookup.Reflect(pathResultValue(raw))
}

// jsonataFilterRunner evaluates predicates itself because generic Filter merges
// predicate errors and ordinary no-match into the same aggregate error.
type jsonataFilterRunner struct{ predicate lookup.Runner }

func (r *jsonataFilterRunner) Run(scope *lookup.Scope) lookup.Pathor {
	raw, inv := jsonataResult(scope.Position)
	if inv != nil {
		return inv
	}
	items := selectorItems(raw)
	var matches []interface{}
	for i, item := range items {
		result := r.predicate.Run(scope.Nest(lookup.Reflect(item)))
		if inv, ok := result.(*lookup.Invalidor); ok && isJSONataFieldNoMatch(inv) {
			continue
		}
		value, inv := jsonataResult(result)
		if inv != nil {
			return inv
		}
		if selectorMatches(value, i, len(items)) {
			matches = append(matches, item)
		}
	}
	return lookup.Reflect(FlattenSequence(matches...))
}

type jsonataIndexRunner struct{ index int }

func (r jsonataIndexRunner) Run(scope *lookup.Scope) lookup.Pathor {
	raw, inv := jsonataResult(scope.Position)
	if inv != nil {
		return inv
	}
	var items reflect.Value
	switch value := raw.(type) {
	case Undefined:
		return lookup.Reflect(value)
	case *Array:
		items = reflect.ValueOf(value.Elements)
	case *Sequence:
		items = reflect.ValueOf(value.Values)
	default:
		items = reflect.ValueOf(value)
	}
	index := r.index
	if items.Kind() != reflect.Array && items.Kind() != reflect.Slice {
		if index == 0 || index == -1 {
			return lookup.Reflect(raw)
		}
		return lookup.Reflect(Undefined{})
	}
	if index < 0 {
		index += items.Len()
	}
	if index < 0 || index >= items.Len() {
		return lookup.Reflect(Undefined{})
	}
	return lookup.Reflect(items.Index(index).Interface())
}

func selectorItems(raw interface{}) []interface{} {
	switch value := pathResultValue(raw).(type) {
	case Undefined:
		return nil
	case *Array:
		return value.Elements
	case *Sequence:
		return value.Values
	default:
		return []interface{}{value}
	}
}

func selectorMatches(value interface{}, index, length int) bool {
	if number, ok := jsonataNumericValue(value); ok {
		return selectorIndexMatches(number, index, length)
	}
	switch values := pathResultValue(value).(type) {
	case *Array:
		return selectorListMatches(values.Elements, index, length)
	case *Sequence:
		return selectorListMatches(values.Values, index, length)
	default:
		return Truthy(value)
	}
}

func selectorListMatches(values []interface{}, index, length int) bool {
	match := false
	for _, item := range values {
		number, ok := jsonataNumericValue(item)
		if !ok {
			return Truthy(values)
		}
		match = match || selectorIndexMatches(number, index, length)
	}
	return match
}

func selectorIndexMatches(number *big.Rat, index, length int) bool {
	// The floor of a rational equals index exactly when it falls in the
	// half-open interval [index, index+1). Negative selectors count from end.
	n := int64(index)
	if number.Sign() < 0 {
		n -= int64(length)
	}
	return number.Cmp(big.NewRat(n, 1)) >= 0 && number.Cmp(big.NewRat(n+1, 1)) < 0
}

// jsonataResult normalizes absent runner results at JSONata boundaries while
// preserving explicit null and genuine evaluator errors.
func jsonataResult(res lookup.Pathor) (interface{}, *lookup.Invalidor) {
	if isNilOrNilPointer(res) {
		return Undefined{}, nil
	}
	if inv, ok := res.(*lookup.Invalidor); ok {
		if IsUndefinedError(inv) {
			return Undefined{}, nil
		}
		return nil, inv
	}
	return res.Raw(), nil
}
