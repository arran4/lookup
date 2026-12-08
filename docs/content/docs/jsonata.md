---
title: JSONata
weight: 30
---

Compile a JSONata expression once, then run it against different inputs. The
frontend implements a subset of JSONata. Check the
[conformance matrix](../compatibility/) for coverage.

```go
ast, err := jsonata.Parse(`Children[Name="child1"].Size`)
if err != nil {
    return err
}
query := jsonata.Compile(ast)
result := query.Run(lookup.NewScope(nil, lookup.Reflect(data)))
if invalid, ok := result.(*lookup.Invalidor); ok {
    return invalid
}
fmt.Println(result.Raw())
```

Pass an `*evaluator.Context` with `lookup.NewScopeWithContext` to supply external
bindings and functions. Use the variable name without its leading `$` as a
key in `Context.Variables`. To make the included functions available, initialize
`Context.Functions` with `jsonata.GetStandardFunctions()` and add any custom
entries before running the query.

Check for `jsonata.Undefined` when a selected result may be missing. An explicit
JSON null uses Go's `nil`. The
[compiled examples](https://github.com/arran4/lookup/blob/main/example_test.go)
show both standard and custom function calls.
