package lookup_test

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"testing"

	"github.com/arran4/lookup"
)

const historyLength = 1_000_000_000

type renderedLine string

type lazyLines struct {
	requests []int64
	counts   int
	unknown  bool
	fetchErr error
	countErr error
	onFetch  func(context.Context)
}

func (l *lazyLines) CollectionLength(context.Context) (int64, bool, error) {
	l.counts++
	return historyLength, !l.unknown, l.countErr
}

func (l *lazyLines) IndexAt(ctx context.Context, index int64) (lookup.Pathor, error) {
	l.requests = append(l.requests, index)
	if l.onFetch != nil {
		l.onFetch(ctx)
	}
	if l.fetchErr != nil {
		return nil, l.fetchErr
	}
	if index >= historyLength {
		return nil, lookup.ErrIndexOutOfRange
	}
	return lookup.Reflect(renderedLine(fmt.Sprintf("line %d", index))), nil
}

func (*lazyLines) Raw() any                { panic("materialized output") }
func (*lazyLines) Get(string) (any, error) { panic("unexpected field lookup") }

type outputProjection struct{ lines *lazyLines }

func (p outputProjection) Get(field string) (any, error) {
	if field == "normalized" {
		return p.lines, nil
	}
	return nil, lookup.ErrNoSuchPath
}

func (outputProjection) Raw() any { panic("materialized projection") }

type directIndex struct {
	lookup.Pathor
	source *lazyLines
}

func (p directIndex) IndexAt(ctx context.Context, index int64) (lookup.Pathor, error) {
	return p.source.IndexAt(ctx, index)
}

func TestVirtualIndexLoadsOnlyRequestedHistoryLine(t *testing.T) {
	lines := &lazyLines{}
	root := lookup.NewInterfaceor(outputProjection{lines})
	got := lookup.QuerySimplePath(root, "normalized[-1]")
	if value := got.Raw(); value != renderedLine("line 999999999") {
		t.Fatalf("got %#v (%T)", value, value)
	}
	if lines.counts != 1 || !slices.Equal(lines.requests, []int64{historyLength - 1}) {
		t.Fatalf("length calls = %d, index calls = %v", lines.counts, lines.requests)
	}
}

func TestVirtualIndexAdapters(t *testing.T) {
	for _, tc := range []struct {
		name  string
		adapt func(*lazyLines) lookup.Pathor
	}{
		{"reflect", func(l *lazyLines) lookup.Pathor { return lookup.Reflect(l) }},
		{"interface", func(l *lazyLines) lookup.Pathor { return lookup.NewInterfaceor(l) }},
		{"pathor", func(l *lazyLines) lookup.Pathor { return directIndex{source: l} }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			lines := &lazyLines{}
			root := tc.adapt(lines)
			var got lookup.Pathor
			if tc.name == "pathor" {
				got = lookup.Index(lookup.Constant(7)).Run(lookup.NewScope(nil, root))
			} else {
				got = root.Find("", lookup.Index(lookup.Constant(7)))
			}
			if got.Raw() != renderedLine("line 7") || lines.counts != 0 || !slices.Equal(lines.requests, []int64{7}) {
				t.Fatalf("result = %v, length calls = %d, index calls = %v", got.Raw(), lines.counts, lines.requests)
			}
		})
	}
}

func TestVirtualIndexErrors(t *testing.T) {
	backendErr := errors.New("backend unavailable")
	for _, tc := range []struct {
		name    string
		input   any
		lines   *lazyLines
		want    error
		fetches int
	}{
		{"length absent", -1, nil, lookup.ErrCollectionLengthUnknown, 0},
		{"length unknown", -1, &lazyLines{unknown: true}, lookup.ErrCollectionLengthUnknown, 0},
		{"length error", -1, &lazyLines{countErr: backendErr}, backendErr, 0},
		{"before start", -historyLength - 1, &lazyLines{}, lookup.ErrIndexOutOfRange, 0},
		{"past end", historyLength, &lazyLines{}, lookup.ErrIndexOutOfRange, 1},
		{"fetch error", 7, &lazyLines{fetchErr: backendErr}, backendErr, 1},
		{"selector error", lookup.Error(backendErr), &lazyLines{}, backendErr, 0},
		{"invalid selector", "bad", &lazyLines{}, lookup.ErrIndexValueNotValid, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			lines := tc.lines
			var root lookup.Pathor
			if lines == nil {
				lines = &lazyLines{}
				root = directIndex{source: lines}
			} else {
				root = lookup.Reflect(lines)
			}
			got := lookup.Index(tc.input).Run(lookup.NewScope(nil, root))
			invalid, ok := got.(*lookup.Invalidor)
			if !ok || !errors.Is(invalid, tc.want) || len(lines.requests) != tc.fetches {
				t.Fatalf("result = %v, index calls = %v; want %v and %d calls", got, lines.requests, tc.want, tc.fetches)
			}
		})
	}
}

func TestVirtualIndexCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	lines := &lazyLines{onFetch: func(got context.Context) {
		if got != ctx {
			t.Fatal("provider did not receive query context")
		}
		cancel()
	}}
	root := lookup.NewInterfaceor(outputProjection{lines})
	runner := lookup.WithExecutionContext(ctx, lookup.ParseSimplePath("normalized[-1]"))
	for _, want := range []int{1, 1} {
		got := runner.Run(lookup.NewScope(nil, root))
		invalid, ok := got.(*lookup.Invalidor)
		if !ok || !errors.Is(invalid, context.Canceled) || len(lines.requests) != want || lines.counts != 1 {
			t.Fatalf("result = %v, length calls = %d, index calls = %v", got, lines.counts, lines.requests)
		}
	}
}

type virtualSelectorFunc func(*lookup.Scope) lookup.Pathor

func (f virtualSelectorFunc) Run(scope *lookup.Scope) lookup.Pathor { return f(scope) }

func TestVirtualIndexCancellationBeforeLength(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	lines := &lazyLines{}
	root := lookup.Reflect(lines)
	selector := virtualSelectorFunc(func(*lookup.Scope) lookup.Pathor {
		cancel()
		return lookup.Reflect(-1)
	})
	runner := lookup.WithExecutionContext(ctx, lookup.Index(selector))
	got := runner.Run(lookup.NewScope(nil, root))
	invalid, ok := got.(*lookup.Invalidor)
	if !ok || !errors.Is(invalid, context.Canceled) || lines.counts != 0 || len(lines.requests) != 0 {
		t.Fatalf("result = %v, length calls = %d, index calls = %v", got, lines.counts, lines.requests)
	}
}
