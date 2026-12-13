package jsonata

import (
	"bytes"
	"encoding/json"
	"math"
	"reflect"
	"testing"

	"github.com/arran4/go-evaluator"
	"github.com/arran4/lookup"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func decodeJSONWithUseNumber(t *testing.T, raw string) interface{} {
	t.Helper()
	var v interface{}
	dec := json.NewDecoder(bytes.NewBufferString(raw))
	dec.UseNumber()
	require.NoError(t, dec.Decode(&v))
	return v
}

func runCompiledJSONata(t *testing.T, expr string, input interface{}, vars map[string]interface{}) (interface{}, error) {
	t.Helper()
	ast, err := Parse(expr)
	require.NoError(t, err)
	ctx := &evaluator.Context{
		Functions: GetStandardFunctions(),
		Variables: vars,
	}
	res := Compile(ast).Run(lookup.NewScopeWithContext(nil, lookup.Reflect(input), ctx))
	if inv, ok := res.(*lookup.Invalidor); ok {
		return nil, inv
	}
	return res.Raw(), nil
}

func TestStandardFunctionsAcceptUseNumberInputs(t *testing.T) {
	doc := decodeJSONWithUseNumber(t, `{
		"scalar": 42,
		"prices": [2, 3.5, 4.5],
		"items": [{"price": 10}, {"price": 25}, {"price": 5}],
		"text": "Hello 🌍 World",
		"start": 6,
		"len": 1,
		"big": 9007199254740993
	}`)
	bindings := map[string]interface{}{
		"extNums":  []interface{}{json.Number("4"), json.Number("8")},
		"extStart": json.Number("-5"),
		"extLen":   json.Number("3"),
	}

	cases := []struct {
		name string
		expr string
		want interface{}
	}{
		{"sum scalar json.Number", "$sum(scalar)", float64(42)},
		{"sum array json.Number", "$sum(prices)", float64(10)},
		{"sum mapped path json.Number", "$sum(items.price)", float64(40)},
		{"sum binding json.Number", "$sum($extNums)", float64(12)},
		{"max scalar json.Number", "$max(scalar)", float64(42)},
		{"max array json.Number", "$max(items.price)", float64(25)},
		{"max binding json.Number", "$max($extNums)", float64(8)},
		{"min scalar json.Number", "$min(scalar)", float64(42)},
		{"min array json.Number", "$min(items.price)", float64(5)},
		{"min binding json.Number", "$min($extNums)", float64(4)},
		{"average scalar json.Number", "$average(scalar)", float64(42)},
		{"average array json.Number", "$average(prices)", float64(10) / 3},
		{"average binding json.Number", "$average($extNums)", float64(6)},
		{"substring json.Number start and length", "$substring(text, start, len)", "🌍"},
		{"substring binding json.Number negative start", "$substring(text, $extStart, $extLen)", "Wor"},
		{"substring json.Number start only", "$substring(text, start)", "🌍 World"},
		{"number preserves raw json.Number", "$number(big)", json.Number("9007199254740993")},
		{"string preserves raw json.Number precision", "$string(big)", "9007199254740993"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := runCompiledJSONata(t, tc.expr, doc, bindings)
			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestStandardFunctionsRejectInvalidNumericInputs(t *testing.T) {
	doc := decodeJSONWithUseNumber(t, `{"nums":["1","2"],"str":"hello","badLen":"2"}`)
	vars := map[string]interface{}{
		"badJSONNum":      json.Number("abc"),
		"plusJSONNum":     json.Number("+1"),
		"paddedJSONNum":   json.Number(" 1 "),
		"emptyJSONNum":    json.Number(""),
		"fractionJSONNum": json.Number("1/2"),
		"overflowJSONNum": json.Number("1e309"),
		"hugePair":        []interface{}{json.Number("1e308"), json.Number("1e308")},
	}

	errorCases := []struct {
		name string
		expr string
	}{
		{"sum rejects numeric strings", "$sum(nums)"},
		{"max rejects numeric strings", "$max(nums)"},
		{"min rejects numeric strings", "$min(nums)"},
		{"average rejects numeric strings", "$average(nums)"},
		{"sum rejects malformed json.Number", "$sum($badJSONNum)"},
		{"sum rejects leading plus json.Number", "$sum($plusJSONNum)"},
		{"sum rejects whitespace json.Number", "$sum($paddedJSONNum)"},
		{"sum rejects empty json.Number", "$sum($emptyJSONNum)"},
		{"sum rejects overflow json.Number", "$sum($overflowJSONNum)"},
		{"sum rejects float accumulation overflow", "$sum($hugePair)"},
		{"average rejects overflow json.Number", "$average($overflowJSONNum)"},
		{"average rejects float accumulation overflow", "$average($hugePair)"},
		{"max rejects overflow json.Number", "$max($overflowJSONNum)"},
		{"min rejects overflow json.Number", "$min($overflowJSONNum)"},
		{"number rejects malformed json.Number", "$number($badJSONNum)"},
		{"number rejects leading plus json.Number", "$number($plusJSONNum)"},
		{"number rejects rational json.Number", "$number($fractionJSONNum)"},
		{"number rejects overflow json.Number", "$number($overflowJSONNum)"},
		{"substring rejects string length", "$substring(str, 1, badLen)"},
		{"substring rejects malformed start json.Number", "$substring(str, $badJSONNum)"},
		{"substring rejects overflow start json.Number", "$substring(str, $overflowJSONNum)"},
		{"substring rejects malformed length json.Number", "$substring(str, 0, $badJSONNum)"},
		{"substring rejects overflow length json.Number", "$substring(str, 0, $overflowJSONNum)"},
	}

	for _, tc := range errorCases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := runCompiledJSONata(t, tc.expr, doc, vars)
			require.Error(t, err)
		})
	}
}

func TestJSONataNumericHelpers(t *testing.T) {
	f, ok := jsonataToFloat(reflect.ValueOf(json.Number("12.5")))
	require.True(t, ok)
	assert.Equal(t, 12.5, f)

	for _, bad := range []interface{}{
		"12.5",
		json.Number("NaN"),
		json.Number("Inf"),
		json.Number("01"),
		math.NaN(),
		math.Inf(1),
		float32(math.Inf(-1)),
	} {
		_, ok := jsonataToFloat(bad)
		assert.False(t, ok, "jsonataToFloat(%#v) should fail", bad)
	}

	i, ok := jsonataToInt(reflect.ValueOf(json.Number("-7")))
	require.True(t, ok)
	assert.Equal(t, int64(-7), i)

	for _, bad := range []interface{}{
		"7",
		json.Number("9223372036854775808"),
		json.Number("1e309"),
		uint64(math.MaxUint64),
		math.NaN(),
		math.Inf(1),
		1e20,
	} {
		_, ok := jsonataToInt(bad)
		assert.False(t, ok, "jsonataToInt(%#v) should fail", bad)
	}
}
