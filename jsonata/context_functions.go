package jsonata

import (
	"encoding/json"
	"fmt"
	"math"
	"strconv"
	"strings"
)

// contextArgument identifies standard functions with an implicit first
// argument. Custom evaluator functions continue to receive explicit arguments.
type contextArgument interface {
	usesContext(explicit int) bool
}

type numberFunc struct{}

func (*numberFunc) usesContext(explicit int) bool { return explicit == 0 }

func (*numberFunc) Call(args ...interface{}) (interface{}, error) {
	if len(args) != 1 {
		return nil, fmt.Errorf("T0410: $number requires one argument")
	}
	switch v := args[0].(type) {
	case Undefined:
		return v, nil
	case bool:
		if v {
			return 1, nil
		}
		return 0, nil
	case string:
		if json.Valid([]byte(v)) {
			if n, err := strconv.ParseFloat(v, 64); err == nil && !math.IsInf(n, 0) {
				return n, nil
			}
		}
		return nil, fmt.Errorf("D3030: cannot convert %q to a number", v)
	default:
		if n, ok := v.(json.Number); ok {
			if !isValidJSONNumber(n) {
				return nil, fmt.Errorf("D3030: cannot convert %q to a number", n)
			}
			if f, err := n.Float64(); err != nil || math.IsNaN(f) || math.IsInf(f, 0) {
				return nil, fmt.Errorf("D3030: cannot convert %q to a number", n)
			}
			return n, nil
		}
		if _, ok := jsonataNumericValue(v); ok {
			return v, nil
		}
		return nil, fmt.Errorf("T0410: Argument 1 of function $number must be numeric, a string, or a boolean")
	}
}

type stringFunc struct{}

func (*stringFunc) usesContext(explicit int) bool { return explicit == 0 }

func (*stringFunc) Call(args ...interface{}) (interface{}, error) {
	if len(args) < 1 || len(args) > 2 {
		return nil, fmt.Errorf("T0410: $string requires a value and an optional Boolean")
	}
	pretty := false
	if len(args) == 2 {
		var ok bool
		pretty, ok = args[1].(bool)
		if !ok {
			return nil, fmt.Errorf("T0410: Argument 2 of function $string must be Boolean")
		}
	}
	switch v := args[0].(type) {
	case Undefined:
		return v, nil
	case string:
		return v, nil
	}
	var encoded []byte
	var err error
	if pretty {
		encoded, err = json.MarshalIndent(args[0], "", "  ")
	} else {
		encoded, err = json.Marshal(args[0])
	}
	return string(encoded), err
}

type caseFunc struct {
	name    string
	convert func(string) string
}

func (*caseFunc) usesContext(explicit int) bool { return explicit == 0 }

func (f *caseFunc) Call(args ...interface{}) (interface{}, error) {
	if len(args) != 1 {
		return nil, fmt.Errorf("T0410: %s requires one argument", f.name)
	}
	switch v := args[0].(type) {
	case Undefined:
		return v, nil
	case string:
		return f.convert(v), nil
	default:
		return nil, fmt.Errorf("T0410: Argument 1 of function %s must be a string", f.name)
	}
}

type substringBeforeFunc struct{}

func (*substringBeforeFunc) usesContext(explicit int) bool { return explicit == 1 }

func (*substringBeforeFunc) Call(args ...interface{}) (interface{}, error) {
	if len(args) != 2 {
		return nil, fmt.Errorf("T0410: $substringBefore requires two arguments")
	}
	if _, ok := args[0].(Undefined); ok {
		return Undefined{}, nil
	}
	text, ok := args[0].(string)
	if !ok {
		return nil, fmt.Errorf("T0410: Argument 1 of function $substringBefore must be a string")
	}
	separator, ok := args[1].(string)
	if !ok {
		return nil, fmt.Errorf("T0410: Argument 2 of function $substringBefore must be a string")
	}
	before, _, _ := strings.Cut(text, separator)
	return before, nil
}
