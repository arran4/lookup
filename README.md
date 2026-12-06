# lookup

`lookup` is a small library that brings dynamic navigation similar to JSONPath or JSONata to native Go structures. It works with structs, maps, arrays, slices and even functions while remaining null safe. The API exposes a few simple primitives that can be composed into complex queries.

This README outlines the core concepts, shows practical examples and documents the available modifiers and data structures. Many of the examples exist as runnable Go programs under `examples/`.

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

The following short program demonstrates navigating a struct. You can run it with `go run examples/basic_example.go`.

```go
package main

import (
    "log"

    "github.com/arran4/lookup"
)

type Node struct {
    Name string
    Size int
}

func main() {
    root := &Node{Name: "root", Size: 10}
    r := lookup.Reflect(root)

    log.Printf("name = %s", r.Find("Name").Raw())
    log.Printf("size = %d", r.Find("Size").Raw())
}
```

Running the program prints:

```
name = root
size = 10
```

### JSON Example

`Json` lets you query raw JSON without fully unmarshalling it:

```go
raw := []byte(`{"name":"root","sizes":[1,2,3]}`)
r := lookup.Json(raw)
log.Printf("last size = %d", r.Find("sizes", lookup.Index("-1")).Raw())
```

### YAML Example

`Yaml` behaves the same for YAML input:

```go
raw := []byte("name: root\nsizes:\n  - 1\n  - 2\n  - 3\n")
r := lookup.Yaml(raw)
log.Printf("first size = %d", r.Find("sizes", lookup.Index(0)).Raw())
```

### Query Strings

For quick lookups the library understands a tiny query language that mirrors the
`Find` API. Paths are written using dot notation with optional array/slice
indexes in brackets. Negative indexes count from the end of the collection.
The helper `lookup.QuerySimplePath` parses the expression and runs it against your value:

```go
// Get the value of root.A.B[0].C
result := lookup.QuerySimplePath(root, "A.B[0].C").Raw()

// Last element using a negative index
last := lookup.QuerySimplePath(root, "A.B[-1].C").Raw()
```

If you need to reuse a query repeatedly you can compile it once using
`lookup.ParseSimplePath` which returns a `Relator` that can be executed on any `Pathor`.

## Modifiers

Modifiers are `Runner` implementations that transform the current scope of a lookup. They are passed to `Find` after the path name.

| Modifier | Purpose |
|----------|---------|
| `Index(i)` | Select an element from an array or slice. Supports negative indexes. |
| `Filter(r)` | Keep elements for which `r` returns true. |
| `Map(r)` | Convert each element using `r`. |
| `Contains(r)` | True if the current collection contains the result of `r`. |
| `In(r)` | True if the current value is present in the collection returned by `r`. |
| `Every(r)` | True if every element in scope matches `r` (true for empty collections). |
| `Any(r)` | True if any element in scope matches `r` (false for empty collections). |
| `Match(r)` | Proceed only if `r` evaluates to true. |
| `Default(v)` | Use `v` whenever the lookup would result in an invalid value. |
| `Error(err)` | Returns an invalid / failed result. |
| `If(c, t, o)` | Conditional modifier: When `c` is true run `t` otherwise `o`. |
| `Append(r)` | Combine the current collection with `r` preserving duplicates. |
| `Union(r)` | Combine the current collection with `r` removing duplicates. |
| `Intersection(r)` | Elements present in both the current collection and `r`. |
| `First(r)` | Return the first value matching `r`. |
| `Last(r)` | Return the last value matching `r`. |
| `Range(s, e)` | Like `Index` but returns a slice from `s` to `e`. |
| `This(p)` `Parent(p)` `Result(p)` | Relative lookups executed from different points in a query. |

See `expression.go` and `collections.go` for the full list of helpers.

## Supported Data Structures

| Input | Description |
|-------|-------------|
| **Reflector** | Uses Go reflection to navigate arbitrary structs, maps, arrays, slices and functions. Channels are not supported. |
| **Invalidor** | Indicates that the search reached an invalid path. It implements the `error` interface. |
| **Constantor** | Similar to `Invalidor` but wraps a constant value. Attempting to navigate it does not change the position. |
| **Interfaceor** | Like `Reflector` but relies on a user supplied interface to obtain children. |
| **Jsonor** | Lazy-on-first-access, followed by full decoding/caching of raw JSON. |
| **Yamlor** | Lazy-on-first-access, followed by full decoding/caching of raw YAML. |
| **Relator** | Stores a path which can be replayed. Mostly used by modifiers for relative lookups. |
| **Simpleor** | A type-switch based version of `Reflector` for a smaller set of inputs. Use `lookup.Simple` to create one. |



## Basic Lookup Behaviour

The library works by calling `Find` with field names. Arrays are expanded automatically so subsequent lookups act as map operations over the elements. Each field navigation can be followed by modifiers. For example, `Index` selects a specific element:

```go

lookup.Reflect(root).Find("Node2", lookup.Index("1")).Find("Size")
```

Here `.Find("Node2")` extracts an array and `Index("1")` picks a single element from it.

Functions with no arguments and a single return value (optionally followed by an error) can also be executed as part of a lookup.

```go
log.Printf("%s", lookup.Reflect(root).Find("Method1").Raw())
```

All usage is null-safe. When a path does not exist or an error occurs you receive an object implementing `error` which still satisfies `Pathor`:

```go
result := lookup.Reflect(root).Find("Node1").Find("DoesntExist")
if err, ok := result.(error); ok {
    panic(err)
}
```

Errors returned by functions are wrapped appropriately:

```go
result := lookup.Reflect(root).Find("Method2")
if errors.Is(result, Err1) {
    // expected error
}
```

## Advanced Usage

A runnable advanced example lives in `examples/advanced/advanced_example.go` and demonstrates combining modifiers for more complex queries:

```go
r := lookup.Reflect(root)

// Filter children by tag and fetch their names
names := r.Find("Children",
    lookup.Filter(lookup.This("Tags").Find("", lookup.Contains(lookup.Constant("groupA"))))).
    Find("Name").Raw()

// Select the largest child size
largest := r.Find("Children", lookup.Map(lookup.This("Size")), lookup.Index("-1")).Raw()

// Check if any child has the tag "groupB"
hasB := r.Find("Children",
    lookup.Any(lookup.Map(lookup.This("Tags").Find("", lookup.Contains(lookup.Constant("groupB")))))).Raw()
```

A second runnable example demonstrates the collection helpers defined in
`examples/collections/collections_example.go`:

```go
numbers := []int{1, 2, 3, 3}
r := lookup.Reflect(numbers)

union := r.Find("", lookup.Union(lookup.Array(3, 4))).Raw()
intersection := r.Find("", lookup.Intersection(lookup.Array(2, 3, 4))).Raw()
first := r.Find("", lookup.First(lookup.Equals(lookup.Constant(3)))).Raw()
last := r.Find("", lookup.Last(lookup.Equals(lookup.Constant(3)))).Raw()
slice := r.Find("", lookup.Range(1, 3)).Raw()
```

Running the example prints:

```
union: []interface{}{1, 2, 3, 4}
intersection: []interface{}{2, 3}
first 3: 3
last 3: 3
range [1:3]: []int{2, 3}
```

Run `go test ./examples/...` to execute the examples as tests.

### Custom Interface Example

You can plug your own data structures into `lookup` by implementing the
`Interface` interface. Provide `Get` to return the next element of the path and
`Raw` to expose the underlying value. A runnable demo lives in
[`examples/interfacor1`](examples/interfacor1).

```go
type MyNode struct{}

func (n *MyNode) Get(path string) (interface{}, error) { /* ... */ }
func (n *MyNode) Raw() interface{} { return n }

r := lookup.NewInterfaceor(&MyNode{})
```

## Internals - Scope

Modifiers operate with a `Scope` that tracks the current, parent and position values. Nested and sequential modifiers adjust the scope without escaping the query. Consider the following:

```go
lookup.Reflect(root).Find("Node2", lookup.Index(lookup.Constant("-1")), lookup.Index(lookup.Constant("-2"))).Find("Size", lookup.Index(lookup.Constant("-3")))
```

Given this YAML:

```yaml
Node2:
  - Sizes:
      - 1
      - 2
      - 3
  - Sizes:
      - 4
      - 5
      - 6
  - Sizes:
      - 7
      - 8
      - 9
```

During the query `Index(Constant("-1"))` sees:
* `Scope.Parent` = `[ { Sizes: [1,2,3] }, {Sizes: [4,5,6]}, {Sizes: [7,8,9]} ]`
* `Scope.Current` = `[ { Sizes: [1,2,3] }, {Sizes: [4,5,6]}, {Sizes: [7,8,9]} ]`
* `Scope.Position` = `[ { Sizes: [1,2,3] }, {Sizes: [4,5,6]}, {Sizes: [7,8,9]} ]`
* Result: `{Sizes: [7,8,9]}`

`Constant("-1")` sees the same parent, current and position but returns `-1`.

`Index(Constant("-2"))` then sees:
* `Scope.Parent` = `[ { Sizes: [1,2,3] }, {Sizes: [4,5,6]}, {Sizes: [7,8,9]} ]`
* `Scope.Current` = `{Sizes: [7,8,9]}`
* `Scope.Position` = `{Sizes: [7,8,9]}`
* Result: `8`

With other modifiers `Scope.Current` may differ from `Scope.Position`.

## Building Query Frontends

Lookup is designed to be the generic execution substrate for higher-level query languages and DSLs. It separates language-specific parsing and semantics from universal data navigation.

*   **Frontend responsibilities:** A frontend is responsible for defining its syntax, parsing rules, AST generation, and language-specific semantics (like JSONata's specialized `Undefined` or truthiness logic).
*   **Lookup responsibilities:** Lookup provides the generic execution primitives (`Runner`, `Pathor`, `Scope`), standard data structures, evaluator context plumbing, and navigation helpers.
*   **Integration:** A frontend integrates by translating its AST into a chained sequence of `lookup.Runner` implementations. When composing stages:
    *   `lookup.Chain` is used for sequential composition where the second runner evaluates against the first runner's result acting as `Position` (via `Next`), while preserving the original `Current` context.
    *   `lookup.NestChain` should be used when the next stage requires the result of the previous stage to act as *both* `Current` and `Position` via `Nest` (for hierarchical depth traversal).

For a concrete, working example of an independent frontend DSL targeting Lookup's generic runners without importing JSONata, see [`examples/frontend_proof`](examples/frontend_proof).

## Command Line Tools

Two helper binaries make navigating YAML and JSON from the shell easy. Both use
lookup's `SimplePath` syntax and share the same set of options.

### yaml-simple-path

*(Note: `yaml-simpe-path` is kept as a compatibility alias.)*

Reads one or more YAML documents and prints selected values. The interface is
inspired by classic Unix text processing tools with jq-style niceties.

```
Usage: yaml-simple-path [options] PATH [PATH ...]

Options:
  -f string   YAML file to read (default stdin)
  -e string   simple path query (can be repeated; processes multiple queries before positional paths)
  -d string   output delimiter (default "\n")
  -json       output as JSON
  -yaml       output as YAML (default)
  -raw        output raw value without formatting
  -grep str   only print results matching the regex
  -v          invert regex match
  -n          prefix results with their index
  -0          use NUL as output delimiter
  -count      only print the number of matched results
  -strict     strict mode: exit non-zero for invalid queries, missing paths, or evaluation errors
```

Example:

```bash
$ cat <<'EOF' > doc.yaml
name: foo
spec:
  replicas: 3
metadata:
  name: prod-service
EOF
$ yaml-simple-path -f doc.yaml .spec.replicas
3
```

### json-simple-path

*(Note: `json-simpe-path` is kept as a compatibility alias.)*

Operates on JSON input with the same flags. It defaults to JSON output but can
emit YAML when `-yaml` is specified.

```bash
$ cat <<'EOF' > doc.json
{"name":"foo","spec":{"replicas":3},"metadata":{"name":"prod-service"}}
EOF
$ json-simple-path -f doc.json .spec.replicas
3
```

Manual pages generated with `go-md2man` are available in the `man/` directory.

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
| array-constructor | 11 | 15 | 0 |
| blocks | 3 | 4 | 0 |
| boolean-expresssions | 25 | 6 | 0 |
| closures | 0 | 2 | 0 |
| comments | 3 | 0 | 1 |
| comparison-operators | 37 | 11 | 0 |
| conditionals | 0 | 9 | 0 |
| context | 0 | 4 | 0 |
| descendent-operator | 0 | 17 | 0 |
| encoding | 0 | 4 | 0 |
| errors | 0 | 27 | 0 |
| fields | 8 | 0 | 0 |
| flattening | 13 | 48 | 0 |
| function-abs | 0 | 4 | 0 |
| function-append | 0 | 6 | 0 |
| function-applications | 0 | 22 | 0 |
| function-assert | 0 | 8 | 0 |
| function-average | 8 | 5 | 0 |
| function-boolean | 0 | 24 | 0 |
| function-ceil | 0 | 4 | 0 |
| function-contains | 0 | 7 | 0 |
| function-count | 11 | 3 | 0 |
| function-decodeUrl | 0 | 3 | 0 |
| function-decodeUrlComponent | 0 | 3 | 0 |
| function-distinct | 0 | 8 | 0 |
| function-each | 0 | 3 | 0 |
| function-encodeUrl | 0 | 3 | 0 |
| function-encodeUrlComponent | 0 | 3 | 0 |
| function-error | 0 | 11 | 0 |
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
| function-lowercase | 0 | 2 | 0 |
| function-max | 17 | 10 | 0 |
| function-merge | 0 | 5 | 0 |
| function-number | 0 | 34 | 0 |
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
| function-string | 0 | 30 | 0 |
| function-substring | 17 | 2 | 0 |
| function-substringAfter | 0 | 5 | 0 |
| function-substringBefore | 0 | 5 | 0 |
| function-sum | 3 | 4 | 0 |
| function-tomillis | 0 | 58 | 0 |
| function-trim | 0 | 3 | 0 |
| function-typeOf | 0 | 13 | 0 |
| function-uppercase | 0 | 2 | 0 |
| function-zip | 0 | 6 | 0 |
| higher-order-functions | 0 | 3 | 0 |
| hof-filter | 0 | 4 | 0 |
| hof-map | 0 | 10 | 0 |
| hof-reduce | 0 | 11 | 0 |
| hof-single | 0 | 11 | 0 |
| hof-zip-map | 0 | 4 | 0 |
| inclusion-operator | 7 | 2 | 0 |
| joins | 0 | 43 | 0 |
| lambdas | 0 | 13 | 0 |
| literals | 13 | 11 | 0 |
| matchers | 0 | 2 | 0 |
| missing-paths | 6 | 0 | 0 |
| multiple-array-selectors | 0 | 3 | 0 |
| null | 6 | 1 | 0 |
| numeric-operators | 2 | 17 | 0 |
| object-constructor | 7 | 20 | 0 |
| parent-operator | 0 | 44 | 0 |
| parentheses | 8 | 0 | 0 |
| partial-application | 0 | 5 | 0 |
| performance | 0 | 2 | 0 |
| predicates | 3 | 1 | 0 |
| quoted-selectors | 0 | 8 | 0 |
| range-operator | 5 | 20 | 0 |
| regex | 0 | 39 | 0 |
| simple-array-selectors | 14 | 9 | 0 |
| sorting | 0 | 21 | 0 |
| string-concat | 12 | 0 | 0 |
| tail-recursion | 0 | 10 | 0 |
| token-conversion | 0 | 4 | 0 |
| transform | 35 | 69 | 0 |
| transforms | 0 | 15 | 0 |
| variables | 5 | 8 | 0 |
| wildcards | 0 | 10 | 0 |