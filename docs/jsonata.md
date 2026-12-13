---
title: JSONata
weight: 30
---

Lookup includes a JSONata frontend (`github.com/arran4/lookup/jsonata`) that
parses, compiles, and runs an implemented subset of JSONata against Go values
and `json.Number`-decoded JSON. Check the [compatibility guide](compatibility.md)
for released-version scope and strict conformance coverage.

## Supported language features

The current compiler and runtime support:

- Path navigation, dotted steps, quoted field selectors, and expression selectors (`rows[meta.rank >= $$.threshold]`).
- Array and sequence indexing, negative indices, and range expressions (`1..5`).
- Blocks (`(expr1; expr2)`), local variable assignments (`$x := expr`), and lexical block shadowing.
- Conditional expressions (`cond ? thenExpr : elseExpr`).
- Array constructors (`[a, b]`) and dynamic-key object constructors (`{keyExpr: valueExpr}`).
- Arithmetic (`+`, `-`, `*`, `/`, `%`), comparison (`=`, `!=`, `<`, `<=`, `>`, `>=`, `in`), boolean (`and`, `or`), and string concatenation (`&`) operators.
- Root (`$$`) and current item (`$`) context references across nested expressions.

Features such as lambdas, closures, higher-order functions, regex literals,
parent operator, and descendant operator are not yet implemented and remain
tracked in the conformance baseline.

## Compile and execute queries in Go

See [`example_test.go`](https://github.com/arran4/lookup/blob/main/example_test.go)
for runnable `Example` tests verified by CI:

```go
ast, err := jsonata.Parse("Account.Name")
if err != nil {
    return err
}
query := jsonata.Compile(ast)

result := query.Run(lookup.NewScope(nil, lookup.Reflect(data)))
if inv, ok := result.(*lookup.Invalidor); ok {
    return inv
}
if _, isUndef := result.Raw().(jsonata.Undefined); isUndef {
    // Result is undefined (missing path or empty sequence).
}
```

## Bindings and functions

Supply external variable bindings and functions via `*evaluator.Context` and
`lookup.NewScopeWithContext`. Keys in `Context.Variables` do **not** include the
leading `$`:

```go
ctx := &evaluator.Context{
    Functions: jsonata.GetStandardFunctions(),
    Variables: map[string]interface{}{"prefix": "Total"},
}
ctx.Functions["$greet"] = &GreetFunc{}

result := query.Run(lookup.NewScopeWithContext(nil, lookup.Reflect(data), ctx))
```

External `Context.Variables` are never mutated by block-local `:=` assignments.

Implemented standard functions returned by `jsonata.GetStandardFunctions()`:

- `$number`, `$string`
- `$uppercase`, `$lowercase`, `$substring`, `$substringBefore`
- `$sum`, `$count`, `$max`, `$min`, `$average`

## Errors, undefined, and null

Lookup's JSONata runtime distinguishes three states:

- **Evaluation error (`*lookup.Invalidor`)**: syntax errors at `Parse`, type mismatches, division by zero, or function errors. Always check `result.(*lookup.Invalidor)` first.
- **Undefined (`jsonata.Undefined{}`)**: missing paths, empty blocks `()`, or expressions producing no value. Inside object constructors, undefined values omit the key.
- **Explicit JSON `null` (Go `nil`)**: preserved as a defined value (`null` in arrays, objects, and JSON output).

## CLI and release scope

Command-line SimplePath tools (`json-simple-path` and `yaml-simple-path`) are
documented in [Command-line tools](cli.md). Check the
[compatibility guide](compatibility.md) and published release notes before
depending on unreleased `main` additions such as new JSONata syntax or CLI
changes.
