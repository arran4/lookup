# lookup

`lookup` is a small library that brings dynamic navigation similar to JSONPath or JSONata to native Go structures. It works with structs, maps, arrays, slices and even functions while remaining null safe. The API exposes a few simple primitives that can be composed into complex queries.

The [programmer guides](docs/content/docs/) cover installation, common queries and extension. The [Go package reference](https://pkg.go.dev/github.com/arran4/lookup) documents the API.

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

To install the consolidated `a4lookup` command-line tool:

```bash
go install github.com/arran4/lookup/cmd/a4lookup@latest
```

### Command-line usage (`a4lookup`)

`a4lookup` is the single installed executable for querying JSON and YAML
documents from the shell:

- `a4lookup simple-path json` — query JSON streams using SimplePath.
- `a4lookup simple-path yaml` — query YAML streams using SimplePath.
- `a4lookup jsonata` — evaluate expressions using Lookup's implemented JSONata subset.
- `a4lookup dev jsonata-import` — developer command to synchronize or verify upstream JSONata suite fixtures.

```bash
printf '{"names":["Ada","Grace"]}\n' | a4lookup simple-path json --raw 'names[-1]'
a4lookup simple-path yaml --strict -f config.yaml -e service.name service.port
printf '{"price":12,"qty":3}\n' | a4lookup jsonata -b vars.json '{"label": $label, "total": price * qty}'
```

#### Migrating from legacy standalone executables

The legacy standalone binaries (`json-simple-path`, `yaml-simple-path`, the
misspelled `json-simpe-path` and `yaml-simpe-path`, and `cmd/jsonata-import`)
have been removed in favour of `a4lookup`:

| Retired command | Replacement |
|---|---|
| `json-simple-path` / `json-simpe-path` | `a4lookup simple-path json` |
| `yaml-simple-path` / `yaml-simpe-path` | `a4lookup simple-path yaml` |
| `go run ./cmd/jsonata-import [verify]` | `go run ./cmd/a4lookup dev jsonata-import [--verify]` |

Note that `a4lookup` uses GNU-style long options (`--raw`, `--strict`, `--json`,
`--yaml`, `--grep`, `--count`) alongside short flags (`-r`, `-s`, `-j`, `-y`,
`-g`, `-c`, `-f`, `-e`, `-d`, `-v`, `-n`, `-0`). Pass `--` before a positional
path starting with `-`.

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

- [Getting started](docs/content/docs/getting-started.md) runs a first query.
- [Library guide](docs/content/docs/library.md) covers typed data, errors, adapters and frontends.
- [Command-line tools](docs/content/docs/cli.md) documents SimplePath from the shell.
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

See [docs/jsonata.md](docs/jsonata.md) for a minimal JSONata parser built on top
of this package.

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

Test results generated from `go test ./jsonata`. To regenerate this table accurately, run the checked-in matrix updater:

```bash
UPDATE_MATRIX=1 go test ./jsonata -run TestUpdateCompatibilityMatrix
```
*(Note: `comments/case003` is excluded because the expression depends on unsupported function-definition/recursion behavior rather than comment parsing itself being untested. The strict comments cases retain comment-specific coverage).*

| Feature Group | Passed | Failed | Unsupported |
|---|---|---|---|
| array-constructor | 16 | 10 | 0 |
| blocks | 5 | 2 | 0 |
| boolean-expresssions | 25 | 6 | 0 |
| closures | 0 | 2 | 0 |
| comments | 3 | 0 | 1 |
| comparison-operators | 40 | 8 | 0 |
| conditionals | 6 | 3 | 0 |
| context | 4 | 0 | 0 |
| descendent-operator | 0 | 17 | 0 |
| encoding | 0 | 4 | 0 |
| errors | 2 | 25 | 0 |
| fields | 8 | 0 | 0 |
| flattening | 22 | 39 | 0 |
| function-abs | 0 | 4 | 0 |
| function-append | 0 | 6 | 0 |
| function-applications | 0 | 22 | 0 |
| function-assert | 0 | 8 | 0 |
| function-average | 10 | 3 | 0 |
| function-boolean | 0 | 24 | 0 |
| function-ceil | 0 | 4 | 0 |
| function-contains | 0 | 7 | 0 |
| function-count | 14 | 0 | 0 |
| function-decodeUrl | 0 | 3 | 0 |
| function-decodeUrlComponent | 0 | 3 | 0 |
| function-distinct | 0 | 8 | 0 |
| function-each | 0 | 3 | 0 |
| function-encodeUrl | 0 | 3 | 0 |
| function-encodeUrlComponent | 0 | 3 | 0 |
| function-error | 3 | 8 | 0 |
| function-eval | 0 | 12 | 0 |
| function-exists | 0 | 25 | 0 |
| function-floor | 0 | 4 | 0 |
| function-formatBase | 0 | 8 | 0 |
| function-formatInteger | 0 | 65 | 0 |
| function-formatNumber | 0 | 37 | 0 |
| function-fromMillis | 0 | 91 | 0 |
| function-join | 0 | 12 | 0 |
| function-keys | 0 | 7 | 0 |
| function-length | 0 | 17 | 0 |
| function-lookup | 0 | 4 | 0 |
| function-lowercase | 2 | 0 | 0 |
| function-max | 23 | 4 | 0 |
| function-merge | 0 | 5 | 0 |
| function-number | 25 | 9 | 0 |
| function-pad | 0 | 11 | 0 |
| function-parseInteger | 0 | 61 | 0 |
| function-power | 0 | 7 | 0 |
| function-replace | 0 | 12 | 0 |
| function-reverse | 0 | 4 | 0 |
| function-round | 0 | 18 | 0 |
| function-shuffle | 0 | 4 | 0 |
| function-sift | 0 | 5 | 0 |
| function-signatures | 0 | 35 | 0 |
| function-sort | 0 | 11 | 0 |
| function-split | 0 | 19 | 0 |
| function-spread | 0 | 4 | 0 |
| function-sqrt | 0 | 4 | 0 |
| function-string | 14 | 16 | 0 |
| function-substring | 17 | 2 | 0 |
| function-substringAfter | 0 | 5 | 0 |
| function-substringBefore | 5 | 0 | 0 |
| function-sum | 5 | 2 | 0 |
| function-tomillis | 0 | 58 | 0 |
| function-trim | 0 | 3 | 0 |
| function-typeOf | 0 | 13 | 0 |
| function-uppercase | 2 | 0 | 0 |
| function-zip | 0 | 6 | 0 |
| higher-order-functions | 0 | 3 | 0 |
| hof-filter | 0 | 4 | 0 |
| hof-map | 0 | 10 | 0 |
| hof-reduce | 0 | 11 | 0 |
| hof-single | 0 | 11 | 0 |
| hof-zip-map | 0 | 4 | 0 |
| inclusion-operator | 9 | 0 | 0 |
| joins | 0 | 43 | 0 |
| lambdas | 0 | 13 | 0 |
| literals | 13 | 11 | 0 |
| matchers | 0 | 2 | 0 |
| missing-paths | 6 | 0 | 0 |
| multiple-array-selectors | 3 | 0 | 0 |
| null | 6 | 1 | 0 |
| numeric-operators | 14 | 5 | 0 |
| object-constructor | 7 | 20 | 0 |
| parent-operator | 0 | 44 | 0 |
| parentheses | 8 | 0 | 0 |
| partial-application | 0 | 5 | 0 |
| performance | 0 | 2 | 0 |
| predicates | 4 | 0 | 0 |
| quoted-selectors | 2 | 6 | 0 |
| range-operator | 7 | 18 | 0 |
| regex | 0 | 39 | 0 |
| simple-array-selectors | 21 | 2 | 0 |
| sorting | 0 | 21 | 0 |
| string-concat | 12 | 0 | 0 |
| tail-recursion | 0 | 10 | 0 |
| token-conversion | 0 | 4 | 0 |
| transform | 73 | 31 | 0 |
| transforms | 0 | 15 | 0 |
| variables | 13 | 0 | 0 |
| wildcards | 0 | 10 | 0 |