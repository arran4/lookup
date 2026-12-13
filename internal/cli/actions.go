package cli

// A4Lookup is a command `a4lookup` -- Query JSON and YAML with SimplePath or JSONata.
//
// Query structured documents from files or standard input using Lookup's
// SimplePath expressions (`a4lookup simple-path`) or the implemented JSONata
// subset (`a4lookup jsonata`). Developer maintenance tools live under
// `a4lookup dev`.

//go:generate go run github.com/arran4/go-subcommand/cmd/gosubc@v0.0.36 generate --dir ../.. --path internal/cli --man-dir ../../man --config gosubc.mdc --timestamp=false --project-provenance=false --emit-go-generate=false --prov-version v0.0.36 --regenerate-command "go generate ./internal/cli"

import "os"

// SimplePathGroup is a command `a4lookup simple-path` -- Query JSON or YAML streams using SimplePath.
//
// Select JSON or YAML input decoding via `json` or `yaml`.

// DevGroup is a command `a4lookup dev` -- Developer maintenance commands for Lookup.

// SimplePathJSON is a subcommand `a4lookup simple-path json` -- Query JSON streams using SimplePath.
//
// Reads one or more JSON documents from files or standard input and evaluates
// each SimplePath query in order. Pass `--` before a path starting with `-`.
//
// Flags:
//
//	files: --file -f Input JSON file, repeatable (reads stdin when omitted or -)
//	expressions: --expr -e SimplePath query, repeatable
//	delimiter: --delimiter -d Output delimiter between results (defaults to newline)
//	jsonOut: --json -j Output results as JSON (default for json)
//	yamlOut: --yaml -y Output results as YAML
//	rawOut: --raw -r Output raw values without formatting
//	grep: --grep -g Only print results matching the Go regular expression
//	invert: --invert -v Invert the regex match
//	number: --number -n Prefix each printed result with its zero-based index
//	nullDelim: --null -0 Use NUL byte as output delimiter
//	countOnly: --count -c Only print the count of matched results
//	strict: --strict -s Exit non-zero on invalid queries, missing paths, or evaluation errors
//	seen: (flag presence) Explicit flag presence map
//	paths: ... Positional SimplePath queries
func SimplePathJSON(
	files []string,
	expressions []string,
	delimiter string,
	jsonOut bool,
	yamlOut bool,
	rawOut bool,
	grep string,
	invert bool,
	number bool,
	nullDelim bool,
	countOnly bool,
	strict bool,
	seen map[string]bool,
	paths ...string,
) error {
	return RunSimplePath(os.Stdin, os.Stdout, SimplePathOptions{
		InputFormat: "json",
		Files:       files,
		Expressions: expressions,
		Paths:       paths,
		Delimiter:   delimiter,
		NullDelim:   nullDelim,
		JSONOut:     jsonOut,
		YAMLOut:     yamlOut,
		RawOut:      rawOut,
		Grep:        grep,
		Invert:      invert,
		Number:      number,
		CountOnly:   countOnly,
		Strict:      strict,
		Seen:        seen,
	})
}

// SimplePathYAML is a subcommand `a4lookup simple-path yaml` -- Query YAML streams using SimplePath.
//
// Reads one or more YAML documents from files or standard input and evaluates
// each SimplePath query in order. Pass `--` before a path starting with `-`.
//
// Flags:
//
//	files: --file -f Input YAML file, repeatable (reads stdin when omitted or -)
//	expressions: --expr -e SimplePath query, repeatable
//	delimiter: --delimiter -d Output delimiter between results (defaults to newline)
//	jsonOut: --json -j Output results as JSON
//	yamlOut: --yaml -y Output results as YAML (default for yaml)
//	rawOut: --raw -r Output raw values without formatting
//	grep: --grep -g Only print results matching the Go regular expression
//	invert: --invert -v Invert the regex match
//	number: --number -n Prefix each printed result with its zero-based index
//	nullDelim: --null -0 Use NUL byte as output delimiter
//	countOnly: --count -c Only print the count of matched results
//	strict: --strict -s Exit non-zero on invalid queries, missing paths, or evaluation errors
//	seen: (flag presence) Explicit flag presence map
//	paths: ... Positional SimplePath queries
func SimplePathYAML(
	files []string,
	expressions []string,
	delimiter string,
	jsonOut bool,
	yamlOut bool,
	rawOut bool,
	grep string,
	invert bool,
	number bool,
	nullDelim bool,
	countOnly bool,
	strict bool,
	seen map[string]bool,
	paths ...string,
) error {
	return RunSimplePath(os.Stdin, os.Stdout, SimplePathOptions{
		InputFormat: "yaml",
		Files:       files,
		Expressions: expressions,
		Paths:       paths,
		Delimiter:   delimiter,
		NullDelim:   nullDelim,
		JSONOut:     jsonOut,
		YAMLOut:     yamlOut,
		RawOut:      rawOut,
		Grep:        grep,
		Invert:      invert,
		Number:      number,
		CountOnly:   countOnly,
		Strict:      strict,
		Seen:        seen,
	})
}

// JSONata is a subcommand `a4lookup jsonata` -- Evaluate JSONata expressions against JSON or YAML.
//
// Compiles one or more expressions using Lookup's implemented JSONata subset,
// preserves JSON number precision with UseNumber, distinguishes JSON null from
// undefined, and supports external bindings from files or flags.
//
// Flags:
//
//	files: --file -f Input JSON/YAML file, repeatable (reads stdin when omitted or -)
//	inputFormat: --input -i (default: "json") Input format: json or yaml
//	exprFiles: --expr-file -E Read JSONata expression from file, repeatable
//	expressions: --expr -e JSONata expression, repeatable
//	bindingsFile: --bindings -b JSON file containing external variable bindings
//	bindStrings: --bind String variable binding as name=value, repeatable
//	bindJSON: --bind-json JSON variable binding as name=json, repeatable
//	nullInput: --null-input -n Evaluate without reading input documents
//	slurp: --slurp -s Collect all input documents into a single array
//	outputFormat: --output -o (default: "json") Output format: json, pretty, yaml, or raw
//	delimiter: --delimiter -d Output delimiter between results (defaults to newline)
//	nullDelim: --null -0 Use NUL byte as output delimiter
//	undefinedMode: --undefined -u (default: "omit") Undefined handling: omit, null, or error
//	seen: (flag presence) Explicit flag presence map
//	args: ... Additional JSONata expressions
func JSONata(
	files []string,
	inputFormat string,
	exprFiles []string,
	expressions []string,
	bindingsFile string,
	bindStrings []string,
	bindJSON []string,
	nullInput bool,
	slurp bool,
	outputFormat string,
	delimiter string,
	nullDelim bool,
	undefinedMode string,
	seen map[string]bool,
	args ...string,
) error {
	return RunJSONata(os.Stdin, os.Stdout, JSONataOptions{
		Files:         files,
		InputFormat:   inputFormat,
		ExprFiles:     exprFiles,
		Expressions:   expressions,
		Args:          args,
		BindingsFile:  bindingsFile,
		BindStrings:   bindStrings,
		BindJSON:      bindJSON,
		NullInput:     nullInput,
		Slurp:         slurp,
		OutputFormat:  outputFormat,
		Delimiter:     delimiter,
		NullDelim:     nullDelim,
		UndefinedMode: undefinedMode,
		Seen:          seen,
	})
}

// DevJSONataImport is a subcommand `a4lookup dev jsonata-import` -- Import or verify upstream JSONata suite fixtures.
//
// Downloads the pinned upstream jsonata-js/jsonata test archive and synchronizes
// the txtar fixtures under jsonata/testdata/test-suite.
//
// Flags:
//
//	verify: --verify Verify checked-in fixtures without modifying files
//	outDir: --out-dir Override destination directory (defaults to jsonata/testdata/test-suite)
func DevJSONataImport(verify bool, outDir string) error {
	return runDevJSONataImport(verify, outDir)
}
