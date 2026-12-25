package main

import (
	"encoding/json"
	"fmt"
	"math"
	"net/url"
	"time"

	validate "github.com/gookit/validate/v2"
)

type age int
type price float64
type label string
type cents int64

func (c cents) Int64() (int64, error)     { return int64(c), nil }
func (c cents) Float64() (float64, error) { return float64(c) / 100, nil }

func show(name string, f func() any) {
	defer func() {
		if e := recover(); e != nil {
			fmt.Printf("%s\tpanic: %v\n", name, e)
		}
	}()
	fmt.Printf("%s\t%v\n", name, f())
}

func rule(val any, r string) func() any {
	return func() any {
		v := validate.Map(map[string]any{"n": val})
		v.StringRule("n", r)
		return v.Validate()
	}
}

func main() {
	i, f, f18, s := 18, 18.9, 18.0, "17.5"
	var nilInt *int
	for _, c := range []struct {
		name string
		val  any
		rule string
	}{
		{"int 18", 18, "int_eq:18"},
		{"int 17", 17, "int_eq:18"},
		{"int8 18", int8(18), "int_eq:18"},
		{"uint64 18", uint64(18), "int_eq:18"},
		{"uint64 max", uint64(math.MaxUint64), "int_eq:18"},
		{"*int 18", &i, "int_eq:18"},
		{"float64 18.0", f18, "int_eq:18"},
		{"*float64 18.0", &f18, "int_eq:18"},
		{"float32 18.0", float32(18), "int_eq:18"},
		{"float64 -18.0", -18.0, "int_eq:-18"},
		{"float64 1e15", 1e15, "int_eq:1000000000000000"},
		{"string 18", "18", "int_eq:18"},
		{"string +18", "+18", "int_eq:18"},
		{"string 018", "018", "int_eq:18"},
		{"string spaces", " 18 ", "int_eq:18"},
		{"string 18.0", "18.0", "int_eq:18"},
		{"string 18.", "18.", "int_eq:18"},
		{"string 1.8e1", "1.8e1", "int_eq:18"},
		{"string abc", "abc", "int_eq:18"},
		{"string 1.x", "1.x", "int_eq:1"},
		{"string empty, required", "", "required|int_eq:0"},
		{"string empty, optional", "", "int_eq:18"},
		{"int 0, optional", 0, "int_eq:18"},
		{"nil, optional", nil, "int_eq:18"},
		{"nil *int, optional", nilInt, "int_eq:18"},
		{"json.Number 18", json.Number("18"), "int_eq:18"},
		{"json.Number 18.0", json.Number("18.0"), "int_eq:18"},
		{"json.Number 18.9", json.Number("18.9"), "int_eq:18"},
		{"time.Duration 18", time.Duration(18), "int_eq:18"},
		{"bool true", true, "int_eq:1"},
		{"slice", []int{18}, "int_eq:18"},
		{"defined int 18", age(18), "int_eq:18"},
		{"defined float 18.9", price(18.9), "int_eq:18"},
		{"defined string 18", label("18"), "int_eq:18"},
		{"float64 18.9", 18.9, "int_eq:18"},
		{"*float64 18.9", &f, "int_eq:18"},
		{"float32 18.5", float32(18.5), "int_eq:18"},
		{"float64 0.5 to 0", 0.5, "int_eq:0"},
		{"float64 -0.5 to 0", -0.5, "int_eq:0"},
		{"float64 1e-9 to 0", 1e-9, "int_eq:0"},
		{"float64 NaN to 0", math.NaN(), "int_eq:0"},
		{"float64 +Inf to 0", math.Inf(1), "int_eq:0"},
		{"float64 1e300 to 0", 1e300, "int_eq:0"},
		{"string 17.5", "17.5", "int_eq:18"},
		{"*string 17.5", &s, "int_eq:18"},
		{"string 18.4", "18.4", "int_eq:18"},
		{"string .5 to 1", ".5", "int_eq:1"},
		{"string 18.4 spaces", " 18.4 ", "int_eq:18"},
		{"string 2^53+1.5", "9007199254740993.5", "int_eq:9007199254740994"},
		{"float64 18.9, rule 18.9", 18.9, "int_eq:18.9"},
		{"float64 19.0, rule 18.9", 19.0, "int_eq:18.9"},
		{"int 18, intEq", 18, "intEq:18"},
		{"float64 18.9, intEq", 18.9, "intEq:18"},
		{"float64 18.9, intEqual", 18.9, "intEqual:18"},
		{"float64 18.9, int|int_eq", 18.9, "int|int_eq:18"},
		{"float64 18.9, eq", 18.9, "eq:18"},
		{"float64 18.9, in", 18.9, "in:18"},
		{"string 18.4, eq", "18.4", "eq:18"},
		{"string 18.4, in", "18.4", "in:18"},
		{"int 18, numeric filter none", 18, "required|int_eq:18"},
	} {
		show(c.name+" ["+c.rule+"]", rule(c.val, c.rule))
	}

	for _, n := range []string{"18", "18.0", "18.9", "17.5"} {
		n := n
		show("json body "+n, func() any {
			d, err := validate.FromJSON(`{"n": ` + n + `}`)
			if err != nil {
				return err
			}
			v := d.Create()
			v.StringRule("n", "required|int_eq:18")
			ok := v.Validate()
			return fmt.Sprint(ok, " ", v.Errors.One())
		})
		show("form value "+n, func() any {
			v := validate.FromURLValues(url.Values{"n": {n}}).Create()
			v.StringRule("n", "required|int_eq:18")
			return v.Validate()
		})
		show("form value with int filter "+n, func() any {
			v := validate.FromURLValues(url.Values{"n": {n}}).Create()
			v.FilterRule("n", "int")
			v.StringRule("n", "required|int_eq:18")
			return v.Validate()
		})
		show("json list 18,"+n, func() any {
			d, err := validate.FromJSON(`{"n": [18, ` + n + `]}`)
			if err != nil {
				return err
			}
			v := d.Create()
			v.StringRule("n.*", "int_eq:18")
			return v.Validate()
		})
		show("Val string "+n, func() any { return validate.Val(n, "int_eq:18") == nil })
	}

	type item struct {
		N float64 `validate:"int_eq:18"`
	}
	show("struct tag 18", func() any { return validate.Struct(&item{18}).Validate() })
	show("struct tag 18.9", func() any { return validate.Struct(&item{18.9}).Validate() })

	show("IntEqual(nil, 0)", func() any { return validate.IntEqual(nil, 0) })
	show("IntEqual(nil *int, 0)", func() any { return validate.IntEqual(nilInt, 0) })
	show("IntEqual(\"\", 0)", func() any { return validate.IntEqual("", 0) })
	show("IntEqual(2, 2)", func() any { return validate.IntEqual(2, 2) })
	show("IntEqual(\"2\", 2)", func() any { return validate.IntEqual("2", 2) })
	show("IntEqual(2.5, 2)", func() any { return validate.IntEqual(2.5, 2) })

	var nilNum *json.Number
	show("IntEqual(nil *json.Number, 0)", func() any { return validate.IntEqual(nilNum, 0) })
	show("Val(nil *json.Number)", func() any { return validate.Val(nilNum, "int_eq:18") == nil })
	show("list with nil *json.Number", rule2([]*json.Number{nilNum}, "int_eq:18"))
	show("own Int64 1850, Float64 18.5", rule(cents(1850), "int_eq:1850"))
	show("own Int64 1850 against 18", rule(cents(1850), "int_eq:18"))
	show("string tiny fraction", rule("18.00000000000000001", "int_eq:18"))
	show("int64 2^53+1", rule(int64(9007199254740993), "int_eq:9007199254740993"))
	show("int64 2^53+1 against 2^53", rule(int64(9007199254740993), "int_eq:9007199254740992"))
	show("string 2^53+1 against 2^53", rule("9007199254740993", "int_eq:9007199254740992"))
	show("form list 18,18.4", func() any {
		v := validate.FromURLValues(url.Values{"n": {"18", "18.4"}}).Create()
		v.StringRule("n.*", "int_eq:18")
		return v.Validate()
	})
	show("list of strings 18,18.4", rule2([]string{"18", "18.4"}, "int_eq:18"))
	show("list of strings 18,18", rule2([]string{"18", "18"}, "int_eq:18"))
}

func rule2(val any, r string) func() any {
	return func() any {
		v := validate.Map(map[string]any{"n": val})
		v.StringRule("n.*", r)
		return v.Validate()
	}
}
