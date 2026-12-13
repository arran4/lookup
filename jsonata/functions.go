package jsonata

import (
	"encoding/json"
	"fmt"
	"math"
	"reflect"
	"strings"
	"unicode/utf8"

	"github.com/arran4/go-evaluator"
	"github.com/arran4/lookup"
)

func isValidJSONNumber(n json.Number) bool {
	s := string(n)
	if s == "" || (s[0] != '-' && (s[0] < '0' || s[0] > '9')) {
		return false
	}
	return json.Valid([]byte(s))
}

func jsonataToFloat(v interface{}) (float64, bool) {
	switch n := v.(type) {
	case json.Number:
		if !isValidJSONNumber(n) {
			return 0, false
		}
		f, err := n.Float64()
		if err != nil || math.IsNaN(f) || math.IsInf(f, 0) {
			return 0, false
		}
		return f, true
	case float32:
		f := float64(n)
		if math.IsNaN(f) || math.IsInf(f, 0) {
			return 0, false
		}
		return f, true
	case float64:
		if math.IsNaN(n) || math.IsInf(n, 0) {
			return 0, false
		}
		return n, true
	case reflect.Value:
		if n.CanInterface() {
			return jsonataToFloat(n.Interface())
		}
		return 0, false
	default:
		return lookup.ToFloat(v)
	}
}

func jsonataToInt(v interface{}) (int64, bool) {
	const maxSafeFloatForInt64 = 9223372036854775808.0 // 2^63; floats < 2^63 fit in int64
	switch n := v.(type) {
	case json.Number:
		if !isValidJSONNumber(n) {
			return 0, false
		}
		if i, err := n.Int64(); err == nil {
			return i, true
		}
		f, err := n.Float64()
		if err != nil || math.IsNaN(f) || math.IsInf(f, 0) || f < -9223372036854775808.0 || f >= maxSafeFloatForInt64 {
			return 0, false
		}
		return int64(f), true
	case float32:
		f := float64(n)
		if math.IsNaN(f) || math.IsInf(f, 0) || f < -9223372036854775808.0 || f >= maxSafeFloatForInt64 {
			return 0, false
		}
		return int64(f), true
	case float64:
		if math.IsNaN(n) || math.IsInf(n, 0) || n < -9223372036854775808.0 || n >= maxSafeFloatForInt64 {
			return 0, false
		}
		return int64(n), true
	case uint:
		if uint64(n) > math.MaxInt64 {
			return 0, false
		}
		return int64(n), true
	case uint64:
		if n > math.MaxInt64 {
			return 0, false
		}
		return int64(n), true
	case reflect.Value:
		if n.CanInterface() {
			return jsonataToInt(n.Interface())
		}
		return 0, false
	default:
		return lookup.ToInt(v)
	}
}

func GetStandardFunctions() map[string]evaluator.Function {
	return map[string]evaluator.Function{
		"$number":          &numberFunc{},
		"$string":          &stringFunc{},
		"$uppercase":       &caseFunc{name: "$uppercase", convert: strings.ToUpper},
		"$lowercase":       &caseFunc{name: "$lowercase", convert: strings.ToLower},
		"$substringBefore": &substringBeforeFunc{},
		"$substring":       &substringFunc{},
		"$sum":             &sumFunc{},
		"$count":           &countFunc{},
		"$max":             &maxFunc{},
		"$min":             &minFunc{},
		"$average":         &averageFunc{},
	}
}

type substringFunc struct{}

func (s *substringFunc) Call(args ...interface{}) (interface{}, error) {
	if len(args) < 2 {
		return nil, fmt.Errorf("expected at least 2 arguments")
	}

	str, ok := args[0].(string)
	if !ok {
		return nil, fmt.Errorf("argument 0 must be a string")
	}

	start, ok := jsonataToInt(args[1])
	if !ok || start < int64(math.MinInt) || start > int64(math.MaxInt) {
		return nil, fmt.Errorf("argument 1 must be an integer")
	}

	length := -1
	if len(args) > 2 {
		if _, isUndef := args[2].(Undefined); !isUndef {
			l, ok := jsonataToInt(args[2])
			if !ok || l < int64(math.MinInt) || l > int64(math.MaxInt) {
				return nil, fmt.Errorf("argument 2 must be an integer")
			}
			length = int(l)
		}
	}

	if start < 0 {
		start = int64(utf8.RuneCountInString(str)) + start
	}
	if start < 0 {
		start = 0
	}

	if length != -1 && length < 0 {
		return "", nil
	}

	targetStart := int(start)
	targetEnd := -1
	if length != -1 {
		targetEnd = targetStart + length
	}

	startByte := -1
	endByte := len(str)
	currentRune := 0

	for i := range str {
		if currentRune == targetStart {
			startByte = i
		}
		if targetEnd != -1 && currentRune == targetEnd {
			endByte = i
			break
		}
		currentRune++
	}

	if startByte == -1 {
		return "", nil
	}

	return str[startByte:endByte], nil
}

type sumFunc struct{}

func (s *sumFunc) Call(args ...interface{}) (interface{}, error) {
	if len(args) == 0 {
		return nil, fmt.Errorf("T0410: function requires 1 argument")
	}
	if len(args) > 1 {
		return nil, fmt.Errorf("T0410: function requires 1 argument")
	}
	arg := args[0]
	if _, ok := arg.(Undefined); ok {
		return Undefined{}, nil
	}
	if arg == nil {
		return nil, nil
	}

	val := 0.0

	// Handle array handling... evaluator passes args as is. If it's a slice:
	// If arg is slice, sum elements.
	// If arg is single number, that's the sum.

	switch v := arg.(type) {
	case []interface{}:
		for _, item := range v {
			f, ok := jsonataToFloat(item)
			if !ok {
				// JSONata ignores non-numbers? Or errors?
				// "It is an error if ... not a number"
				// Let's try convert.
				return nil, fmt.Errorf("item in array is not a number: %T %v", item, item)
			}
			val += f
		}
	case int:
		val = float64(v)
	case float64:
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return nil, fmt.Errorf("argument must be a finite number")
		}
		val = v
	default:
		f, ok := jsonataToFloat(v)
		if !ok {
			return nil, fmt.Errorf("argument must be an array of numbers or a number")
		}
		val = f
	}
	if math.IsNaN(val) || math.IsInf(val, 0) {
		return nil, fmt.Errorf("D3030: numeric overflow in $sum")
	}

	return val, nil
}

type countFunc struct{}

func (s *countFunc) Call(args ...interface{}) (interface{}, error) {
	if len(args) == 0 {
		return 0, nil
	}
	if len(args) > 1 {
		return nil, fmt.Errorf("T0410: function requires 1 argument")
	}
	arg := args[0]
	if _, ok := arg.(Undefined); ok {
		return 0, nil
	}
	if arg == nil {
		return 1, nil // JSON null is a singleton element!
	}

	switch v := arg.(type) {
	case []interface{}:
		return len(v), nil
	default:
		// Singleton is count 1
		return 1, nil
	}
}

type maxFunc struct{}

func (s *maxFunc) Call(args ...interface{}) (interface{}, error) {
	if len(args) == 0 {
		return Undefined{}, nil
	}
	if len(args) > 1 {
		return nil, fmt.Errorf("T0410: function requires 1 argument")
	}
	arg := args[0]
	if _, ok := arg.(Undefined); ok {
		return Undefined{}, nil
	}
	if arg == nil {
		return nil, nil
	}

	var maxVal *float64

	process := func(f float64) {
		if maxVal == nil || f > *maxVal {
			maxVal = &f
		}
	}

	switch v := arg.(type) {
	case []interface{}:
		if len(v) == 0 {
			return Undefined{}, nil
		}
		for _, item := range v {
			f, ok := jsonataToFloat(item)
			if !ok {
				return nil, fmt.Errorf("item in array is not a number")
			}
			process(f)
		}
	default:
		f, ok := jsonataToFloat(v)
		if !ok {
			return nil, fmt.Errorf("argument must be an array of numbers or a number")
		}
		process(f)
	}

	if maxVal == nil {
		return Undefined{}, nil
	}
	return *maxVal, nil
}

type minFunc struct{}

func (s *minFunc) Call(args ...interface{}) (interface{}, error) {
	if len(args) == 0 {
		return Undefined{}, nil
	}
	if len(args) > 1 {
		return nil, fmt.Errorf("T0410: function requires 1 argument")
	}
	arg := args[0]
	if _, ok := arg.(Undefined); ok {
		return Undefined{}, nil
	}
	if arg == nil {
		return nil, nil
	}

	var minVal *float64

	process := func(f float64) {
		if minVal == nil || f < *minVal {
			minVal = &f
		}
	}

	switch v := arg.(type) {
	case []interface{}:
		if len(v) == 0 {
			return Undefined{}, nil
		}
		for _, item := range v {
			f, ok := jsonataToFloat(item)
			if !ok {
				return nil, fmt.Errorf("item in array is not a number")
			}
			process(f)
		}
	default:
		f, ok := jsonataToFloat(v)
		if !ok {
			return nil, fmt.Errorf("argument must be an array of numbers or a number")
		}
		process(f)
	}

	if minVal == nil {
		return Undefined{}, nil
	}
	return *minVal, nil
}

type averageFunc struct{}

func (s *averageFunc) Call(args ...interface{}) (interface{}, error) {
	if len(args) == 0 {
		return Undefined{}, nil
	}
	if len(args) > 1 {
		return nil, fmt.Errorf("T0410: function requires 1 argument")
	}
	arg := args[0]
	if _, ok := arg.(Undefined); ok {
		return Undefined{}, nil
	}
	if arg == nil {
		return nil, nil
	}

	sum := 0.0
	count := 0

	switch v := arg.(type) {
	case []interface{}:
		if len(v) == 0 {
			return Undefined{}, nil
		}
		for _, item := range v {
			f, ok := jsonataToFloat(item)
			if !ok {
				return nil, fmt.Errorf("item in array is not a number")
			}
			sum += f
			count++
		}
	default:
		f, ok := jsonataToFloat(v)
		if !ok {
			return nil, fmt.Errorf("argument must be an array of numbers or a number")
		}
		sum = f
		count = 1
	}

	if count == 0 {
		return nil, nil
	}
	avg := sum / float64(count)
	if math.IsNaN(avg) || math.IsInf(avg, 0) {
		return nil, fmt.Errorf("D3030: numeric overflow in $average")
	}
	return avg, nil
}
