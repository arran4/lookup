---
title: Getting started
weight: 10
---

Add Lookup to a Go module.

```sh
go get github.com/arran4/lookup
```

Check the [module's Go version](https://github.com/arran4/lookup/blob/main/go.mod)
when working from the repository checkout. The version in your selected module
release governs applications that consume that release.

Save the following as `main.go` in the module.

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

Run `go run .`. The query prints `Grace` because `[-1]` selects the last item.
Use `CompileSimplePath` to validate a user-supplied query once and reuse it
against multiple inputs. Check errors returned during compilation and inspect
the resulting `Pathor` for evaluation failures.

For a native struct example, run `go run ./examples/basic_example.go` from the
Lookup checkout. More executable examples are in the
[examples directory](https://github.com/arran4/lookup/tree/main/examples).
