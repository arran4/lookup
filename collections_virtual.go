package lookup

import (
	"context"
	"errors"
	"fmt"
	"math"
	"reflect"
	"strconv"
)

// ErrCollectionLengthUnknown indicates that an operation needs an exact length
// the collection cannot supply.
var ErrCollectionLengthUnknown = errors.New("collection length is unknown")

// IndexedCollection provides direct, zero-based access to an ordered collection.
// IndexAt receives a non-negative index and should return ErrIndexOutOfRange for
// a missing index. Return a non-nil Pathor on success, including for a null
// item (for example Reflect(nil)). Returning a Pathor preserves typed values
// and custom field navigation.
//
// Providers own synchronization, snapshots, caching and cancellation of
// in-flight I/O. Lookup does not serialize or cache provider calls.
type IndexedCollection interface {
	IndexAt(ctx context.Context, index int64) (Pathor, error)
}

// SizedCollection optionally supplies the exact, non-negative length of an
// indexed collection. Return known=false when the length is unavailable
// without scanning the collection. Length is only requested for negative
// indices. Providers should ensure that it refers to the same logical view
// as IndexAt when the collection can change.
type SizedCollection interface {
	CollectionLength(ctx context.Context) (length int64, known bool, err error)
}

func indexedCollection(p Pathor) (IndexedCollection, bool) {
	if collection, ok := p.(IndexedCollection); ok {
		return collection, true
	}
	switch p := p.(type) {
	case *Interfaceor:
		collection, ok := p.i.(IndexedCollection)
		return collection, ok
	case *Reflector:
		v := p.v
		if v.Kind() == reflect.Interface {
			v = v.Elem()
		}
		if v.IsValid() && v.CanInterface() {
			collection, ok := v.Interface().(IndexedCollection)
			return collection, ok
		}
	}
	return nil, false
}

func runVirtualIndex(scope *Scope, collection IndexedCollection, selector interface{}) Pathor {
	path := ExtractPath(scope.Position)
	ctx := scope.ExecutionContext()
	if err := ctx.Err(); err != nil {
		return NewInvalidor(path, err)
	}
	index, err := virtualIndex(scope, selector)
	if err != nil {
		return NewInvalidor(path, err)
	}
	path += "[" + strconv.FormatInt(index, 10) + "]"
	if index < 0 {
		if err := ctx.Err(); err != nil {
			return NewInvalidor(path, err)
		}
		sized, ok := collection.(SizedCollection)
		if !ok {
			return NewInvalidor(path, ErrCollectionLengthUnknown)
		}
		length, known, err := sized.CollectionLength(ctx)
		if err != nil {
			return NewInvalidor(path, err)
		}
		if !known {
			return NewInvalidor(path, ErrCollectionLengthUnknown)
		}
		if length < 0 {
			return NewInvalidor(path, fmt.Errorf("negative collection length: %d", length))
		}
		index += length
		if index < 0 {
			return NewInvalidor(path, ErrIndexOutOfRange)
		}
	}
	if err := ctx.Err(); err != nil {
		return NewInvalidor(path, err)
	}
	item, err := collection.IndexAt(ctx, index)
	if err != nil {
		return NewInvalidor(path, err)
	}
	if err := ctx.Err(); err != nil {
		return NewInvalidor(path, err)
	}
	if item == nil {
		return NewInvalidor(path, ErrEvalFail)
	}
	return item
}

func virtualIndex(scope *Scope, selector interface{}) (int64, error) {
	if runner, ok := selector.(Runner); ok {
		selector = runner.Run(scope)
	}
	if invalid, ok := selector.(*Invalidor); ok {
		return 0, invalid
	}
	if path, ok := selector.(Pathor); ok {
		selector = path.Raw()
	}
	v := reflect.ValueOf(selector)
	switch v.Kind() {
	case reflect.String:
		index, err := strconv.ParseInt(v.String(), 10, 64)
		if err != nil {
			return 0, fmt.Errorf("%w: %w", ErrIndexValueNotValid, err)
		}
		return index, nil
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return v.Int(), nil
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		if v.Uint() <= math.MaxInt64 {
			return int64(v.Uint()), nil
		}
	}
	return 0, ErrIndexValueNotValid
}
