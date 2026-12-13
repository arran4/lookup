---
title: Getting started
weight: 10
---

Add Lookup to a Go module:

```sh
go get github.com/arran4/lookup
```

Check the [module's Go version](https://github.com/arran4/lookup/blob/main/go.mod)
when working from a source checkout. The version in your selected module release
governs applications that pin that release.

## First Go query

Save the following as `main.go` in your module:

```go
package main

import (
    "fmt"
    "log"

    "github.com/arran4/lookup"
)

func main() {
    data := map[string][]string{"names": {"Ada", "Grace"}}
    result := lookup.QuerySimplePath(data, "names[-1]")
    name, err := result.AsString()
    if err != nil {
        log.Fatal(err)
    }
    fmt.Println(name)
}
```

Run `go run .`. The query prints `Grace` because `[-1]` selects the last element.

## Compiling queries once

Use `lookup.CompileSimplePath` when running a user-supplied path against
multiple inputs:

```go
query, err := lookup.CompileSimplePath("service.name")
if err != nil {
    return err
}
name, err := query.Run(lookup.NewScope(nil, lookup.Reflect(input))).AsString()
```

Check compilation errors from `CompileSimplePath` upfront, then inspect the
returned `Pathor` (or `*lookup.Invalidor`) for runtime missing-path or type
errors.

## Next steps

- Read the [Library guide](library.md) for JSON/YAML adapters, custom `Interface` projections, and virtual collections.
- Read the [JSONata guide](jsonata.md) to compile JSONata expressions with bindings and custom functions.
- Run `go run ./examples/basic_example.go` or explore the [examples directory](https://github.com/arran4/lookup/tree/main/examples) and [`example_test.go`](https://github.com/arran4/lookup/blob/main/example_test.go).
