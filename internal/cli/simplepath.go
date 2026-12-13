package cli

import (
	"errors"
	"fmt"
	"io"
	"regexp"

	"github.com/arran4/lookup"
)

// SimplePathOptions configures SimplePath CLI query execution.
type SimplePathOptions struct {
	InputFormat string
	Files       []string
	Expressions []string
	Paths       []string
	Delimiter   string
	NullDelim   bool
	JSONOut     bool
	YAMLOut     bool
	RawOut      bool
	Grep        string
	Invert      bool
	Number      bool
	CountOnly   bool
	Strict      bool
	Seen        map[string]bool
}

// RunSimplePath executes SimplePath queries across one or more JSON or YAML input streams.
func RunSimplePath(stdin io.Reader, stdout io.Writer, opts SimplePathOptions) error {
	queries := make([]string, 0, len(opts.Expressions)+len(opts.Paths))
	queries = append(queries, opts.Expressions...)
	queries = append(queries, opts.Paths...)

	outFlags := 0
	if opts.JSONOut {
		outFlags++
	}
	if opts.YAMLOut {
		outFlags++
	}
	if opts.RawOut {
		outFlags++
	}
	if opts.Strict && outFlags > 1 {
		return fmt.Errorf("conflicting output flags: --json, --yaml, and --raw are mutually exclusive in strict mode")
	}
	if len(queries) == 0 {
		return fmt.Errorf("no query provided: pass -e/--expr or one or more positional path arguments")
	}

	compiled := make([]*lookup.Relator, len(queries))
	for i, q := range queries {
		if opts.Strict {
			rel, err := lookup.CompileSimplePath(q)
			if err != nil {
				return fmt.Errorf("compile %q: %w", q, err)
			}
			compiled[i] = rel
		} else {
			compiled[i] = lookup.ParseSimplePath(q)
		}
	}

	var re *regexp.Regexp
	if opts.Grep != "" {
		var err error
		re, err = regexp.Compile(opts.Grep)
		if err != nil {
			return fmt.Errorf("invalid regex: %w", err)
		}
	}

	outFormat := "json"
	if opts.InputFormat == "yaml" {
		outFormat = "yaml"
	}
	switch {
	case opts.RawOut:
		outFormat = "raw"
	case opts.JSONOut:
		outFormat = "json"
	case opts.YAMLOut:
		outFormat = "yaml"
	}

	delim := resolveDelimiter(opts.Delimiter, opts.NullDelim, opts.Seen)

	streams, cleanup, err := openInputStreams(opts.Files, stdin)
	if err != nil {
		return err
	}
	defer cleanup()

	index := 0
	count := 0
	first := true

	for _, stream := range streams {
		dec, err := newDocumentDecoder(stream.reader, opts.InputFormat, false)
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
				return fmt.Errorf("decode %s (%s): %w", opts.InputFormat, stream.name, err)
			}

			root := lookup.Reflect(doc)
			for _, q := range compiled {
				res := q.Run(lookup.NewScope(nil, root))
				if res == nil {
					if opts.Strict {
						return fmt.Errorf("nil result")
					}
					continue
				}
				if inv, ok := res.(*lookup.Invalidor); ok {
					if opts.Strict {
						return fmt.Errorf("evaluation error: %w", inv)
					}
					continue
				}

				val := res.Raw()
				if re != nil {
					matched := re.MatchString(fmt.Sprint(val))
					if opts.Invert {
						matched = !matched
					}
					if !matched {
						continue
					}
				}
				count++
				if opts.CountOnly {
					continue
				}
				encoded, err := formatValue(val, outFormat)
				if err != nil {
					return err
				}
				if !first {
					if _, err := fmt.Fprint(stdout, delim); err != nil {
						return err
					}
				}
				first = false
				if opts.Number {
					if _, err := fmt.Fprintf(stdout, "%d:", index); err != nil {
						return err
					}
				}
				if _, err := fmt.Fprint(stdout, encoded); err != nil {
					return err
				}
				index++
			}
		}
	}

	if opts.CountOnly {
		if _, err := fmt.Fprintln(stdout, count); err != nil {
			return err
		}
		return nil
	}
	if !first {
		if _, err := fmt.Fprint(stdout, "\n"); err != nil {
			return err
		}
	}
	return nil
}
