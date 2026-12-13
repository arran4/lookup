package jsonata

import (
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"testing"
)

func TestArrayConstructor(t *testing.T) {
	tests := []struct {
		name    string
		expr    string
		wantErr bool
	}{
		{"empty array", `[]`, false},
		{"single element", `[1]`, false},
		{"multiple elements", `[1, 2]`, false},
		{"nested array", `[[1], 2]`, false},
		{"arithmetic expression", `[1 + 2, 4]`, false},
		{"field paths", `[foo, bar]`, false},
		{"nested expression", `[[foo], bar]`, false},
		{"malformed comma", `[1,,2]`, true},
		{"malformed brackets", `[1,2`, true},
		{"trailing comma", `[1,]`, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ast, err := Parse(tt.expr)
			if tt.wantErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
				require.NotNil(t, ast)
			}
		})
	}
}

func TestParseObjectConstructor(t *testing.T) {
	tests := []struct {
		name    string
		expr    string
		wantErr bool
	}{
		{"empty object", `{}`, false},
		{"single property string key", `{"key": "value"}`, false},
		{"single property ident key", `{key: "value"}`, false},
		{"multiple properties", `{"one": 1, "two": 2}`, false},
		{"nested object", `{"one": 1, "two": {"three": 3, "four": "4"}}`, false},
		{"array in object", `{"one": 1, "two": [3, "four"]}`, false},
		{"malformed comma", `{"one": 1,,}`, true},
		{"trailing comma", `{"one": 1,}`, true},
		{"missing colon", `{"one" 1}`, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ast, err := Parse(tt.expr)
			if tt.wantErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
				require.NotNil(t, ast)
			}
		})
	}
}

func TestVariables(t *testing.T) {
	tests := []struct {
		name    string
		expr    string
		wantErr bool
	}{
		{"simple variable", `$var`, false},
		{"variable with field", `$var.foo`, false},
		{"variable with index", `$var[1]`, false},
		{"just dollar sign", `$`, false},
		{"function call with dollar", `$func(1)`, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ast, err := Parse(tt.expr)
			if tt.wantErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
				require.NotNil(t, ast)
			}
		})
	}
}

func TestComments(t *testing.T) {
	tests := []struct {
		name    string
		expr    string
		wantErr bool
		errMsg  string
	}{
		{
			name: "Simple comment before identifier",
			expr: "/* comment */ foo",
		},
		{
			name: "Comment between identifiers",
			expr: "foo /* comment */ . bar",
		},
		{
			name: "Comment inside brackets",
			expr: "foo[ /* comment */ 0 /* comment */ ]",
		},
		{
			name: "Multiline comment",
			expr: "/* \n comment \n */ foo",
		},
		{
			name:    "Unclosed comment",
			expr:    "/* unclosed comment",
			wantErr: true,
			errMsg:  "unclosed comment",
		},
		{
			name:    "Unclosed comment with content",
			expr:    "foo /* unclosed",
			wantErr: true,
			errMsg:  "unclosed comment",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Parse(tt.expr)
			if tt.wantErr {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.errMsg)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestParseFunctionCalls(t *testing.T) {
	tests := []struct {
		name     string
		expr     string
		expected *AST
		wantErr  bool
	}{
		{
			name: "Simple function call no args",
			expr: "foo()",
			expected: &AST{
				Node: &PathNode{
					Steps: []Step{
						{
							FunctionCall: &FunctionCallNode{
								Name: "foo",
								Args: nil,
							},
						},
					},
				},
			},
		},
		{
			name: "Function call one arg",
			expr: "foo(1)",
			expected: &AST{
				Node: &PathNode{
					Steps: []Step{
						{
							FunctionCall: &FunctionCallNode{
								Name: "foo",
								Args: []Node{
									&LiteralNode{Value: float64(1)},
								},
							},
						},
					},
				},
			},
		},
		{
			name: "Function call multiple args",
			expr: "foo(1, 'bar')",
			expected: &AST{
				Node: &PathNode{
					Steps: []Step{
						{
							FunctionCall: &FunctionCallNode{
								Name: "foo",
								Args: []Node{
									&LiteralNode{Value: float64(1)},
									&LiteralNode{Value: "bar"},
								},
							},
						},
					},
				},
			},
		},
		{
			name: "Nested function calls",
			expr: "foo(bar(1))",
			expected: &AST{
				Node: &PathNode{
					Steps: []Step{
						{
							FunctionCall: &FunctionCallNode{
								Name: "foo",
								Args: []Node{
									&PathNode{
										Steps: []Step{
											{
												FunctionCall: &FunctionCallNode{
													Name: "bar",
													Args: []Node{
														&LiteralNode{Value: float64(1)},
													},
												},
											},
										},
									},
								},
							},
						},
					},
				},
			},
		},
		{
			name: "Function call in path",
			expr: "foo.bar(1)",
			expected: &AST{
				Node: &PathNode{
					Steps: []Step{
						{Name: "foo"},
						{
							FunctionCall: &FunctionCallNode{
								Name: "bar",
								Args: []Node{
									&LiteralNode{Value: float64(1)},
								},
							},
						},
					},
				},
			},
		},
		{
			name:    "Unclosed parenthesis",
			expr:    "foo(",
			wantErr: true,
		},
		{
			name:    "Missing closing parenthesis after arg",
			expr:    "foo(1",
			wantErr: true,
		},
		{
			name:    "Missing comma",
			expr:    "foo(1 2)",
			wantErr: true,
		},
		{
			name:    "Trailing comma",
			expr:    "foo(1,)",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Parse(tt.expr)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.expected, got)
			}
		})
	}
}

func TestParseCommentsLowerLevel(t *testing.T) {
	tests := []struct {
		name    string
		expr    string
		wantErr bool
	}{
		{
			name: "Comment at start",
			expr: "/* comment */ foo",
		},
		{
			name: "Comment in function call",
			expr: "foo( /* comment */ 1)",
		},
		{
			name:    "Unclosed comment error propagation",
			expr:    "foo /* unclosed",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Parse(tt.expr)
			if tt.wantErr {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), "unclosed comment")
			} else {
				assert.NoError(t, err)
			}
		})
	}
}
