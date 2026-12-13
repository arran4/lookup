package jsonata_test

import (
	"fmt"
	"log"

	"github.com/arran4/go-evaluator"
	"github.com/arran4/lookup"
	"github.com/arran4/lookup/jsonata"
)

func ExampleParse() {
	ast, err := jsonata.Parse("Account.Orders[0].Product")
	if err != nil {
		log.Fatal(err)
	}
	query := jsonata.Compile(ast)

	inputs := []map[string]interface{}{
		{"Account": map[string]interface{}{"Orders": []map[string]string{{"Product": "Hat"}}}},
		{"Account": map[string]interface{}{"Orders": []map[string]string{{"Product": "Coat"}}}},
	}
	for _, input := range inputs {
		res := query.Run(lookup.NewScope(nil, lookup.Reflect(input)))
		fmt.Println(res.Raw())
	}
	// Output:
	// Hat
	// Coat
}

func ExampleCompile_bindings() {
	ast, err := jsonata.Parse(`$prefix & ": " & $string(price * qty)`)
	if err != nil {
		log.Fatal(err)
	}
	query := jsonata.Compile(ast)

	ctx := &evaluator.Context{
		Functions: jsonata.GetStandardFunctions(),
		Variables: map[string]interface{}{"prefix": "Total"},
	}
	data := map[string]interface{}{"price": 12.0, "qty": 3.0}
	res := query.Run(lookup.NewScopeWithContext(nil, lookup.Reflect(data), ctx))
	fmt.Println(res.Raw())
	// Output: Total: 36
}

type repeatFunc struct{}

func (repeatFunc) Call(args ...interface{}) (interface{}, error) {
	if len(args) != 2 {
		return nil, fmt.Errorf("expected 2 arguments")
	}
	return fmt.Sprintf("%s-%v", args[0], args[1]), nil
}

func ExampleCompile_customFunction() {
	ast, err := jsonata.Parse("$repeat(name, count)")
	if err != nil {
		log.Fatal(err)
	}
	query := jsonata.Compile(ast)

	ctx := &evaluator.Context{
		Functions: jsonata.GetStandardFunctions(),
	}
	ctx.Functions["$repeat"] = repeatFunc{}
	data := map[string]interface{}{"name": "item", "count": 2}
	res := query.Run(lookup.NewScopeWithContext(nil, lookup.Reflect(data), ctx))
	fmt.Println(res.Raw())
	// Output: item-2
}

func ExampleUndefined() {
	data := map[string]interface{}{"present": nil}
	for _, expr := range []string{"missing", "present", "1/0"} {
		ast, err := jsonata.Parse(expr)
		if err != nil {
			log.Fatal(err)
		}
		res := jsonata.Compile(ast).Run(lookup.NewScope(nil, lookup.Reflect(data)))
		if _, isErr := res.(*lookup.Invalidor); isErr {
			fmt.Println(expr, "=> error")
			continue
		}
		if _, isUndef := res.Raw().(jsonata.Undefined); isUndef {
			fmt.Println(expr, "=> undefined")
			continue
		}
		fmt.Println(expr, "=>", res.Raw())
	}
	// Output:
	// missing => undefined
	// present => <nil>
	// 1/0 => error
}

func ExampleCompile_blocksAndVariables() {
	ast, err := jsonata.Parse(`($sub := price * qty; $sub > 20 ? "high" : "low")`)
	if err != nil {
		log.Fatal(err)
	}
	query := jsonata.Compile(ast)
	data := map[string]interface{}{"price": 12.0, "qty": 2.0}
	res := query.Run(lookup.NewScope(nil, lookup.Reflect(data)))
	fmt.Println(res.Raw())
	// Output: high
}
