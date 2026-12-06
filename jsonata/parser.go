package jsonata

import (
	"fmt"
	"strconv"
	"strings"
)

// Parse converts a JSONata expression into an AST.
func Parse(expr string) (*AST, error) {
	p := &parser{s: expr}
	node, err := p.parseExpression()
	if err != nil {
		return nil, err
	}

	if err := p.consumeWhitespace(); err != nil {
		return nil, err
	}
	if p.i < len(p.s) {
		return nil, fmt.Errorf("unexpected token at position %d: %c", p.i, p.s[p.i])
	}

	return &AST{Node: node}, nil
}

type parser struct {
	s        string
	i        int
	bindings int
}

// Precedence levels:
// 1. Or
// 2. And
// 3. Comparison
// 4. String Concat (&)
// 5. Additive (+, -)
// 6. Multiplicative (*, /, %)
// 7. Term (path, literal, parens)

func (p *parser) parseExpression() (Node, error) {
	if err := p.consumeWhitespace(); err != nil {
		return nil, err
	}
	start := p.i
	left, err := p.parseConditional()
	if err != nil || !p.checkStr(":=") {
		return left, err
	}
	target, ok := left.(*PathNode)
	if !ok || p.s[start] != '$' || len(target.Steps) != 1 || target.Steps[0].Variable == "" ||
		target.Steps[0].Variable == "$" || target.Steps[0].Index != nil || target.Steps[0].Filter != nil {
		return nil, fmt.Errorf("S0212: assignment requires a variable at position %d", p.i)
	}
	p.i += 2
	p.bindings++
	value, err := p.parseExpression()
	if err != nil {
		return nil, err
	}
	return &AssignmentNode{Name: target.Steps[0].Variable, Value: value}, nil
}

func (p *parser) parseConditional() (Node, error) {
	test, err := p.parseOr()
	if err != nil || p.peek() != '?' {
		return test, err
	}
	p.i++
	then, err := p.parseExpression()
	if err != nil {
		return nil, err
	}
	node := &ConditionalNode{Test: test, Then: then}
	if p.peek() == ':' && !p.checkStr(":=") {
		p.i++
		node.Else, err = p.parseExpression()
		if err != nil {
			return nil, err
		}
	}
	return node, nil
}

func (p *parser) parseOr() (Node, error) {
	lhs, err := p.parseAnd()
	if err != nil {
		return nil, err
	}

	if err := p.consumeWhitespace(); err != nil {
		return nil, err
	}

	for p.checkKeyword("or") {
		p.i += 2
		rhs, err := p.parseAnd()
		if err != nil {
			return nil, err
		}
		lhs = &BinaryNode{
			Operator: "or",
			Left:     lhs,
			Right:    rhs,
		}
		if err := p.consumeWhitespace(); err != nil {
			return nil, err
		}
	}
	return lhs, nil
}

func (p *parser) parseAnd() (Node, error) {
	lhs, err := p.parseComparison()
	if err != nil {
		return nil, err
	}

	if err := p.consumeWhitespace(); err != nil {
		return nil, err
	}

	for p.checkKeyword("and") {
		p.i += 3
		rhs, err := p.parseComparison()
		if err != nil {
			return nil, err
		}
		lhs = &BinaryNode{
			Operator: "and",
			Left:     lhs,
			Right:    rhs,
		}
		if err := p.consumeWhitespace(); err != nil {
			return nil, err
		}
	}
	return lhs, nil
}

func (p *parser) parseComparison() (Node, error) {
	lhs, err := p.parseStringConcat()
	if err != nil {
		return nil, err
	}

	if err := p.consumeWhitespace(); err != nil {
		return nil, err
	}

	op := ""
	if p.checkStr("!=") {
		op = "!="
		p.i += 2
	} else if p.checkStr(">=") {
		op = ">="
		p.i += 2
	} else if p.checkStr("<=") {
		op = "<="
		p.i += 2
	} else if p.checkStr("=") {
		op = "="
		p.i += 1
	} else if p.checkStr(">") {
		op = ">"
		p.i += 1
	} else if p.checkStr("<") {
		op = "<"
		p.i += 1
	} else if p.checkKeyword("in") {
		op = "in"
		p.i += 2
	}

	if op != "" {
		rhs, err := p.parseStringConcat()
		if err != nil {
			return nil, err
		}
		lhs = &BinaryNode{
			Operator: op,
			Left:     lhs,
			Right:    rhs,
		}
	}
	return lhs, nil
}

func (p *parser) parseStringConcat() (Node, error) {
	lhs, err := p.parseRange()
	if err != nil {
		return nil, err
	}

	if err := p.consumeWhitespace(); err != nil {
		return nil, err
	}

	for p.peek() == '&' {
		p.i++ // consume '&'
		rhs, err := p.parseRange()
		if err != nil {
			return nil, err
		}
		lhs = &BinaryNode{
			Operator: "&",
			Left:     lhs,
			Right:    rhs,
		}
		if err := p.consumeWhitespace(); err != nil {
			return nil, err
		}
	}

	return lhs, nil
}

func (p *parser) parseRange() (Node, error) {
	lhs, err := p.parseAdditive()
	if err != nil {
		return nil, err
	}

	if err := p.consumeWhitespace(); err != nil {
		return nil, err
	}

	for p.checkStr("..") {
		p.i += 2
		rhs, err := p.parseAdditive()
		if err != nil {
			return nil, err
		}
		lhs = &BinaryNode{
			Operator: "..",
			Left:     lhs,
			Right:    rhs,
		}
		if err := p.consumeWhitespace(); err != nil {
			return nil, err
		}
	}
	return lhs, nil
}

func (p *parser) parseAdditive() (Node, error) {
	lhs, err := p.parseMultiplicative()
	if err != nil {
		return nil, err
	}

	if err := p.consumeWhitespace(); err != nil {
		return nil, err
	}

	for p.peek() == '+' || p.peek() == '-' {
		op := string(p.peek())
		p.i++ // consume '+' or '-'
		rhs, err := p.parseMultiplicative()
		if err != nil {
			return nil, err
		}
		lhs = &BinaryNode{
			Operator: op,
			Left:     lhs,
			Right:    rhs,
		}
		if err := p.consumeWhitespace(); err != nil {
			return nil, err
		}
	}

	return lhs, nil
}

func (p *parser) parseMultiplicative() (Node, error) {
	lhs, err := p.parseTerm()
	if err != nil {
		return nil, err
	}

	if err := p.consumeWhitespace(); err != nil {
		return nil, err
	}

	for p.peek() == '*' || p.peek() == '/' || p.peek() == '%' {
		op := string(p.peek())
		p.i++
		rhs, err := p.parseTerm()
		if err != nil {
			return nil, err
		}
		lhs = &BinaryNode{
			Operator: op,
			Left:     lhs,
			Right:    rhs,
		}
		if err := p.consumeWhitespace(); err != nil {
			return nil, err
		}
	}

	return lhs, nil
}

func (p *parser) parsePrimary() (Node, bool, error) {
	// Literals: true, false, null
	if p.checkKeyword("true") {
		p.i += 4
		return &LiteralNode{Value: true}, true, nil
	}
	if p.checkKeyword("false") {
		p.i += 5
		return &LiteralNode{Value: false}, true, nil
	}
	if p.checkKeyword("null") {
		p.i += 4
		return &LiteralNode{Value: nil}, true, nil
	}

	// Parentheses or Blocks
	if p.peek() == '(' {
		expr, err := p.parseBlock()
		return expr, true, err
	}

	// Literal: String
	if p.peek() == '"' || p.peek() == '\'' {
		val, err := p.parseValue()
		if err != nil {
			return nil, false, err
		}
		return &LiteralNode{Value: val}, true, nil
	}

	// Literal: Number
	if isDigit(p.peek()) || p.peek() == '-' {
		start := p.i
		val, err := p.parseValue()
		if err == nil {
			if f, err := strconv.ParseFloat(val, 64); err == nil {
				return &LiteralNode{Value: f}, true, nil
			}
			return &LiteralNode{Value: val}, true, nil
		}
		p.i = start
	}

	// Object Constructor `{...}`
	if p.peek() == '{' {
		p.i++ // consume {
		var properties []ObjectProperty

		for {
			if err := p.consumeWhitespace(); err != nil {
				return nil, false, err
			}
			if p.peek() == '}' {
				p.i++ // consume }
				break
			}

			// Parse key
			var key Node
			var err error

			if p.peek() == '"' || p.peek() == '\'' {
				val, err := p.parseValue()
				if err != nil {
					return nil, false, err
				}
				key = &LiteralNode{Value: val}
			} else {
				key, err = p.parseExpression()
				if err != nil {
					return nil, false, err
				}
			}

			if err := p.consumeWhitespace(); err != nil {
				return nil, false, err
			}

			if p.peek() != ':' {
				return nil, false, fmt.Errorf("expected : in object constructor")
			}
			p.i++ // consume :

			// Parse value expression
			val, err := p.parseExpression()
			if err != nil {
				return nil, false, err
			}
			properties = append(properties, ObjectProperty{Key: key, Value: val})

			if err := p.consumeWhitespace(); err != nil {
				return nil, false, err
			}

			if p.peek() == ',' {
				p.i++ // consume ,
				// Check for trailing comma
				if err := p.consumeWhitespace(); err != nil {
					return nil, false, err
				}
				if p.peek() == '}' {
					return nil, false, fmt.Errorf("trailing comma in object constructor")
				}
			} else if p.peek() != '}' {
				return nil, false, fmt.Errorf("expected , or } in object constructor")
			}
		}

		return &ObjectNode{Properties: properties}, true, nil
	}

	// Array Constructor `[...]`
	if p.peek() == '[' {
		p.i++ // consume [
		var elements []Node

		for {
			if err := p.consumeWhitespace(); err != nil {
				return nil, false, err
			}
			if p.peek() == ']' {
				p.i++ // consume ]
				break
			}

			// Parse element expression
			item, err := p.parseExpression()
			if err != nil {
				return nil, false, err
			}
			elements = append(elements, item)

			if err := p.consumeWhitespace(); err != nil {
				return nil, false, err
			}

			if p.peek() == ',' {
				p.i++ // consume ,
				// Check for trailing comma
				if err := p.consumeWhitespace(); err != nil {
					return nil, false, err
				}
				if p.peek() == ']' {
					return nil, false, fmt.Errorf("trailing comma in array constructor")
				}
			} else if p.peek() != ']' {
				return nil, false, fmt.Errorf("expected , or ] in array constructor")
			}
		}

		return &ArrayNode{Elements: elements}, true, nil
	}

	return nil, false, nil
}

func (p *parser) parseBlock() (Node, error) {
	p.i++ // consume '('
	bindings := p.bindings
	var exprs []Node
	separator := false
	for {
		if err := p.consumeWhitespace(); err != nil {
			return nil, err
		}
		if p.peek() == ')' {
			p.i++
			break
		}
		expr, err := p.parseExpression()
		if err != nil {
			return nil, err
		}
		exprs = append(exprs, expr)
		if err := p.consumeWhitespace(); err != nil {
			return nil, err
		}
		switch p.peek() {
		case ';':
			separator = true
			p.i++
		case ')':
		default:
			return nil, fmt.Errorf("expected ; or ) at position %d", p.i)
		}
	}
	// Keep the AST of plain grouping expressions stable. A group containing
	// a binding needs a new lexical scope, even with just one expression.
	if len(exprs) == 1 && !separator && p.bindings == bindings {
		return exprs[0], nil
	}
	return &BlockNode{Expressions: exprs}, nil
}

func (p *parser) parseTerm() (Node, error) {
	if err := p.consumeWhitespace(); err != nil {
		return nil, err
	}

	expr, matched, err := p.parsePrimary()
	if err != nil {
		return nil, err
	}

	if matched {
		if err := p.consumeWhitespace(); err != nil {
			return nil, err
		}

		var steps []Step
		for {
			if p.peek() == '[' {
				parsedSteps, err := p.parseBrackets(Step{})
				if err != nil {
					return nil, err
				}
				steps = append(steps, parsedSteps...)
			} else if p.peek() == '.' {
				if p.i+1 < len(p.s) && p.s[p.i+1] == '.' {
					break
				}
				p.i++
				if err := p.consumeWhitespace(); err != nil {
					return nil, err
				}
				nextSteps, err := p.parsePath()
				if err != nil {
					return nil, err
				}
				if pathNode, ok := nextSteps.(*PathNode); ok {
					steps = append(steps, pathNode.Steps...)
				}
				break
			} else {
				break
			}
		}

		if len(steps) > 0 {
			return &CompositionNode{Base: expr, Steps: steps}, nil
		}
		return expr, nil
	}

	return p.parsePath()
}

func (p *parser) parseBrackets(baseStep Step) ([]Step, error) {
	var steps []Step
	steps = append(steps, baseStep)

	for p.peek() == '[' {
		var step Step
		p.i++
		if err := p.consumeWhitespace(); err != nil {
			return steps, err
		}
		if p.peek() == ']' {
			return steps, fmt.Errorf("empty brackets")
		}

		if isDigit(p.peek()) || p.peek() == '-' {
			start := p.i
			if p.peek() == '-' {
				p.i++
			}
			for isDigit(p.peek()) {
				p.i++
			}
			numStr := p.s[start:p.i]
			if err := p.consumeWhitespace(); err != nil {
				return steps, err
			}
			if p.peek() != ']' {
				return steps, fmt.Errorf("expected ]")
			}
			p.i++

			num, err := strconv.Atoi(numStr)
			if err != nil {
				return steps, err
			}
			step.Index = &num
		} else {
			field, err := p.parseIdent()
			if err != nil {
				return steps, err
			}
			if err := p.consumeWhitespace(); err != nil {
				return steps, err
			}

			var op string
			switch p.peek() {
			case '=', '>', '<', '!':
				op = string(p.peek())
				p.i++
				if p.peek() == '=' {
					op += string(p.peek())
					p.i++
				}
			default:
				return steps, fmt.Errorf("expected operator")
			}

			if err := p.consumeWhitespace(); err != nil {
				return steps, err
			}
			val, err := p.parseValue()
			if err != nil {
				return steps, err
			}
			if err := p.consumeWhitespace(); err != nil {
				return steps, err
			}
			if p.peek() != ']' {
				return steps, fmt.Errorf("expected ]")
			}
			p.i++

			step.Filter = &Predicate{Field: field, Operator: op, Value: val}
		}
		if err := p.consumeWhitespace(); err != nil {
			return steps, err
		}

		if len(steps) == 1 && steps[0].Index == nil && steps[0].Filter == nil {
			steps[0].Index = step.Index
			steps[0].Filter = step.Filter
		} else {
			steps = append(steps, step)
		}
	}
	return steps, nil
}

func (p *parser) parsePath() (Node, error) {
	var steps []Step

	for {
		if err := p.consumeWhitespace(); err != nil {
			return nil, err
		}

		// Refactored Loop Body:
		var step Step
		var hasStep bool

		// Try Ident
		ident, err := p.parseIdent()
		if err == nil {
			// Check for function call
			if p.peek() == '(' {
				p.i++ // consume '('
				var args []Node
				if p.peek() != ')' {
					for {
						if err := p.consumeWhitespace(); err != nil {
							return nil, err
						}
						arg, err := p.parseExpression()
						if err != nil {
							return nil, err
						}
						args = append(args, arg)
						if err := p.consumeWhitespace(); err != nil {
							return nil, err
						}
						if p.peek() == ')' {
							break
						}
						if p.peek() != ',' {
							return nil, fmt.Errorf("expected , or )")
						}
						p.i++ // consume ','
					}
				}
				p.i++ // consume ')'
				step = Step{FunctionCall: &FunctionCallNode{Name: ident, Args: args}}
			} else if len(ident) > 1 && ident[0] == '$' && ident != "$$" {
				step = Step{Variable: ident[1:]}
			} else {
				step = Step{Name: ident}
			}
			hasStep = true
		} else {
			switch p.peek() {
			case '"':
				field, err := p.parseValue()
				if err != nil {
					return nil, err
				}
				step = Step{Name: field, Quoted: true}
				hasStep = true
			case '(':
				sub, err := p.parseBlock()
				if err != nil {
					return nil, err
				}
				step = Step{SubExpr: sub}
				hasStep = true
			}
		}

		if !hasStep {
			if len(steps) > 0 {
				break
			}
			return nil, fmt.Errorf("expected identifier or (")
		}

		// Parse Brackets
		if err := p.consumeWhitespace(); err != nil {
			return nil, err
		}

		parsedSteps, err := p.parseBrackets(step)
		if err != nil {
			return nil, err
		}

		steps = append(steps, parsedSteps...)

		if p.i >= len(p.s) {
			break
		}

		if p.peek() == '.' {
			p.i++
			// Continue to next step
		} else {
			// Not a dot, break (could be & or other operator handled by caller)
			break
		}
	}

	return &PathNode{Steps: steps}, nil
}

func (p *parser) consumeWhitespace() error {
	for p.i < len(p.s) {
		c := p.s[p.i]
		if c == ' ' || c == '\t' || c == '\n' || c == '\r' {
			p.i++
			continue
		}
		if c == '/' && p.i+1 < len(p.s) && p.s[p.i+1] == '*' {
			p.i += 2
			for p.i+1 < len(p.s) && (p.s[p.i] != '*' || p.s[p.i+1] != '/') {
				p.i++
			}
			if p.i+1 >= len(p.s) {
				return fmt.Errorf("unclosed comment")
			}
			p.i += 2
			continue
		}
		break
	}
	return nil
}

func (p *parser) parseIdent() (string, error) {
	start := p.i
	for p.i < len(p.s) {
		c := p.s[p.i]
		if c == '_' || c == '$' || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (p.i > start && c >= '0' && c <= '9') {
			p.i++
			continue
		}
		break
	}
	if start == p.i {
		return "", fmt.Errorf("expected identifier at %d", start)
	}
	return p.s[start:p.i], nil
}

func (p *parser) parseValue() (string, error) {
	if p.peek() == '\'' || p.peek() == '"' {
		quote := p.s[p.i]
		p.i++
		start := p.i
		for p.i < len(p.s) && p.s[p.i] != quote {
			p.i++
		}
		if p.i >= len(p.s) {
			return "", fmt.Errorf("unterminated string")
		}
		val := p.s[start:p.i]
		p.i++ // consume closing quote
		return val, nil
	}
	start := p.i

	if p.i < len(p.s) && p.s[p.i] == '-' {
		p.i++
	}

	hasDot := false
	for p.i < len(p.s) {
		if isDigit(p.s[p.i]) {
			p.i++
		} else if p.s[p.i] == '.' {
			if p.i+1 < len(p.s) && p.s[p.i+1] == '.' {
				break
			}
			if hasDot {
				break
			}
			hasDot = true
			p.i++
		} else {
			break
		}
	}
	if start == p.i {
		return "", fmt.Errorf("expected value")
	}
	return p.s[start:p.i], nil
}

func (p *parser) peek() byte {
	if p.i >= len(p.s) {
		return 0
	}
	return p.s[p.i]
}

func isDigit(b byte) bool {
	return b >= '0' && b <= '9'
}

func (p *parser) checkKeyword(s string) bool {
	if !strings.HasPrefix(p.s[p.i:], s) {
		return false
	}
	// Check next char
	next := p.i + len(s)
	if next >= len(p.s) {
		return true
	}
	c := p.s[next]
	// ident chars: a-z, A-Z, 0-9, _, $
	if (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '_' || c == '$' {
		return false
	}
	return true
}

func (p *parser) checkStr(s string) bool {
	return strings.HasPrefix(p.s[p.i:], s)
}
