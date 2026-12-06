package jsonata

import (
	"fmt"

	"github.com/arran4/lookup"
)

// Compile converts the AST into a lookup.Runner.
func Compile(ast *AST) lookup.Runner {
	return &jsonataRunner{inner: compileNode(ast.Node)}
}

func compileNode(node Node) lookup.Runner {
	switch n := node.(type) {
	case *PathNode:
		return compilePath(n)
	case *BinaryNode:
		return compileBinary(n)
	case *LiteralNode:
		return lookup.Constant(n.Value)
	case *FunctionCallNode:
		return compileFunctionCall(n)
	case *ArrayNode:
		return compileArray(n)
	case *ObjectNode:
		return compileObject(n)
	case *CompositionNode:
		return compileComposition(n)
	case *BlockNode:
		return compileBlock(n)
	case *ConditionalNode:
		r := &jsonataConditionalRunner{test: compileNode(n.Test), then: compileNode(n.Then)}
		if n.Else != nil {
			r.otherwise = compileNode(n.Else)
		}
		return r
	case *AssignmentNode:
		return &jsonataAssignmentRunner{name: n.Name, value: compileNode(n.Value)}
	}
	return lookup.Error(nil) // Should not happen
}

func compileObject(n *ObjectNode) lookup.Runner {
	var props []objectPropertyRunner
	for _, prop := range n.Properties {
		props = append(props, objectPropertyRunner{
			KeyRunner:   compileNode(prop.Key),
			ValueRunner: compileNode(prop.Value),
		})
	}
	return &jsonataObjectRunner{properties: props}
}

func compileArray(n *ArrayNode) lookup.Runner {
	var elements []lookup.Runner
	for _, el := range n.Elements {
		elements = append(elements, compileNode(el))
	}
	return &jsonataArrayRunner{elements: elements}
}

func compileFunctionCall(n *FunctionCallNode) lookup.Runner {
	var args []lookup.Runner
	for _, arg := range n.Args {
		args = append(args, compileNode(arg))
	}

	// Function resolution is done at runtime via Scope/Context
	return &jsonataFunctionRunner{Name: n.Name, Args: args}
}

func compileBinary(n *BinaryNode) lookup.Runner {
	left := compileNode(n.Left)
	right := compileNode(n.Right)

	switch n.Operator {
	case "and":
		return &jsonataAndRunner{left: left, right: right}
	case "or":
		return &jsonataOrRunner{left: left, right: right}
	case "..":
		return &jsonataSequenceRunner{inner: lookup.Sequence(&materializeRunner{inner: left}, &materializeRunner{inner: right})}
	case "&", "+", "-", "*", "/", "%", "=", "!=", ">", "<", ">=", "<=", "in":
		return &jsonataBinaryRunner{
			operator: n.Operator,
			left:     left,
			right:    right,
		}
	}
	// Fallback
	return lookup.Error(fmt.Errorf("unsupported binary operator: %s", n.Operator))
}

func compileComposition(n *CompositionNode) lookup.Runner {
	baseRunner := compileNode(n.Base)
	return compileSteps(baseRunner, n.Steps, true)
}

func compilePath(n *PathNode) lookup.Runner {
	return compileSteps(nil, n.Steps, false)
}

func selectorOptions(step Step, opts []lookup.Runner) []lookup.Runner {
	if step.Index != nil {
		opts = append(opts, jsonataIndexRunner{index: *step.Index})
	}
	if step.Filter != nil {
		var field lookup.Runner = lookup.This()
		if step.Filter.Field != "$" {
			field = &jsonataMapRunner{stepRunner: lookup.This(step.Filter.Field), name: step.Filter.Field}
		}
		predicate := &jsonataBinaryRunner{operator: step.Filter.Operator, left: field, right: lookup.Constant(step.Filter.Value)}
		opts = append(opts, &jsonataFilterRunner{predicate: predicate})
	}

	if step.Selector != nil {
		opts = append(opts, &jsonataFilterRunner{predicate: compileNode(step.Selector)})
	}
	return opts
}

func compileSteps(r lookup.Runner, steps []Step, isComposition bool) lookup.Runner {
	for i := 0; i < len(steps); i++ {
		step := steps[i]
		opts := selectorOptions(step, nil)
		// Adjacent selectors apply to the result of the same path step for
		// each source item, before merging that step's output across items.
		for i+1 < len(steps) {
			next := steps[i+1]
			if next.Name != "" || next.Variable != "" || next.SubExpr != nil || next.FunctionCall != nil || next.Quoted {
				break
			}
			opts = selectorOptions(next, opts)
			i++
		}
		applyOpts := func(base lookup.Runner) lookup.Runner {
			for _, opt := range opts {
				base = &jsonataChain{first: base, second: opt}
			}
			return base
		}

		if step.FunctionCall != nil {
			stepRunner := applyOpts(compileFunctionCall(step.FunctionCall))
			if r == nil {
				r = stepRunner
			} else {
				mapRunner := &jsonataMapRunner{stepRunner: stepRunner}
				if isComposition {
					r = &jsonataCompositionChain{first: r, second: mapRunner}
				} else {
					r = &jsonataChain{first: r, second: mapRunner}
				}
			}

		} else if step.SubExpr != nil {
			// SubExpression step: (expr).
			// We evaluate expr in the current context.
			// For each item in current context?
			// `foo.(a & b)`. For each `foo`, evaluate `a & b`.
			// So we wrap in MapRunner.

			subRunner := compileNode(step.SubExpr)
			stepRunner := applyOpts(subRunner)

			mapRunner := &jsonataMapRunner{
				stepRunner: stepRunner,
				name:       "",
			}

			if r == nil {
				r = mapRunner
			} else {
				if isComposition {
					r = &jsonataCompositionChain{first: r, second: mapRunner}
				} else {
					r = &jsonataChain{first: r, second: mapRunner}
				}
			}

		} else if step.Variable != "" {
			varRunner := &jsonataVariableRunner{name: step.Variable}
			stepRunner := applyOpts(varRunner)

			if r == nil {
				r = stepRunner
			} else {
				mapRunner := &jsonataMapRunner{
					stepRunner: stepRunner,
					name:       "",
				}
				if isComposition {
					r = &jsonataCompositionChain{first: r, second: mapRunner}
				} else {
					r = &jsonataChain{first: r, second: mapRunner}
				}
			}

		} else if !step.Quoted && (step.Name == "$" || step.Name == "$$") {
			var reference lookup.Runner = currentRunner{}
			if step.Name == "$$" {
				reference = rootRunner{}
			}
			stepRunner := applyOpts(reference)
			if r == nil {
				r = stepRunner
			} else {
				mapRunner := &jsonataMapRunner{stepRunner: stepRunner}
				if isComposition {
					r = &jsonataCompositionChain{first: r, second: mapRunner}
				} else {
					r = &jsonataChain{first: r, second: mapRunner}
				}
			}

		} else {
			if step.Name == "" {
				base := r
				if base == nil {
					base = currentRunner{}
				}
				r = applyOpts(base)
			} else {
				stepRunner := applyOpts(lookup.This(step.Name))

				mapRunner := &jsonataMapRunner{
					stepRunner: stepRunner,
					name:       step.Name,
				}
				if r == nil {
					r = mapRunner
				} else {
					if isComposition {
						r = &jsonataCompositionChain{first: r, second: mapRunner}
					} else {
						r = &jsonataChain{first: r, second: mapRunner}
					}
				}
			}
		}
	}
	return r
}

func compileBlock(n *BlockNode) lookup.Runner {
	var exprs []lookup.Runner
	for _, expr := range n.Expressions {
		exprs = append(exprs, compileNode(expr))
	}
	return &jsonataBlockRunner{exprs: exprs}
}
