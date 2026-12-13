---
title: Library guide
weight: 20
---

## Select a data adapter

- `lookup.Reflect` navigates Go structs, maps, slices, arrays, and supported methods.
- `lookup.Json` and `lookup.Yaml` decode raw JSON or YAML bytes lazily on first access and cache the parsed tree.
- `lookup.NewInterfaceor` wraps an explicit `lookup.Interface` adapter when you want a stable query surface over internal types.

An adapter's `Get` method can return another adapter or a value wrapped with
`lookup.Reflect`:

```go
type book struct {
    title string
}

func (b book) Get(path string) (interface{}, error) {
    if path == "title" {
        return lookup.Reflect(b.title), nil
    }
    return nil, lookup.ErrNoSuchPath
}

func (b book) Raw() interface{} {
    return map[string]string{"title": b.title}
}
```

Wrap the adapter with `lookup.NewInterfaceor(book{title: "Gödel, Escher, Bach"})`.
Return only intentionally exposed data from `Raw()`. See the
[tree adapter example](https://github.com/arran4/lookup/tree/main/examples/interfacor1).

## Virtual collections

Implement `lookup.IndexedCollection` (and optionally `lookup.SizedCollection`
for negative indices) on a `Pathor`, an `Interface` adapter, or a reflected
value to support lazy indexed lookups without materializing an entire slice:

- Non-negative indices invoke `IndexAt(ctx, index)` once.
- Negative indices consult `CollectionLength(ctx)` first; missing length returns `lookup.ErrCollectionLengthUnknown`.
- Wrap runners with `lookup.WithExecutionContext(ctx, runner)` to propagate cancellation to providers.

## Handle query results and errors

A `Pathor` exposes `Raw()` as well as typed accessors (`AsString`, `AsInt`,
`AsFloat`, `AsBool`, `AsSlice`, `AsMap`). Failed lookups return `*lookup.Invalidor`,
which implements `error` and preserves wrapped sentinel errors (`ErrNoSuchPath`,
`ErrIndexOutOfRange`, `ErrCollectionLengthUnknown`, or provider errors):

```go
result := root.Find("title")
if invalid, ok := result.(*lookup.Invalidor); ok {
    if errors.Is(invalid, lookup.ErrNoSuchPath) {
        // Handle missing field without treating it as a hard failure.
    } else {
        return invalid
    }
}
```

## Compose runners

`Find` accepts `Runner` steps such as `Index`, `Range`, `Map`, and `Filter`:

```go
total, err := root.Find("orders", lookup.Index(-1)).Find("total").AsFloat()
```

`Chain` advances `Scope.Position` while preserving `Scope.Current`, whereas
`NestChain` advances both and chains the previous scope as `Parent`. See the
[independent frontend example](https://github.com/arran4/lookup/tree/main/examples/frontend_proof)
and the [Go package reference](https://pkg.go.dev/github.com/arran4/lookup).
