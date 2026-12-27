package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"math/big"
	"net/url"
	"testing"
	"time"

	validate "github.com/gookit/validate/v2"
)

type Age int
type U8 uint8
type Price float64
type Code string
type Flag bool
type Bytes []byte
type Ages []Age
type List []any

// both an own text and an own number
type Both int

func (b Both) String() string        { return "7" }
func (b Both) Int64() (int64, error) { return 9, nil }

type Level int

func (l Level) String() string { return "42" }

type Txt string

func (t Txt) String() string { return "x" + string(t) }

func show(name string, f func() any) {
	defer func() {
		if e := recover(); e != nil {
			fmt.Printf("%s\tpanic: %v\n", name, e)
		}
	}()
	fmt.Printf("%s\t%v\n", name, f())
}

func val(name string, v any, rules ...string) {
	for _, r := range rules {
		r := r
		show(name+" "+r, func() any { return validate.Val(v, r) == nil })
	}
}

func onMap(name string, v any, field, rule string) {
	show(name+" map "+field+" "+rule, func() any {
		m := validate.Map(map[string]any{"f": v})
		m.StopOnError = false
		m.StringRule(field, rule)
		ok := m.Validate()
		return fmt.Sprint(ok, " ", m.Errors.One())
	})
}

func main() {
	three := []string{"int_eq:18", "number", "numeric"}
	n, a := 18, Age(18)
	pn, pa := &n, &a

	// the sentence on int:18 and min:18
	val("Age 18", a, "int:18", "int:19", "int:1,20", "min:18", "min:19")
	// two pointer levels, plain against defined
	val("**int 18", &pn, three...)
	val("**Age 18", &pa, three...)
	// everyday values of the standard library
	val("Month 5", time.May, "int_eq:5", "int_eq:18", "number", "numeric")
	val("Weekday 0", time.Sunday, "int_eq:0", "number")
	val("Duration 18", time.Duration(18), three...)
	val("Duration 1.5s", 1500*time.Millisecond, "int_eq:1500000000", "number")
	val("Time", time.Unix(18, 0), three...)
	val("*big.Int 18", big.NewInt(18), three...)
	val("big.Int 18", *big.NewInt(18), three...)
	val("NullInt64 18", sql.NullInt64{Int64: 18, Valid: true}, three...)
	val("json.Number big", json.Number("99999999999999999999"), "int_eq:18", "number")
	val("json.Number empty", json.Number(""), "int_eq:0", "number")
	// own methods
	val("Both", Both(18), "int_eq:18", "int_eq:9", "int_eq:7", "number", "numeric")
	val("Level", Level(18), "int_eq:18", "int_eq:42", "number", "numeric")
	val("Level -18", Level(-18), "int_eq:-18", "number")
	val("Txt 18", Txt("18"), three...)
	// other kinds
	val("U8 18", U8(18), three...)
	val("Bytes 18", Bytes("18"), three...)
	val("Bytes empty", Bytes{}, "int_eq:0", "number")
	val("Ages", Ages{18}, three...)
	val("[1]Age", [1]Age{18}, three...)
	val("Flag", Flag(true), "int_eq:1", "int_eq:0", "number")
	val("Code -18", Code("-18"), "int_eq:-18", "int_eq:18", "number")
	val("Code 1e3", Code("1e3"), "int_eq:1000", "number")
	val("string 1e3", "1e3", "int_eq:1000", "number")
	val("Code 0x12", Code("0x12"), "int_eq:18", "number")
	val("Code unicode digits", Code("\u0661\u0668"), "int_eq:18", "number")
	val("string unicode digits", "\u0661\u0668", "int_eq:18", "number")
	val("Price -0", Price(0)*-1, "int_eq:0", "number")
	val("Price 18.0000001", Price(18.0000001), three...)

	// through maps, lists of interfaces, forms and nested structs
	for _, r := range three {
		onMap("Age 18", a, "f", "required|"+r)
		onMap("Age 19", Age(19), "f", "required|"+r)
		onMap("Age 0 not required", Age(0), "f", r)
		onMap("[]any Age,int", []any{Age(18), 18}, "f.*", r)
		onMap("[]any Age,nil", []any{Age(18), nil}, "f.*", r)
		onMap("[]any Age,abc", []any{Age(18), Code("abc")}, "f.*", r)
		onMap("[]*Age", []*Age{pa, nil}, "f.*", r)
		r := r
		show("form 18 "+r, func() any {
			v := validate.FromURLValues(url.Values{"f": {"18"}}).Create()
			v.StringRule("f", r)
			return v.Validate()
		})
	}
	type inner struct {
		Age Age `validate:"required|int_eq:18"`
	}
	type outer struct {
		In   inner
		List []inner
		Any  any    `validate:"number"`
		M    time.Month `validate:"int_eq:5"`
	}
	show("nested good", func() any {
		v := validate.Struct(&outer{inner{18}, []inner{{18}}, Age(3), time.May})
		return fmt.Sprint(v.Validate(), " ", v.Errors.One())
	})
	show("nested bad", func() any {
		v := validate.Struct(&outer{inner{18}, []inner{{19}}, Age(3), time.May})
		return fmt.Sprint(v.Validate(), " ", v.Errors.One())
	})

	// cost for the values that already worked
	for _, x := range []struct {
		n string
		v any
	}{{"int", 18000}, {"uint32", uint32(18000)}, {"string", "18000"}, {"json.Number", json.Number("18000")}, {"Duration", time.Duration(18000)}} {
		x := x
		show("allocs IntEqual "+x.n, func() any { return testing.AllocsPerRun(1000, func() { validate.IntEqual(x.v, 18000) }) })
		show("allocs IsNumber "+x.n, func() any { return testing.AllocsPerRun(1000, func() { validate.IsNumber(x.v) }) })
	}
}
