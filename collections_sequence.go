package lookup

import (
	"errors"
	"fmt"
	"reflect"
)

const maxSequenceSize = 100000

// ErrSequenceTooLarge indicates that an inclusive Sequence exceeded its size limit.
var ErrSequenceTooLarge = errors.New("sequence too large")

type sequenceFunc struct {
	start Runner
	end   Runner
}

func Sequence(start, end Runner) *sequenceFunc {
	return &sequenceFunc{
		start: start,
		end:   end,
	}
}

func (s *sequenceFunc) Run(scope *Scope) Pathor {
	startVal, err := evalIndex(scope, s.start, 0)
	if err != nil {
		return NewInvalidor(scope.Path(), err)
	}
	endVal, err := evalIndex(scope, s.end, 0)
	if err != nil {
		return NewInvalidor(scope.Path(), err)
	}

	if startVal > endVal {
		return &Reflector{path: scope.Path(), v: reflect.ValueOf([]interface{}{})}
	}

	// After ordering the endpoints, unsigned subtraction represents their
	// exact distance even when it cannot fit in an int.
	distance := uint(endVal) - uint(startVal)
	if distance >= maxSequenceSize {
		return NewInvalidor(scope.Path(), fmt.Errorf("%w: maximum size is %d", ErrSequenceTooLarge, maxSequenceSize))
	}
	size := int(distance) + 1

	result := make([]interface{}, size)
	for i := 0; i < size; i++ {
		result[i] = startVal + i
	}

	return &Reflector{path: scope.Path(), v: reflect.ValueOf(result)}
}
