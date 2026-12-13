---
title: Compatibility
weight: 50
---

Choose a version from the [published releases](https://github.com/arran4/lookup/releases).
Check that release's `go.mod` for its Go toolchain requirement before pinning a
dependency.

- API documentation for each version: [pkg.go.dev/github.com/arran4/lookup](https://pkg.go.dev/github.com/arran4/lookup).
- Default-branch JSONata conformance baseline: see the matrix below.

The default branch may contain language or API additions beyond the latest
published release. Always compare against the tag and `README.md` for the
specific version you pin.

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