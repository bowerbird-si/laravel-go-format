package arr_test

import (
	"errors"
	"fmt"

	format "github.com/bowerbird-si/laravel-go-format"
	"github.com/bowerbird-si/laravel-go-format/arr"
	"github.com/bowerbird-si/laravel-go-format/php"
)

func ExampleAccessible() {
	fmt.Println(arr.Accessible([]string{"a", "b"}))
	fmt.Println(arr.Accessible(map[string]int{"a": 1}))
	fmt.Println(arr.Accessible(php.NewArray("a")))
	fmt.Println(arr.Accessible(php.NewObject(php.Entry{Key: php.StringKey("a"), Value: php.Value(1)})))
	fmt.Println(arr.Accessible("scalar"))
	// Output:
	// true
	// true
	// true
	// false
	// false
}

func ExampleGet() {
	meta := php.NewArray()
	meta.Insert(php.StringKey("region"), "EU")
	meta.Insert(php.StringKey("currency"), "EUR")

	payload := php.NewArray()
	payload.Insert(php.StringKey("meta"), meta)
	payload.Insert(php.StringKey("a.b"), "literal-dot-key")

	fmt.Println(php.Strval(arr.Get(payload, "meta.region", "US")))
	fmt.Println(php.Strval(arr.Get(payload, "meta.missing", "US")))
	fmt.Println(php.Strval(arr.Get(payload, "a.b", "fallback")))
	// Output:
	// EU
	// US
	// literal-dot-key
}

func ExampleJoin() {
	out, err := arr.Join([]string{"Go", "SQL", "HTML"}, ", ")
	if err != nil {
		panic(err)
	}
	fmt.Println(out)
	// Output: Go, SQL, HTML
}

func ExampleJoinWith() {
	list, err := arr.JoinWith([]string{"Go", "SQL", "HTML"}, ", ", " and ")
	if err != nil {
		panic(err)
	}
	// A single-item slice keeps its original PhpValue type when finalGlue is set.
	single, err := arr.JoinWith([]int{42}, ", ", " and ")
	if err != nil {
		panic(err)
	}
	fmt.Println(php.Strval(list))
	fmt.Println(single.Kind() == php.KindInt, single.Interface())
	// Output:
	// Go, SQL and HTML
	// true 42
}

func ExampleJoinWithLimits() {
	tight := format.Limits{MaxOutputBytes: 8, MaxCollectionItems: 10}
	_, err := arr.JoinWithLimits([]string{"alpha", "beta", "gamma"}, ", ", " and ", tight)
	fmt.Println(errors.Is(err, format.ErrLimitExceeded))
	// Output: true
}

func ExampleCollectionJoin() {
	a := php.NewArray()
	a.Insert(php.StringKey("name"), "Desk")
	b := php.NewArray()
	b.Insert(php.StringKey("name"), "Chair")

	out, err := arr.CollectionJoin(php.NewArray(a, b), "name")
	if err != nil {
		panic(err)
	}
	fmt.Println(out)
	// Output: DeskChair
}

func ExampleCollectionJoinWith() {
	out, err := arr.CollectionJoinWith([]string{"Desk", "Chair", "Lamp"}, ", ", " and ")
	if err != nil {
		panic(err)
	}
	fmt.Println(php.Strval(out))
	// Output: Desk, Chair and Lamp
}
