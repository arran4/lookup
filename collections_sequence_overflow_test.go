package lookup

import (
	"errors"
	"math"
	"strconv"
	"testing"
)

func TestSequenceSizeLimits(t *testing.T) {
	scope := NewScope(nil, Reflect(nil))
	for _, tc := range []struct {
		name       string
		start, end int
		want       int
	}{
		{"entire int domain", math.MinInt, math.MaxInt, -1},
		{"negative overflow", math.MinInt, 0, -1},
		{"size addition overflow", 0, math.MaxInt, -1},
		{"reversed extremes", math.MaxInt, math.MinInt, 0},
		{"limit at maximum", math.MaxInt - 99999, math.MaxInt, 100000},
		{"over limit", -50000, 50000, -1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			result := Sequence(Constant(tc.start), Constant(tc.end)).Run(scope)
			if tc.want < 0 {
				if invalid, ok := result.(*Invalidor); !ok || !errors.Is(invalid, ErrSequenceTooLarge) {
					t.Fatal("expected oversized sequence error")
				}
				return
			}
			items, err := result.AsSlice()
			if err != nil || len(items) != tc.want {
				t.Fatalf("length = %d, error = %v, want length %d", len(items), err, tc.want)
			}
			if len(items) > 0 && (items[0] != tc.start || items[len(items)-1] != tc.end) {
				t.Fatalf("first = %v, last = %v, want %d through %d", items[0], items[len(items)-1], tc.start, tc.end)
			}
		})
	}
}

func TestEvalIndexRejectsUnrepresentableValues(t *testing.T) {
	inputs := []interface{}{uint64(math.MaxUint64), float64(math.Inf(1)), float64(math.NaN())}
	if strconv.IntSize == 32 {
		inputs = append(inputs, "4294967296", int64(4294967296), float64(4294967296))
	}
	for _, input := range inputs {
		if got, err := evalIndex(nil, input, 0); !errors.Is(err, ErrIndexValueNotValid) {
			t.Errorf("evalIndex(%T(%v)) = %d, %v, want ErrIndexValueNotValid", input, input, got, err)
		}
	}
}

func TestIndexRejectsNumericOverflow(t *testing.T) {
	for _, selector := range []interface{}{uint64(math.MaxUint64), float64(math.Inf(1))} {
		scope := NewScope(nil, Reflect([]string{"first", "last"}))
		res := Index(selector).Run(scope)
		if invalid, ok := res.(*Invalidor); !ok || !errors.Is(invalid, ErrIndexValueNotValid) {
			t.Errorf("Index(%v) = %v, want ErrIndexValueNotValid", selector, res)
		}
	}
}
