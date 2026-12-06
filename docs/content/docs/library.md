---
title: Library guide
weight: 20
---

## Select a data adapter

Use `lookup.Reflect` when Go fields, map keys and supported methods form the
query surface. Use `lookup.Json` and `lookup.Yaml` when input arrives as encoded
bytes. These adapters decode and cache their input on first access. Use an
explicit `lookup.Interface` adapter when the Go representation contains
details outside the query API or is likely to change.

An adapter's `Get` method can return a child adapter or a typed value wrapped
with `lookup.Reflect`. In this example, only `title` is queryable.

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
The raw representation is also part of the API. Return only values consumers
may inspect. See the
[tree adapter example](https://github.com/arran4/lookup/tree/main/examples/interfacor1).

## Handle query results and errors

A `Pathor` retains the Go value, which you can read with `Raw` or use through a
typed accessor such as `AsString`. A failed lookup returns a `*lookup.Invalidor`.
It implements `error` and preserves the underlying cause. Check it before
calling `Raw` if a missing path must be distinguished from an explicit null.

```go
result := root.Find("title")
if invalid, ok := result.(*lookup.Invalidor); ok {
    if errors.Is(invalid, lookup.ErrNoSuchPath) {
        // Apply the application's missing-field behavior.
    } else {
        return invalid
    }
}
```

## Compose runners

Each call to `Find` can apply runners to its selected value. For example,
`root.Find("orders", lookup.Index(-1)).Find("total")` reads the last order's
total. An unindexed field selection over an array may navigate into its
elements. Use a runner such as `Map` or `Filter` when the transformation should
be explicit.

`Chain` advances `Scope.Position` and preserves `Scope.Current`. `NestChain`
advances both and makes the old scope its parent. Compile query syntax in the
frontend and keep its language semantics there. The
[independent frontend example](https://github.com/arran4/lookup/tree/main/examples/frontend_proof)
uses Lookup runners for a separate expression language.

See the [Go package reference](https://pkg.go.dev/github.com/arran4/lookup) for
the complete adapter and runner API.
