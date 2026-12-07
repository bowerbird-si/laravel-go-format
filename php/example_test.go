package php_test

import (
	"fmt"

	format "github.com/bowerbird-si/laravel-go-format"
	"github.com/bowerbird-si/laravel-go-format/php"
)

func ExampleNumberFormat() {
	// PHP number_format rounds ties half-away-from-zero (unlike Go fmt.Sprintf("%.2f", 1.005)).
	a, err := php.NumberFormat(format.Float(1.005), 2)
	if err != nil {
		panic(err)
	}
	b, err := php.NumberFormatWith(format.Float(1234.5), 2, ",", " ")
	if err != nil {
		panic(err)
	}
	fmt.Println(a)
	fmt.Println(b)
	// Output:
	// 1.01
	// 1 234,50
}

func ExampleRound() {
	fmt.Println(php.Round(format.Float(2.5), 0))
	fmt.Println(php.RoundWith(format.Float(2.5), 0, php.HalfEven))
	fmt.Println(php.RoundWith(format.Float(-2.1), 0, php.TowardsZero))
	fmt.Println(php.RoundWith(format.Float(-2.1), 0, php.AwayFromZero))
	// Output:
	// 3
	// 2
	// -2
	// -3
}

func ExampleSprintf() {
	line, err := php.Sprintf("%2$s: %1$04d (%3$.1f%%)", 42, "Invoice", 21.0)
	if err != nil {
		panic(err)
	}
	fmt.Println(line)
	// Output: Invoice: 0042 (21.0%)
}

func ExampleJSONEncode() {
	ordered := php.NewArray()
	ordered.Insert(php.StringKey("title"), "Café & <Tea>")
	ordered.Insert(php.StringKey("count"), 2)

	raw, err := php.JSONEncode(ordered, php.JSONUnescapedUnicode)
	if err != nil {
		panic(err)
	}
	safe, err := php.JSONEncode(ordered, php.JSONBlade|php.JSONUnescapedUnicode)
	if err != nil {
		panic(err)
	}
	fmt.Println(raw)
	fmt.Println(safe)
	// Output:
	// {"title":"Café & <Tea>","count":2}
	// {"title":"Café \u0026 \u003CTea\u003E","count":2}
}

func ExampleJSONDecode() {
	val, err := php.JSONDecodeWith(`{"sort":"created_at","page":2}`, true, 512, php.JSONNone)
	if err != nil {
		panic(err)
	}
	sortKey, ok := php.OffsetGet(val, "sort")
	page, _ := php.OffsetGet(val, "page")
	fmt.Println(ok, php.Strval(sortKey), php.Intval(page))
	// Output: true created_at 2
}

func ExamplePregSplitWith() {
	parts, err := php.PregSplitWith("/[,;]+/", "alpha,,beta;gamma", php.SplitOptions{
		Flags: php.PREG_SPLIT_NO_EMPTY | php.PREG_SPLIT_OFFSET_CAPTURE,
	})
	if err != nil {
		panic(err)
	}
	for _, p := range parts {
		fmt.Printf("%s@%d\n", string(p.Text), p.Offset)
	}
	// Output:
	// alpha@0
	// beta@7
	// gamma@12
}

func ExampleNewArray() {
	ordered := php.NewArray()
	ordered.Insert(php.StringKey("sort"), "created_at")
	ordered.Insert(php.StringKey("page"), 2)

	for _, e := range ordered.Entries() {
		fmt.Printf("%s=%s\n", e.Key.String(), php.Strval(e.Value))
	}
	// Output:
	// sort=created_at
	// page=2
}

func ExampleHtmlspecialchars() {
	fmt.Println(php.Htmlspecialchars(`<a href="x">A & 'B'</a>`))
	fmt.Println(php.StripTags(`<p>Hello <b>world</b></p>`, "<b>"))
	fmt.Println(php.Nl2br("line 1\nline 2"))
	// Output:
	// &lt;a href=&quot;x&quot;&gt;A &amp; &#039;B&#039;&lt;/a&gt;
	// Hello <b>world</b>
	// line 1<br />
	// line 2
}

func ExampleHTTPBuildQuery() {
	params := php.NewArray()
	params.Insert(php.StringKey("sort"), "created_at")
	params.Insert(php.StringKey("q"), "café & tea")

	query, err := php.HTTPBuildQuery(params)
	if err != nil {
		panic(err)
	}
	fmt.Println(query)
	fmt.Println(php.Urlencode("a b+c"))
	fmt.Println(php.Rawurlencode("a b+c"))
	// Output:
	// sort=created_at&q=caf%C3%A9+%26+tea
	// a+b%2Bc
	// a%20b%2Bc
}

func ExampleBase64Encode() {
	encoded := php.Base64Encode("Café")
	decoded, ok := php.Base64DecodeWith(encoded, true)
	fmt.Println(encoded, ok, string(decoded))
	// Output: Q2Fmw6k= true Café
}

func ExampleNewObject() {
	obj := php.NewObject(
		php.Entry{Key: php.StringKey("id"), Value: php.Value(101)},
		php.Entry{Key: php.StringKey("status"), Value: php.Value("paid")},
	)
	raw, err := php.JSONEncode(obj, php.JSONNone)
	if err != nil {
		panic(err)
	}
	fmt.Println(raw)
	// Output: {"id":101,"status":"paid"}
}

func ExampleStrReplace() {
	out, count, err := php.StrReplace([]string{"red", "blue"}, []string{"green", "gold"}, "red sky and blue sea")
	if err != nil {
		panic(err)
	}
	fmt.Println(count, php.Strval(out))
	// Output: 2 green sky and gold sea
}

func ExampleExplode() {
	parts, err := php.Explode(",", "a,b,c,d", 3)
	if err != nil {
		panic(err)
	}
	joined, err := php.Implode(" | ", parts)
	if err != nil {
		panic(err)
	}
	fmt.Println(joined)
	// Output: a | b | c,d
}
