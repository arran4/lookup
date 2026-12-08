package jsonata

import (
	"github.com/arran4/lookup"
)

type jsonataAndRunner struct {
	left  lookup.Runner
	right lookup.Runner
}

func (r *jsonataAndRunner) Run(scope *lookup.Scope) lookup.Pathor {
	lRes := r.left.Run(scope)
	if inv, ok := lRes.(*lookup.Invalidor); ok {
		if !IsUndefinedError(inv) {
			return inv
		}
		return lookup.Reflect(false)
	}

	lRaw := lRes.Raw()
	if !Truthy(lRaw) {
		return lookup.Reflect(false)
	}

	rRes := r.right.Run(scope)
	if inv, ok := rRes.(*lookup.Invalidor); ok {
		if !IsUndefinedError(inv) {
			return inv
		}
		return lookup.Reflect(false)
	}
	rRaw := rRes.Raw()
	if !Truthy(rRaw) {
		return lookup.Reflect(false)
	}

	return lookup.Reflect(true)
}

type jsonataOrRunner struct {
	left  lookup.Runner
	right lookup.Runner
}

func (r *jsonataOrRunner) Run(scope *lookup.Scope) lookup.Pathor {
	lRes := r.left.Run(scope)
	if inv, ok := lRes.(*lookup.Invalidor); ok {
		if !IsUndefinedError(inv) {
			return inv
		}
	} else {
		lRaw := lRes.Raw()
		if Truthy(lRaw) {
			return lookup.Reflect(true)
		}
	}

	rRes := r.right.Run(scope)
	if inv, ok := rRes.(*lookup.Invalidor); ok {
		if !IsUndefinedError(inv) {
			return inv
		}
		return lookup.Reflect(false)
	}
	rRaw := rRes.Raw()
	if Truthy(rRaw) {
		return lookup.Reflect(true)
	}

	return lookup.Reflect(false)
}

type jsonataConditionalRunner struct {
	test      lookup.Runner
	then      lookup.Runner
	otherwise lookup.Runner
}

func (r *jsonataConditionalRunner) Run(scope *lookup.Scope) lookup.Pathor {
	test := r.test.Run(scope)
	if inv, ok := test.(*lookup.Invalidor); ok {
		if !IsUndefinedError(inv) && !isJSONataFieldNoMatch(inv) {
			return inv
		}
	} else if !isNilOrNilPointer(test) && Truthy(test.Raw()) {
		return r.then.Run(scope)
	}
	if r.otherwise != nil {
		return r.otherwise.Run(scope)
	}
	return lookup.Reflect(Undefined{})
}
