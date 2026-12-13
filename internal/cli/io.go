package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"gopkg.in/yaml.v3"
)

func resolveDelimiter(delim string, nullDelim bool, seen map[string]bool) string {
	if nullDelim {
		return "\x00"
	}
	if seen != nil && seen["delimiter"] {
		return delim
	}
	if delim != "" {
		return delim
	}
	return "\n"
}

type inputStream struct {
	name   string
	reader io.Reader
	closer io.Closer
}

func openInputStreams(files []string, stdin io.Reader) ([]inputStream, func(), error) {
	if len(files) == 0 {
		if stdin == nil {
			stdin = strings.NewReader("")
		}
		return []inputStream{{name: "-", reader: stdin}}, func() {}, nil
	}

	streams := make([]inputStream, 0, len(files))
	var closers []io.Closer
	cleanup := func() {
		for i := len(closers) - 1; i >= 0; i-- {
			_ = closers[i].Close()
		}
	}

	usedStdin := false
	for _, path := range files {
		if path == "-" {
			if usedStdin {
				cleanup()
				return nil, nil, fmt.Errorf("standard input \"-\" can only be specified once")
			}
			usedStdin = true
			r := stdin
			if r == nil {
				r = strings.NewReader("")
			}
			streams = append(streams, inputStream{name: "-", reader: r})
			continue
		}
		f, err := os.Open(path)
		if err != nil {
			cleanup()
			return nil, nil, fmt.Errorf("open %s: %w", path, err)
		}
		closers = append(closers, f)
		streams = append(streams, inputStream{name: path, reader: f, closer: f})
	}
	return streams, cleanup, nil
}

func formatValue(val interface{}, format string) (string, error) {
	switch format {
	case "raw":
		return fmt.Sprint(val), nil
	case "json":
		var buf bytes.Buffer
		enc := json.NewEncoder(&buf)
		enc.SetEscapeHTML(false)
		if err := enc.Encode(val); err != nil {
			return "", fmt.Errorf("json encode: %w", err)
		}
		return strings.TrimSuffix(buf.String(), "\n"), nil
	case "pretty":
		b, err := json.MarshalIndent(val, "", "  ")
		if err != nil {
			return "", fmt.Errorf("json encode: %w", err)
		}
		return string(b), nil
	case "yaml":
		b, err := yaml.Marshal(normalizeForYAML(val))
		if err != nil {
			return "", fmt.Errorf("yaml encode: %w", err)
		}
		return strings.TrimSuffix(string(b), "\n"), nil
	default:
		return "", fmt.Errorf("unsupported output format %q (expected json, pretty, yaml, or raw)", format)
	}
}

func normalizeForYAML(val interface{}) interface{} {
	switch v := val.(type) {
	case json.Number:
		if i, err := v.Int64(); err == nil {
			return i
		}
		if f, err := v.Float64(); err == nil {
			return f
		}
		return v.String()
	case []interface{}:
		out := make([]interface{}, len(v))
		for i, item := range v {
			out[i] = normalizeForYAML(item)
		}
		return out
	case map[string]interface{}:
		out := make(map[string]interface{}, len(v))
		for k, item := range v {
			out[k] = normalizeForYAML(item)
		}
		return out
	default:
		return val
	}
}

type documentDecoder interface {
	Decode(v interface{}) error
}

func newDocumentDecoder(r io.Reader, format string, useNumber bool) (documentDecoder, error) {
	switch strings.ToLower(format) {
	case "json":
		dec := json.NewDecoder(r)
		if useNumber {
			dec.UseNumber()
		}
		return dec, nil
	case "yaml":
		return yaml.NewDecoder(r), nil
	default:
		return nil, fmt.Errorf("unsupported input format %q (expected json or yaml)", format)
	}
}

func decodeAllDocuments(streams []inputStream, format string, useNumber bool) ([]interface{}, error) {
	var docs []interface{}
	for _, s := range streams {
		dec, err := newDocumentDecoder(s.reader, format, useNumber)
		if err != nil {
			return nil, err
		}
		for {
			var doc interface{}
			err := dec.Decode(&doc)
			if errors.Is(err, io.EOF) {
				break
			}
			if err != nil {
				return nil, fmt.Errorf("decode %s (%s): %w", format, s.name, err)
			}
			docs = append(docs, doc)
		}
	}
	return docs, nil
}
