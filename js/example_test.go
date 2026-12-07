package js_test

import (
	"fmt"

	"github.com/bowerbird-si/laravel-go-format/js"
	"github.com/bowerbird-si/laravel-go-format/php"
)

func ExampleFrom() {
	// Strings become single-quoted JS literals with HTML-sensitive characters hex-escaped.
	strExpr, err := js.From("</script><b>O'Reilly & Co.</b>", php.JSONNone, 512)
	if err != nil {
		panic(err)
	}
	fmt.Println(strExpr)

	// Ordered PhpArray preserves key order inside JSON.parse('...').
	ordered := php.NewArray()
	ordered.Insert(php.StringKey("sort"), "created_at")
	ordered.Insert(php.StringKey("page"), 2)
	objExpr, err := js.From(ordered, php.JSONNone, 512)
	if err != nil {
		panic(err)
	}
	fmt.Println(objExpr)

	// Empty slices and scalars emit direct JavaScript literals.
	emptyExpr, err := js.From([]int{}, php.JSONNone, 512)
	if err != nil {
		panic(err)
	}
	boolExpr, err := js.From(true, php.JSONNone, 512)
	if err != nil {
		panic(err)
	}
	fmt.Println(emptyExpr, boolExpr)
	// Output:
	// '\u003C\/script\u003E\u003Cb\u003EO\u0027Reilly \u0026 Co.\u003C\/b\u003E'
	// JSON.parse('{\u0022sort\u0022:\u0022created_at\u0022,\u0022page\u0022:2}')
	// [] true
}

func ExampleFrom_slices() {
	expr, err := js.From([]string{"alpha", "beta"}, php.JSONNone, 512)
	if err != nil {
		panic(err)
	}
	fmt.Println(expr)
	// Output: JSON.parse('[\u0022alpha\u0022,\u0022beta\u0022]')
}
