package lookup_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"strings"
	"testing"

	"github.com/arran4/go-evaluator"
	"github.com/arran4/lookup"
	"github.com/arran4/lookup/jsonata"
)

type consumerProjection struct {
	name    string
	history *lazyLines
}

func (p consumerProjection) Get(field string) (interface{}, error) {
	switch field {
	case "name":
		return lookup.Reflect(p.name), nil
	case "history":
		return p.history, nil
	default:
		return nil, lookup.ErrNoSuchPath
	}
}

func (p consumerProjection) Raw() interface{} {
	return map[string]interface{}{"name": p.name}
}

func TestConsumerEndToEndWorkflow(t *testing.T) {
	lines := &lazyLines{}
	projection := lookup.NewInterfaceor(consumerProjection{name: "build-42", history: lines})

	compiledPath, err := lookup.CompileSimplePath("history[-1]")
	if err != nil {
		t.Fatalf("CompileSimplePath failed: %v", err)
	}
	res := lookup.WithExecutionContext(context.Background(), compiledPath).Run(lookup.NewScope(nil, projection))
	if got, err := res.AsString(); err != nil || got != "line 999999999" {
		t.Fatalf("history[-1] = %q, err=%v", got, err)
	}
	if lines.counts != 1 || len(lines.requests) != 1 || lines.requests[0] != historyLength-1 {
		t.Fatalf("unexpected fetch behavior: counts=%d requests=%v", lines.counts, lines.requests)
	}

	missing := lookup.QuerySimplePath(projection, "secret")
	if inv, ok := missing.(*lookup.Invalidor); !ok || !errors.Is(inv, lookup.ErrNoSuchPath) {
		t.Fatalf("expected ErrNoSuchPath, got %#v", missing)
	}

	ast, err := jsonata.Parse(`($total := price * qty; {"label": $label, "total": $total})`)
	if err != nil {
		t.Fatalf("jsonata.Parse failed: %v", err)
	}
	query := jsonata.Compile(ast)
	ctx := &evaluator.Context{
		Functions: jsonata.GetStandardFunctions(),
		Variables: map[string]interface{}{"label": "order"},
	}

	dec := json.NewDecoder(strings.NewReader("{\"price\":12,\"qty\":3}\n{\"price\":5,\"qty\":4}\n"))
	dec.UseNumber()
	var out bytes.Buffer
	enc := json.NewEncoder(&out)
	for {
		var doc interface{}
		if err := dec.Decode(&doc); errors.Is(err, io.EOF) {
			break
		} else if err != nil {
			t.Fatalf("decode stream: %v", err)
		}
		got := query.Run(lookup.NewScopeWithContext(nil, lookup.Reflect(doc), ctx))
		if inv, ok := got.(*lookup.Invalidor); ok {
			t.Fatalf("jsonata eval error: %v", inv)
		}
		if err := enc.Encode(got.Raw()); err != nil {
			t.Fatalf("encode result: %v", err)
		}
	}
	want := "{\"label\":\"order\",\"total\":36}\n{\"label\":\"order\",\"total\":20}\n"
	if out.String() != want {
		t.Fatalf("stream output = %q, want %q", out.String(), want)
	}
	if ctx.Variables["label"] != "order" || len(ctx.Variables) != 1 {
		t.Fatalf("caller context mutated: %#v", ctx.Variables)
	}
}
