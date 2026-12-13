# lookup

`lookup` is a small library that brings dynamic navigation similar to JSONPath or JSONata to native Go structures. It works with structs, maps, arrays, slices and even functions while remaining null safe. The API exposes a few simple primitives that can be composed into complex queries.

The [programmer guides](https://arran4.github.io/lookup/) ([source](docs/)) cover installation, common queries, JSONata usage, and extension. The [Go package reference](https://pkg.go.dev/github.com/arran4/lookup) documents the API.

## Why lookup?

While Go's strong typing is excellent for safety and performance, it can be cumbersome when dealing with deeply nested dynamic data or exploring unknown structures (like complex JSON/YAML configuration).

Standard approaches often involve:
*   Verbose type assertions at every step.
*   Risk of panics if a pointer is nil.
*   Complex reflection code that is hard to maintain.

`lookup` provides a middle ground: **safe, dynamic navigation** without the verbosity or risk. It allows you to write expressive queries to drill down into your data, automatically handling:
*   Nil checks (returns an error-implementing object instead of panicking).
*   Slice/Array indexing (including negative indices).
*   Map lookups.
*   Interface wrapping.

## Installation

To use `lookup` as a library in your Go project:

```bash
go get github.com/arran4/lookup
```

## Concepts

| Concept | Description |
|---------|-------------|
| **Pathor** | Interface returned from all queries. Exposes `Find`, `Raw`, `Type` and `Value`. |
| **Reflector** | Implementation of `Pathor` based on reflection for arbitrary Go values. Use `lookup.Reflect` to create one. |
| **Jsonor** | Lazy-on-first-access, followed by full decoding/caching of raw JSON. Use `lookup.Json` to create one. |
| **Yamlor** | Lazy-on-first-access, followed by full decoding/caching of raw YAML. Use `lookup.Yaml` to create one. |
| **Interfaceor** | Wraps a user defined `Interface` so you can implement custom lookups. |
| **Constantor** | Holds a constant value and is often used internally by modifiers. |
| **Invalidor** | Represents an invalid path while still implementing `Pathor`. |
| **Relator** | Stores relative lookups used by modifiers such as `This`, `Parent` and `Result`. |

### Virtual collection indexing

Implement `lookup.IndexedCollection` on a `Pathor`, on an adapter wrapped by
`lookup.NewInterfaceor`, or on a value passed to `lookup.Reflect`. An
`Interface.Get` can also return an indexed collection directly. For example,
`lookup.QuerySimplePath(projection, "stdout.normalized[-1]")` can load the last
line from indexed storage and return it as a typed value without materializing
the stream. Return a `Pathor` from `IndexAt` to preserve custom item navigation.

`Index` accepts integer selectors or decimal strings for virtual collections,
including selectors computed by a runner. Non-negative indices require one
`IndexAt` call. Negative indices require an exact length from the optional
`lookup.SizedCollection` capability. An unavailable length returns
`lookup.ErrCollectionLengthUnknown`. Return `lookup.ErrIndexOutOfRange`
from the provider for missing indices and use `errors.Is` on the resulting
`*lookup.Invalidor` to distinguish provider errors from bounds errors.

Wrap a query runner with `lookup.WithExecutionContext(ctx, runner)` to pass
cancellation to providers. The default is `context.Background()`. Concurrent
calls can reach the same provider concurrently. The provider owns
synchronization, snapshots, replayability of future streams, and cache policy.
Indexing requires repeatable random access to the provider's logical view.
Range and streaming capabilities are tracked separately in [#116](https://github.com/arran4/lookup/issues/116).

## JSONata Support

`lookup` includes a parsing engine for [JSONata](https://jsonata.org/), a lightweight query and transformation language.

### Basic Usage

```go
import "github.com/arran4/lookup/jsonata"

// 1. Compile expression
ast, err := jsonata.Parse("Account.Orders[0].Product")
if err != nil {
    log.Fatal(err)
}
q := jsonata.Compile(ast)

// 2. Run against data
result := q.Run(&lookup.Scope{
    Current: lookup.Reflect(data),
})

fmt.Println(result.Raw())
```

### Local variables

Use `:=` inside a parenthesized expression to bind a value and reuse it later
in that block. For example, `($total := Price * Quantity; {"total": $total})`
computes the total once. A nested block inherits its enclosing bindings and
can shadow them, including by assigning an undefined result. Bindings supplied
through `evaluator.Context` are read-only inputs to each query execution.

### Custom Functions

You can extend JSONata by registering custom functions. This leverages `github.com/arran4/go-evaluator`'s `Function` interface.

```go
// 1. Define function
type GreetFunc struct{}
func (g *GreetFunc) Call(args ...interface{}) (interface{}, error) {
	if len(args) == 0 {
		return "Hello!", nil
	}
	name, ok := args[0].(string)
	if !ok {
		return nil, fmt.Errorf("arg 0 must be string")
	}
	return fmt.Sprintf("Hello, %s!", name), nil
}

// 2. Parse query
ast, _ := jsonata.Parse("$greet(Name)")
q := jsonata.Compile(ast)

// 3. Use in query with a custom context
ctx := &evaluator.Context{
    Functions: jsonata.GetStandardFunctions(),
}
ctx.Functions["$greet"] = &GreetFunc{}
// q.Run(lookup.NewScopeWithContext(nil, lookup.Reflect(data), ctx))
```

## Quick Start

- [Getting started](docs/getting-started.md) runs a first query.
- [Library guide](docs/library.md) covers typed data, errors, adapters and frontends.
- [JSONata guide](docs/jsonata.md) covers supported JSONata features, bindings and functions.
- [Command-line tools](docs/cli.md) documents SimplePath from the shell.
- [Compatibility](docs/compatibility.md) covers released versions and conformance links.
- [Runnable Go examples](examples/) cover navigation, collections and custom adapters.

## Releases

Versioned releases are published automatically when a Git tag starting with
`v` is pushed. The release workflow runs [GoReleaser](https://goreleaser.com)
to build binaries for all supported platforms, package the man pages and upload
the archives to GitHub.

## Extensions

Please contribute any external libraries that build upon `lookup` here:
* ...

## Contributing

Bug reports and pull requests are welcome on GitHub. Feel free to open issues for discussion or ideas.

See the [JSONata guide](docs/jsonata.md) for supported JSONata expressions, bindings,
and functions built on top of this package.

## License

This project is publicly available under the 3-Clause BSD License. See `LICENSE` for details.

## Q&A

### Can I use it as part of tests in a private library?

Yes. Tests are not considered part of the released binary.
### Is lookup production ready?

The core API is stable but still evolving. Feedback and contributions are encouraged before locking it down.

### Where can I get help?

Open an issue on GitHub if you have questions or run into problems.

## JSONata Feature Compatibility Matrix

Lookup tracks strict JSONata upstream conformance against the pinned test suite
in `jsonata/testdata/test-suite` (`comments/case003` is excluded as unsupported
due to unimplemented function-definition/recursion dependencies).

See the generated per-group compatibility matrix on the
[documentation website](https://arran4.github.io/lookup/compatibility/) or in
[docs/compatibility.md](docs/compatibility.md). To verify or regenerate the
matrix from `go test ./jsonata`:

```bash
UPDATE_MATRIX=1 go test ./jsonata -run TestUpdateCompatibilityMatrix
```