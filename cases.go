package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"time"

	validate "github.com/gookit/validate/v2"
)

type Age int
type Small int8
type Port uint16
type Big uint64
type Price float64
type Ratio float32
type Code string
type Flag bool
type Digits []byte
type Named struct{ N int }
type State int

func (s State) String() string { return map[State]string{1: "active", 2: "2"}[s] }

type ErrNo int

func (e ErrNo) Error() string { return "errno" }

type Cents int64

func (c Cents) Int64() (int64, error) { return int64(c), nil }

type Meters float64

func (m Meters) Float64() (float64, error) { return float64(m), nil }

type Wrap struct{ s string }

func (w Wrap) String() string { return w.s }

type PState int

func (s *PState) String() string { return "active" }

type PCents int64

func (c *PCents) Int64() (int64, error) { return int64(*c) / 100, nil }

type Alias = int
type Age2 Age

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

func main() {
	three := []string{"int_eq:18", "number", "numeric"}
	a, c, p := Age(18), Code("18"), 18
	pa := &a
	var na *Age
	var ni *int
	for _, x := range []struct {
		n string
		v any
	}{
		{"int 18", 18}, {"*int 18", &p}, {"int8 18", int8(18)}, {"uint64 18", uint64(18)}, {"uint64 max", uint64(1<<64 - 1)},
		{"int -18", -18}, {"int 0", 0}, {"float64 18", 18.0}, {"float64 18.5", 18.5}, {"float32 18", float32(18)},
		{"string 18", "18"}, {"string empty", ""}, {"string abc", "abc"}, {"string 018", "018"}, {"string +18", "+18"}, {"string ' 18 '", " 18 "},
		{"true", true}, {"nil", nil}, {"nil *int", ni}, {"[]byte 18", []byte("18")}, {"[]int 18", []int{18}},
		{"json.Number 18", json.Number("18")}, {"json.Number 18.5", json.Number("18.5")}, {"Duration 18", time.Duration(18)}, {"Month 5", time.May},
		{"Age 18", a}, {"*Age 18", pa}, {"**Age 18", &pa}, {"nil *Age", na}, {"Age 0", Age(0)}, {"Age -18", Age(-18)}, {"Age2 18", Age2(18)}, {"Alias 18", Alias(18)},
		{"Small 18", Small(18)}, {"Port 18", Port(18)}, {"Big 18", Big(18)}, {"Big max", Big(1<<64 - 1)},
		{"Price 18", Price(18)}, {"Price 18.5", Price(18.5)}, {"Price 1e21", Price(1e21)}, {"Ratio 18", Ratio(18)}, {"Ratio 18.5", Ratio(18.5)},
		{"Code 18", c}, {"*Code 18", &c}, {"Code empty", Code("")}, {"Code abc", Code("abc")}, {"Code 17.5", Code("17.5")}, {"Code 018", Code("018")}, {"Code ' 18 '", Code(" 18 ")},
		{"Flag true", Flag(true)}, {"Digits 18", Digits("18")}, {"RawMessage 18", json.RawMessage("18")}, {"Named", Named{18}}, {"[]Age 18", []Age{18}}, {"complex", complex(18, 0)}, {"uintptr", uintptr(18)},
		{"State 1 (String active)", State(1)}, {"State 2 (String 2)", State(2)}, {"State 18 (String empty)", State(18)},
		{"ErrNo 18", ErrNo(18)}, {"error", errors.New("18")}, {"Cents 18 (Int64)", Cents(18)}, {"Meters 18 (Float64)", Meters(18)}, {"Wrap 18", Wrap{"18"}},
	} {
		val(x.n, x.v, three...)
	}

	show("IntEqual nil 0", func() any { return validate.IntEqual(nil, 0) })
	show("IntEqual nil *Age 0", func() any { return validate.IntEqual(na, 0) })
	show("IntEqual *Age 18", func() any { return validate.IntEqual(pa, 18) })
	show("IntEqual *int 18", func() any { return validate.IntEqual(&p, 18) })
	show("IntEqual Age 18", func() any { return validate.IntEqual(a, 18) })
	show("IntEqual Age 0 want 0", func() any { return validate.IntEqual(Age(0), 0) })
	show("IntEqual Flag 0", func() any { return validate.IntEqual(Flag(false), 0) })
	show("IntEqual Code empty 0", func() any { return validate.IntEqual(Code(""), 0) })
	show("IntEqual string empty 0", func() any { return validate.IntEqual("", 0) })
	show("IsNumber Age", func() any { return validate.IsNumber(a) })
	show("IsNumeric *Age", func() any { return validate.IsNumeric(pa) })

	for _, x := range []struct {
		n string
		v any
	}{
		{"string empty", ""}, {"Code empty", Code("")}, {"string blank", "  "}, {"Code blank", Code("  ")},
		{"float64 NaN", math.NaN()}, {"Price NaN", Price(math.NaN())}, {"float64 Inf", math.Inf(1)}, {"Price Inf", Price(math.Inf(1))},
		{"float64 2^63", math.Pow(2, 63)}, {"Price 2^63", Price(math.Pow(2, 63))},
		{"string 20 digits", "99999999999999999999"}, {"Code 20 digits", Code("99999999999999999999")},
		{"int 0", 0}, {"Age 0", Age(0)}, {"Flag false", Flag(false)}, {"nil *Age", na}, {"nil *int", ni},
	} {
		val(x.n, x.v, "int_eq:0", "int_eq:-9223372036854775808", "int_eq:9223372036854775807")
	}
	ps, pc := PState(18), PCents(1800)
	val("PState 18 (pointer String)", ps, three...)
	val("*PState 18 (pointer String)", &ps, three...)
	val("PCents 1800 (pointer Int64)", pc, "int_eq:18", "int_eq:1800", "number")
	val("*PCents 1800 (pointer Int64)", &pc, "int_eq:18", "int_eq:1800", "number")
	val("State 1 (String active)", State(1), "int_eq:1", "int")

	type user struct {
		Age  Age    `validate:"required|int_eq:18"`
		Num  Port   `validate:"required|number"`
		Code *Code  `validate:"required|numeric"`
		List []Age  `validate:"required"`
	}
	show("struct good", func() any { v := validate.Struct(&user{18, 80, &c, []Age{18}}); return v.Validate() })
	show("struct bad age", func() any { v := validate.Struct(&user{19, 80, &c, []Age{18}}); return v.Validate() })
	for _, r := range three {
		r := r
		show("map wildcard []Age "+r, func() any {
			v := validate.Map(map[string]any{"l": []Age{18, 18}})
			v.StringRule("l.*", r)
			return v.Validate()
		})
		show("json 18 "+r, func() any {
			d, _ := validate.FromJSON(`{"n":18}`)
			v := d.Create()
			v.StringRule("n", r)
			return v.Validate()
		})
	}

	// the neighbours, plain against defined
	for _, r := range []string{"int", "uint", "min:18", "eq:18", "ne:18", "in:18,19", "not_in:18", "isIntString", "strNum", `regex:^\d+$`, "lat", "lon", "len:2", "contains:1", "startsWith:1", "ascii", "alphaNum", "hexadecimal", "isJSON"} {
		val("int 18", 18, r)
		val("Age 18", a, r)
		val("Code 18", c, r)
	}
	val("float64 1.5", 1.5, "lat", "lon", `regex:^[\d.]+$`)
	val("Price 1.5", Price(1.5), "lat", "lon", `regex:^[\d.]+$`)
}
