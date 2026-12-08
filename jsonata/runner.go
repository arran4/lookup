package jsonata

import (
	"fmt"
	"maps"
	"reflect"

	"github.com/arran4/go-evaluator"
	"github.com/arran4/lookup"
)

type jsonataRunner struct {
	inner lookup.Runner
}

func (r *jsonataRunner) Run(scope *lookup.Scope) lookup.Pathor {
	execution := lexicalScope(scope)
	execution.Parent = nil
	res := r.inner.Run(execution)

	if inv, ok := res.(*lookup.Invalidor); ok {
		if IsUndefinedError(inv) {
			return lookup.Reflect(Undefined{})
		}
		// In JSONata, querying a non-existent property on a scalar returns undefined instead of erroring
		if isJSONataFieldNoMatch(inv) {
			return lookup.Reflect(Undefined{})
		}
		return inv
	}

	if res == nil {
		return lookup.Reflect(Undefined{})
	}

	raw := res.Raw()
	if _, isUndef := raw.(Undefined); isUndef {
		return lookup.Reflect(Undefined{})
	}

	mat := Materialize(raw)
	return lookup.Reflect(mat)
}

type currentRunner struct{}

func (currentRunner) Run(scope *lookup.Scope) lookup.Pathor {
	if isNilOrNilPointer(scope.Current) {
		return lookup.Reflect(Undefined{})
	}
	return scope.Current
}

type rootRunner struct{}

func (rootRunner) Run(scope *lookup.Scope) lookup.Pathor {
	s := scope
	for s.Parent != nil {
		s = s.Parent
	}
	return currentRunner{}.Run(s)
}

// jsonataMapRunner executes a step on each item of the input if it's a sequence,
// flattening the results. If input is not a sequence, it executes on the input.
type jsonataMapRunner struct {
	stepRunner lookup.Runner
	name       string
}

func (r *jsonataMapRunner) Run(scope *lookup.Scope) lookup.Pathor {
	curr := scope.Current

	if curr == nil || isNilOrNilPointer(curr) {
		return lookup.Reflect(Undefined{})
	}

	raw := curr.Raw()
	if _, ok := raw.(Undefined); ok {
		return lookup.Reflect(Undefined{})
	}

	var items []interface{}

	// Determine iteration strategy
	if seq, ok := raw.(*Sequence); ok {
		items = seq.Values
	} else if arr, ok := raw.(*Array); ok {
		items = arr.Elements
	} else if curr.IsSlice() {
		items, _ = curr.AsSlice()
	} else {
		items = []interface{}{raw}
	}

	var results []interface{}
	for _, item := range items {
		itemPathor := lookup.Reflect(item)
		subScope := scope.Nest(itemPathor)
		// Traverse nested input arrays here: generic lookup mapping aggregates
		// errors and cannot reliably distinguish missing fields from failures.
		var res lookup.Pathor
		if r.name != "" && itemPathor.IsSlice() {
			res = r.Run(subScope)
		} else {
			res = r.stepRunner.Run(subScope)
		}

		if isNilOrNilPointer(res) {
			continue
		}
		if inv, ok := res.(*lookup.Invalidor); ok {
			if IsUndefinedError(inv) {
				continue
			}
			if isJSONataFieldNoMatch(inv) {
				continue
			}
			return inv // real error, stop map evaluation
		}

		resRaw := res.Raw()
		if _, ok := resRaw.(Undefined); ok {
			continue
		}

		resRaw = pathResultValue(resRaw)
		results = append(results, resRaw)
	}

	if len(results) == 0 {
		return lookup.Reflect(Undefined{})
	}

	flat := FlattenSequence(results...)
	return lookup.Reflect(flat)
}

// jsonataChain is a custom chain runner that uses Nest (setting Current) instead of Next (setting Position).
// This ensures that subsequent steps see the result of the previous step as their 'Current' context.
type jsonataChain struct {
	first  lookup.Runner
	second lookup.Runner
}

func (c *jsonataChain) Run(scope *lookup.Scope) lookup.Pathor {
	res := c.first.Run(scope)

	if isNilOrNilPointer(res) {
		return lookup.Reflect(Undefined{})
	}
	if inv, ok := res.(*lookup.Invalidor); ok {
		if IsUndefinedError(inv) {
			return lookup.Reflect(Undefined{})
		}
		// In JSONata, querying a non-existent property on a scalar returns undefined instead of erroring
		if isJSONataFieldNoMatch(inv) {
			return lookup.Reflect(Undefined{})
		}
		return inv
	}
	if _, ok := res.Raw().(Undefined); ok {
		return lookup.Reflect(Undefined{})
	}

	return c.second.Run(scope.Nest(res))
}

// jsonataCompositionChain materializes raw results explicitly before next lookup steps.
type jsonataCompositionChain struct {
	first  lookup.Runner
	second lookup.Runner
}

func (c *jsonataCompositionChain) Run(scope *lookup.Scope) lookup.Pathor {
	res := c.first.Run(scope)
	if isNilOrNilPointer(res) {
		return lookup.Reflect(Undefined{})
	}
	if inv, ok := res.(*lookup.Invalidor); ok {
		if IsUndefinedError(inv) || isJSONataFieldNoMatch(inv) {
			return lookup.Reflect(Undefined{})
		}
		return inv
	}
	if _, ok := res.Raw().(Undefined); ok {
		return lookup.Reflect(Undefined{})
	}
	materialized := Materialize(res.Raw())
	return c.second.Run(scope.Nest(lookup.Reflect(materialized)))
}

// jsonataSingletonRunner wraps a runner (like Index or Filter) and ensures that if the input context
// is not a sequence (array/slice), it is treated as a singleton array.
type jsonataSingletonRunner struct {
	inner lookup.Runner
}

func (r *jsonataSingletonRunner) Run(scope *lookup.Scope) lookup.Pathor {
	curr := scope.Current
	if isNilOrNilPointer(curr) {
		return r.inner.Run(scope)
	}

	if !curr.IsSlice() {
		// Wrap in singleton slice
		singleton := []interface{}{curr.Raw()}
		pathor := lookup.Reflect(singleton)
		// Update scope to point to singleton
		scope = scope.Nest(pathor)
	}

	return r.inner.Run(scope)
}

type jsonataFunctionRunner struct {
	Name string
	Args []lookup.Runner
}

func (r *jsonataFunctionRunner) Run(scope *lookup.Scope) lookup.Pathor {
	var fn evaluator.Function
	if scope.Context != nil && scope.Context.Functions != nil {
		fn = scope.Context.Functions[r.Name]
	}
	if fn == nil {
		return lookup.NewInvalidor("", fmt.Errorf("function %s not implemented", r.Name))
	}

	args := make([]interface{}, 0, len(r.Args)+1)
	if implicit, ok := fn.(contextArgument); ok && implicit.usesContext(len(r.Args)) {
		raw, inv := jsonataResult(scope.Current)
		if inv != nil {
			return inv
		}
		args = append(args, Materialize(raw))
	}
	for _, arg := range r.Args {
		raw, inv := jsonataResult(arg.Run(scope))
		if inv != nil {
			return inv
		}
		args = append(args, Materialize(raw))
	}

	res, err := fn.Call(args...)
	if err != nil {
		return lookup.NewInvalidor("", err)
	}
	return lookup.Reflect(res)
}

func isNilOrNilPointer(i interface{}) bool {
	if i == nil {
		return true
	}
	v := reflect.ValueOf(i)
	if v.Kind() == reflect.Pointer && v.IsNil() {
		return true
	}
	return false
}

func pathResultValue(raw interface{}) interface{} {
	switch raw.(type) {
	case *Sequence, *Array:
		return raw
	}
	rv := reflect.ValueOf(raw)
	if rv.IsValid() && (rv.Kind() == reflect.Slice || rv.Kind() == reflect.Array) {
		values := make([]interface{}, rv.Len())
		for i := range values {
			values[i] = rv.Index(i).Interface()
		}
		return &Sequence{Values: values}
	}
	return raw
}

type jsonataArrayRunner struct {
	elements []lookup.Runner
}

func (r *jsonataArrayRunner) Run(scope *lookup.Scope) lookup.Pathor {
	var result []interface{}
	for _, el := range r.elements {
		res := el.Run(scope)

		if isNilOrNilPointer(res) {
			continue // a nil Pathor implies an absent/undefined result
		}
		if inv, ok := res.(*lookup.Invalidor); ok {
			if IsUndefinedError(inv) {
				continue // missing field is treated as undefined (omitted)
			}
			if isJSONataFieldNoMatch(inv) {
				continue // similar to missing field
			}
			return inv // real error, stop map evaluation
		}

		raw := res.Raw()
		if _, ok := raw.(Undefined); ok {
			continue // undefined is omitted
		}

		// Sequence Flattening: Nested sequences are flattened into the parent sequence.
		// Wait, for arrays, do we flatten sequences directly into the array elements?
		// Yes, array construction flattens sequences of values (but preserves nested arrays).
		if seq, ok := raw.(*Sequence); ok {
			result = append(result, FlattenSequence(seq.Values...).Values...)
		} else {
			result = append(result, raw)
		}
	}

	return lookup.Reflect(&Array{Elements: result})
}

type objectPropertyRunner struct {
	KeyRunner   lookup.Runner
	ValueRunner lookup.Runner
}

type jsonataObjectRunner struct {
	properties []objectPropertyRunner
}

func (r *jsonataObjectRunner) Run(scope *lookup.Scope) lookup.Pathor {
	result := make(map[string]interface{})
	for _, prop := range r.properties {
		// Evaluate key
		resKey := prop.KeyRunner.Run(scope)
		if isNilOrNilPointer(resKey) {
			continue // undefined key omits property
		}
		if inv, ok := resKey.(*lookup.Invalidor); ok {
			if IsUndefinedError(inv) || isJSONataFieldNoMatch(inv) {
				continue // missing field as key omits property
			}
			return inv
		}

		rawKey := Materialize(resKey.Raw())
		if _, ok := rawKey.(Undefined); ok {
			continue // undefined key omits property
		}

		keyStr, ok := rawKey.(string)
		if !ok {
			return lookup.NewInvalidor("", fmt.Errorf("object constructor key must evaluate to a string, got %T", rawKey))
		}

		// Evaluate value
		resVal := prop.ValueRunner.Run(scope)

		if isNilOrNilPointer(resVal) {
			continue // a nil Pathor implies an absent/undefined result
		}
		if inv, ok := resVal.(*lookup.Invalidor); ok {
			if IsUndefinedError(inv) {
				continue // missing field is treated as undefined (omitted)
			}
			if isJSONataFieldNoMatch(inv) {
				continue // similar to missing field
			}
			return inv // real error, stop object evaluation
		}

		rawVal := resVal.Raw()
		if _, ok := rawVal.(Undefined); ok {
			continue // undefined is omitted
		}

		// JSONata explicitly materializes sequence values during object property assignment.
		result[keyStr] = Materialize(rawVal)
	}

	return lookup.Reflect(result)
}

type jsonataVariableRunner struct {
	name string
}

func (r *jsonataVariableRunner) Run(scope *lookup.Scope) lookup.Pathor {
	if scope == nil || scope.Context == nil || scope.Context.Variables == nil {
		return lookup.Reflect(Undefined{})
	}

	val, ok := scope.Context.Variables[r.name]
	if !ok {
		return lookup.Reflect(Undefined{})
	}

	return lookup.Reflect(val)
}

// lexicalScope snapshots the visible bindings for this frame. Functions are
// shared read-only with the caller. Path position and scope ancestry are kept.
func lexicalScope(scope *lookup.Scope) *lookup.Scope {
	if scope == nil {
		scope = lookup.NewScope(nil, nil)
	}
	child := scope.Copy()
	ctx := &evaluator.Context{}
	if child.Context != nil {
		*ctx = *child.Context
		ctx.Variables = maps.Clone(ctx.Variables)
	}
	if ctx.Variables == nil {
		ctx.Variables = make(map[string]interface{})
	}
	child.Context = ctx
	return child
}

type jsonataAssignmentRunner struct {
	name  string
	value lookup.Runner
}

func (r *jsonataAssignmentRunner) Run(scope *lookup.Scope) lookup.Pathor {
	value := r.value.Run(scope)
	if inv, ok := value.(*lookup.Invalidor); ok {
		if !IsUndefinedError(inv) && !isJSONataFieldNoMatch(inv) {
			return inv
		}
		value = lookup.Reflect(Undefined{})
	} else if value == nil {
		value = lookup.Reflect(Undefined{})
	}
	scope.Context.Variables[r.name] = value.Raw()
	return value
}

type jsonataBlockRunner struct {
	exprs []lookup.Runner
}

func (r *jsonataBlockRunner) Run(scope *lookup.Scope) lookup.Pathor {
	if len(r.exprs) == 0 {
		return lookup.Reflect(Undefined{})
	}

	scope = lexicalScope(scope)
	var lastRes lookup.Pathor
	for _, expr := range r.exprs {
		res := expr.Run(scope)

		// Genuine errors must propagate, but Undefined does not halt
		if inv, ok := res.(*lookup.Invalidor); ok {
			if !IsUndefinedError(inv) && !isJSONataFieldNoMatch(inv) {
				return inv
			}
		}

		lastRes = res
	}

	if lastRes == nil {
		return lookup.Reflect(Undefined{})
	}

	return lastRes
}
