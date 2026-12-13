package lookup_test

import (
	"context"
	"errors"
	"fmt"
	"log"

	"github.com/arran4/go-evaluator"
	"github.com/arran4/lookup"
	"github.com/arran4/lookup/jsonata"
)

func ExampleQuerySimplePath() {
	data := map[string]interface{}{
		"service": map[string]interface{}{
			"ports": []int{8080, 8443},
		},
	}

	port, err := lookup.QuerySimplePath(data, "service.ports[-1]").AsInt()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(port)
	// Output: 8443
}

func ExampleCompileSimplePath() {
	query, err := lookup.CompileSimplePath("User.Name")
	if err != nil {
		log.Fatal(err)
	}

	inputs := []interface{}{
		map[string]interface{}{"User": map[string]string{"Name": "Ada"}},
		struct{ User struct{ Name string } }{User: struct{ Name string }{Name: "Grace"}},
	}
	for _, in := range inputs {
		name, err := query.Run(lookup.NewScope(nil, lookup.Reflect(in))).AsString()
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(name)
	}
	// Output:
	// Ada
	// Grace
}

type exampleBookAdapter struct {
	title  string
	secret string
}

func (b exampleBookAdapter) Get(field string) (interface{}, error) {
	if field == "title" {
		return lookup.Reflect(b.title), nil
	}
	return nil, lookup.ErrNoSuchPath
}

func (b exampleBookAdapter) Raw() interface{} {
	return map[string]string{"title": b.title}
}

func ExampleNewInterfaceor() {
	root := lookup.NewInterfaceor(exampleBookAdapter{
		title:  "Gödel, Escher, Bach",
		secret: "internal-only",
	})

	title, err := root.Find("title").AsString()
	if err != nil {
		log.Fatal(err)
	}
	missing := root.Find("secret")
	fmt.Println(title, errors.Is(missing.(*lookup.Invalidor), lookup.ErrNoSuchPath))
	// Output: Gödel, Escher, Bach true
}

type exampleLazyLog struct {
	total   int64
	fetches int
}

func (l *exampleLazyLog) CollectionLength(context.Context) (int64, bool, error) {
	return l.total, true, nil
}

func (l *exampleLazyLog) IndexAt(_ context.Context, index int64) (lookup.Pathor, error) {
	l.fetches++
	if index < 0 || index >= l.total {
		return nil, lookup.ErrIndexOutOfRange
	}
	return lookup.Reflect(fmt.Sprintf("entry-%d", index)), nil
}

func (*exampleLazyLog) Get(string) (interface{}, error) { return nil, lookup.ErrNoSuchPath }
func (*exampleLazyLog) Raw() interface{}                { return nil }

func ExampleIndexedCollection() {
	logs := &exampleLazyLog{total: 1000}
	root := lookup.NewInterfaceor(logs)

	last, err := lookup.QuerySimplePath(root, "[-1]").AsString()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%s (fetches=%d)\n", last, logs.fetches)
	// Output: entry-999 (fetches=1)
}

func ExampleInvalidor() {
	logs := &exampleLazyLog{total: 2}
	root := lookup.NewInterfaceor(logs)

	missing := lookup.QuerySimplePath(root, "missing")
	outOfRange := lookup.QuerySimplePath(root, "[5]")
	fmt.Println(errors.Is(missing.(*lookup.Invalidor), lookup.ErrNoSuchPath))
	fmt.Println(errors.Is(outOfRange.(*lookup.Invalidor), lookup.ErrIndexOutOfRange))
	// Output:
	// true
	// true
}

func ExampleWithExecutionContext() {
	logs := &exampleLazyLog{total: 10}
	root := lookup.NewInterfaceor(logs)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	runner := lookup.WithExecutionContext(ctx, lookup.ParseSimplePath("[0]"))
	res := runner.Run(lookup.NewScope(nil, root))
	fmt.Println(errors.Is(res.(*lookup.Invalidor), context.Canceled))
	// Output: true
}

func Example_jsonata() {
	// 1. Data
	data := map[string]interface{}{
		"Account": map[string]interface{}{
			"Name":    "Firefly",
			"Balance": 100.50,
		},
	}

	// 2. Compile JSONata expression
	// This uses the lookups JSONata compiler which binds functions at parse time.
	ast, err := jsonata.Parse("Account.Name")
	if err != nil {
		log.Fatal(err)
	}
	q := jsonata.Compile(ast)

	// 3. Execute
	result := q.Run(&lookup.Scope{
		Current: lookup.Reflect(data),
	})

	fmt.Println(result.Raw())
	// Output: Firefly
}

type GreetFunc struct{}

func (g *GreetFunc) Call(args ...interface{}) (interface{}, error) {
	if len(args) == 0 {
		return "Hello!", nil
	}
	name, ok := args[0].(string)
	if !ok {
		return nil, fmt.Errorf("arg 0 must be string")
	}
	return fmt.Sprintf("Hello, %s!", name), nil
}

func Example_jsonataCustomFunction() {
	// 1. Data
	data := map[string]interface{}{
		"Name": "Alice",
	}

	// 2. Parse query
	ast, err := jsonata.Parse("$greet(Name)")
	if err != nil {
		log.Fatal(err)
	}
	q := jsonata.Compile(ast)

	// 3. Use in query with a custom context
	ctx := &evaluator.Context{
		Functions: jsonata.GetStandardFunctions(),
	}
	ctx.Functions["$greet"] = &GreetFunc{}

	result := q.Run(lookup.NewScopeWithContext(nil, lookup.Reflect(data), ctx))

	fmt.Println(result.Raw())

	// Output: Hello, Alice!
}
