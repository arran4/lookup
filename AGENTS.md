# Lookup Repository Agent Guidance

## Test file organisation

- Align Go test filenames with their source files (for example, `collections_sequence_test.go` for `collections_sequence.go`, `parser_test.go` for `parser.go`, `runtime_test.go` for `runtime.go`).
- Prefer longer, cohesive test files grouped by source file over creating a separate `*_test.go` file per feature or regression.
- Keep separate files only for justified categories:
  - Benchmarks (`bench_test.go`).
  - External black-box / consumer tests (`package lookup_test`, `package jsonata_test`).
  - Runnable Go `Example*` documentation tests (`example_test.go`, `jsonata/example_test.go`).
  - Dedicated conformance or test-harness files (`jsonata/test_suite_test.go`, `jsonata/test_suite_harness_test.go`, `jsonata/generate_matrix_test.go`).
  - Explicit parity contracts (`simpleor_parity_test.go`, `type_methods_test.go`).

## JSONata test fixtures

- Keep native regression and workflow scenarios in `jsonata/testdata/scenarios/*.txtar`.
- Keep imported upstream conformance fixtures in `jsonata/testdata/test-suite/` only; do not mix native scenarios into `test-suite/` or alter `jsonata/baseline.go` counts casually.

## Verification

Run before pushing:

```sh
gofmt -l .
go vet ./...
go test -count=1 ./...
go test -race ./...
go test ./... -run '^(Example|Test.*Example)'
```
