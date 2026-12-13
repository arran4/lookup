package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/arran4/go-evaluator"
	"github.com/arran4/lookup"
	"github.com/arran4/lookup/jsonata"
)

// JSONataOptions configures JSONata CLI query execution.
type JSONataOptions struct {
	Files         []string
	InputFormat   string
	ExprFiles     []string
	Expressions   []string
	Args          []string
	BindingsFile  string
	BindStrings   []string
	BindJSON      []string
	NullInput     bool
	Slurp         bool
	OutputFormat  string
	Delimiter     string
	NullDelim     bool
	UndefinedMode string
	Seen          map[string]bool
}

// RunJSONata compiles and evaluates JSONata expressions against input documents.
func RunJSONata(stdin io.Reader, stdout io.Writer, opts JSONataOptions) error {
	inputFormat := strings.ToLower(opts.InputFormat)
	if inputFormat == "" {
		inputFormat = "json"
	}
	if inputFormat != "json" && inputFormat != "yaml" {
		return fmt.Errorf("unsupported input format %q (expected json or yaml)", opts.InputFormat)
	}

	outputFormat := strings.ToLower(opts.OutputFormat)
	if outputFormat == "" {
		outputFormat = "json"
	}
	if _, err := formatValue(nil, outputFormat); err != nil {
		return err
	}

	undefinedMode := strings.ToLower(opts.UndefinedMode)
	if undefinedMode == "" {
		undefinedMode = "omit"
	}
	switch undefinedMode {
	case "omit", "null", "error":
	default:
		return fmt.Errorf("unsupported --undefined mode %q (expected omit, null, or error)", opts.UndefinedMode)
	}

	if opts.NullInput && opts.Slurp {
		return fmt.Errorf("--null-input and --slurp cannot be used together")
	}
	if opts.NullInput && len(opts.Files) > 0 {
		return fmt.Errorf("--null-input cannot be combined with --file")
	}

	exprs, err := collectJSONataExpressions(opts)
	if err != nil {
		return err
	}
	if len(exprs) == 0 {
		return fmt.Errorf("provide a JSONata expression as an argument, with -e/--expr, or with -E/--expr-file")
	}

	runners := make([]lookup.Runner, len(exprs))
	for i, expr := range exprs {
		ast, err := jsonata.Parse(expr)
		if err != nil {
			return fmt.Errorf("parse %q: %w", expr, err)
		}
		runners[i] = jsonata.Compile(ast)
	}

	vars, err := loadJSONataBindings(opts.BindingsFile, opts.BindStrings, opts.BindJSON)
	if err != nil {
		return err
	}
	ctx := &evaluator.Context{
		Functions: jsonata.GetStandardFunctions(),
		Variables: vars,
	}

	delim := resolveDelimiter(opts.Delimiter, opts.NullDelim, opts.Seen)
	wroteAny := false
	emit := func(expr string, result lookup.Pathor) error {
		if inv, ok := result.(*lookup.Invalidor); ok {
			return fmt.Errorf("evaluate %q: %w", expr, inv)
		}
		raw := result.Raw()
		if _, isUndefined := raw.(jsonata.Undefined); isUndefined {
			switch undefinedMode {
			case "omit":
				return nil
			case "null":
				raw = nil
			case "error":
				return fmt.Errorf("evaluate %q: result is undefined", expr)
			}
		}
		encoded, err := formatValue(raw, outputFormat)
		if err != nil {
			return err
		}
		if wroteAny {
			if _, err := fmt.Fprint(stdout, delim); err != nil {
				return err
			}
		}
		wroteAny = true
		_, err = fmt.Fprint(stdout, encoded)
		return err
	}

	if opts.NullInput {
		scope := lookup.NewScopeWithContext(nil, lookup.Reflect(jsonata.Undefined{}), ctx)
		for i, runner := range runners {
			if err := emit(exprs[i], runner.Run(scope)); err != nil {
				return err
			}
		}
	} else {
		streams, cleanup, err := openInputStreams(opts.Files, stdin)
		if err != nil {
			return err
		}
		defer cleanup()

		if opts.Slurp {
			docs, err := decodeAllDocuments(streams, inputFormat, true)
			if err != nil {
				return err
			}
			if docs == nil {
				docs = []interface{}{}
			}
			scope := lookup.NewScopeWithContext(nil, lookup.Reflect(docs), ctx)
			for i, runner := range runners {
				if err := emit(exprs[i], runner.Run(scope)); err != nil {
					return err
				}
			}
		} else {
			for _, stream := range streams {
				dec, err := newDocumentDecoder(stream.reader, inputFormat, true)
				if err != nil {
					return err
				}
				for {
					var doc interface{}
					err := dec.Decode(&doc)
					if errors.Is(err, io.EOF) {
						break
					}
					if err != nil {
						return fmt.Errorf("decode %s input (%s): %w", inputFormat, stream.name, err)
					}
					scope := lookup.NewScopeWithContext(nil, lookup.Reflect(doc), ctx)
					for i, runner := range runners {
						if err := emit(exprs[i], runner.Run(scope)); err != nil {
							return err
						}
					}
				}
			}
		}
	}

	if wroteAny {
		if _, err := fmt.Fprint(stdout, "\n"); err != nil {
			return err
		}
	}
	return nil
}

func collectJSONataExpressions(opts JSONataOptions) ([]string, error) {
	exprs := make([]string, 0, len(opts.ExprFiles)+len(opts.Expressions)+len(opts.Args))
	for _, path := range opts.ExprFiles {
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, fmt.Errorf("read expression file %s: %w", path, err)
		}
		text := string(data)
		if strings.TrimSpace(text) == "" {
			return nil, fmt.Errorf("expression file %s is empty", path)
		}
		exprs = append(exprs, text)
	}
	exprs = append(exprs, opts.Expressions...)
	exprs = append(exprs, opts.Args...)
	return exprs, nil
}

func loadJSONataBindings(file string, stringBindings, jsonBindings []string) (map[string]interface{}, error) {
	vars := make(map[string]interface{})
	if file != "" {
		f, err := os.Open(file)
		if err != nil {
			return nil, fmt.Errorf("open bindings: %w", err)
		}
		defer func() { _ = f.Close() }()
		dec := json.NewDecoder(f)
		dec.UseNumber()
		var loaded map[string]interface{}
		if err := dec.Decode(&loaded); err != nil {
			return nil, fmt.Errorf("decode bindings: %w", err)
		}
		if loaded == nil {
			return nil, fmt.Errorf("bindings must be a JSON object")
		}
		var extra json.RawMessage
		if err := dec.Decode(&extra); !errors.Is(err, io.EOF) {
			return nil, fmt.Errorf("bindings must contain exactly one JSON object")
		}
		for k, v := range loaded {
			vars[strings.TrimPrefix(k, "$")] = v
		}
	}

	for _, raw := range stringBindings {
		name, val, err := splitBinding(raw)
		if err != nil {
			return nil, fmt.Errorf("invalid --bind %q: %w", raw, err)
		}
		vars[name] = val
	}

	for _, raw := range jsonBindings {
		name, valText, err := splitBinding(raw)
		if err != nil {
			return nil, fmt.Errorf("invalid --bind-json %q: %w", raw, err)
		}
		dec := json.NewDecoder(strings.NewReader(valText))
		dec.UseNumber()
		var val interface{}
		if err := dec.Decode(&val); err != nil {
			return nil, fmt.Errorf("invalid --bind-json %q: %w", raw, err)
		}
		var extra json.RawMessage
		if err := dec.Decode(&extra); !errors.Is(err, io.EOF) {
			return nil, fmt.Errorf("invalid --bind-json %q: trailing tokens after JSON value", raw)
		}
		vars[name] = val
	}

	if len(vars) == 0 {
		return nil, nil
	}
	return vars, nil
}

func splitBinding(raw string) (string, string, error) {
	name, value, ok := strings.Cut(raw, "=")
	if !ok {
		return "", "", fmt.Errorf("expected name=value")
	}
	name = strings.TrimPrefix(strings.TrimSpace(name), "$")
	if name == "" {
		return "", "", fmt.Errorf("missing variable name before '='")
	}
	return name, value, nil
}
