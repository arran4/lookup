package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/arran4/go-evaluator"
	"github.com/arran4/lookup"
	"github.com/arran4/lookup/jsonata"
)

// JSONata is a subcommand `a4lookup jsonata` -- Evaluate JSONata expressions against JSON.
//
// Flags:
//
//	file: --file -f (default: "-") Input JSON stream
//	bindings: --bindings -b JSON file containing external variables
//	expressions: --expression -e JSONata expression, repeatable
//	args: ... Additional JSONata expressions
func JSONata(file io.ReadCloser, bindings string, expressions []string, args ...string) error {
	ctx := &evaluator.Context{Functions: jsonata.GetStandardFunctions()}
	if bindings != "" {
		var err error
		ctx.Variables, err = readBindings(bindings)
		if err != nil {
			return err
		}
	}
	return runJSONata(file, os.Stdout, ctx, append(expressions, args...))
}

func readBindings(path string) (map[string]interface{}, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open bindings: %w", err)
	}
	defer func() { _ = file.Close() }()
	decoder := json.NewDecoder(file)
	decoder.UseNumber()
	var bindings map[string]interface{}
	if err := decoder.Decode(&bindings); err != nil {
		return nil, fmt.Errorf("decode bindings: %w", err)
	}
	if bindings == nil {
		return nil, fmt.Errorf("bindings must be a JSON object")
	}
	var extra json.RawMessage
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		return nil, fmt.Errorf("bindings must contain exactly one JSON object")
	}
	return bindings, nil
}

func runJSONata(input io.Reader, output io.Writer, ctx *evaluator.Context, expressions []string) error {
	if len(expressions) == 0 {
		return fmt.Errorf("provide a JSONata expression as an argument or with -e")
	}
	runners := make([]lookup.Runner, len(expressions))
	for i, expr := range expressions {
		ast, err := jsonata.Parse(expr)
		if err != nil {
			return fmt.Errorf("parse %q: %w", expr, err)
		}
		runners[i] = jsonata.Compile(ast)
	}

	decoder := json.NewDecoder(input)
	decoder.UseNumber()
	encoder := json.NewEncoder(output)
	for {
		var value interface{}
		if err := decoder.Decode(&value); err != nil {
			if errors.Is(err, io.EOF) {
				return nil
			}
			return fmt.Errorf("decode JSON input: %w", err)
		}
		scope := lookup.NewScopeWithContext(nil, lookup.Reflect(value), ctx)
		for i, runner := range runners {
			result := runner.Run(scope)
			if inv, ok := result.(*lookup.Invalidor); ok {
				return fmt.Errorf("evaluate %q: %w", expressions[i], inv)
			}
			raw := result.Raw()
			if _, undefined := raw.(jsonata.Undefined); undefined {
				continue
			}
			if err := encoder.Encode(raw); err != nil {
				return fmt.Errorf("encode result: %w", err)
			}
		}
	}
}
