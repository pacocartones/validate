package main

import (
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"net/url"
	"reflect"
	"strings"

	validate "github.com/gookit/validate/v2"
)

type wrapped struct{ V float64 }

type tagged struct {
	Num *float64 `json:"num" validate:"int_eq:18"`
}

type anyField struct {
	Num any `json:"num" validate:"int_eq:18"`
}

type wrappedField struct {
	Num wrapped `validate:"int_eq:18"`
}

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
	// the same value under int_eq and its twins
	for _, c := range []struct {
		name string
		val  any
	}{
		{"int 18", 18}, {"float64 18", 18.0}, {"float64 18.9", 18.9}, {"string 18", "18"},
		{"string 18.0", "18.0"}, {"string 17.5", "17.5"}, {"string 18.4", "18.4"},
	} {
		for _, r := range []string{"int_eq:18", "isInt", "eq:18", "in:18", "min:18|max:18", "between:18,18", "len:2"} {
			show("twin "+c.name+" ["+r+"]", rule(c.val, r))
		}
	}

	// given straight to the function
	f, w, f32, s, sw := 18.9, 18.0, float32(18.5), "17.5", "18"
	i64 := int64(18)
	pf := &f
	var nilF *float64
	var nilS *string
	var boxed any = 18.9
	for _, c := range []struct {
		name string
		val  any
		want int64
	}{
		{"*float64 18.9", &f, 18}, {"*float64 18.0", &w, 18}, {"**float64 18.9", &pf, 18},
		{"*float32 18.5", &f32, 18}, {"*string 17.5", &s, 18}, {"*string 18", &sw, 18}, {"*int64 18", &i64, 18},
		{"nil *float64", nilF, 0}, {"nil *string", nilS, 0}, {"any 18.9", boxed, 18},
		{"json.Number 18.9", json.Number("18.9"), 18}, {"json.Number 18", json.Number("18"), 18},
		{"json.Number 1e2", json.Number("1e2"), 100},
		{"NaN", math.NaN(), 0}, {"NaN to min int64", math.NaN(), math.MinInt64},
		{"+Inf to max int64", math.Inf(1), math.MaxInt64}, {"-Inf to min int64", math.Inf(-1), math.MinInt64},
		{"-0.0", math.Copysign(0, -1), 0},
		{"2^52+0.5", 4503599627370495.5, 4503599627370495}, {"2^53 float", 9007199254740992.0, 9007199254740992},
		{"-2^63 float", -9223372036854775808.0, math.MinInt64}, {"max int64", int64(math.MaxInt64), math.MaxInt64},
		{"string max int64", "9223372036854775807", math.MaxInt64},
		{"0.1+0.2 times 10", func() any { a, b := 0.1, 0.2; return (a + b) * 10 }(), 3},
		{"1.1*1.1*100", func() any { a := 1.1; return a * a * 100 }(), 121},
		{"0.29*100", func() any { a := 0.29; return a * 100 }(), 29},
		{"0.29*100 to 28", func() any { a := 0.29; return a * 100 }(), 28},
	} {
		c := c
		show("direct "+c.name, func() any { return validate.IntEqual(c.val, c.want) })
	}

	// other spellings of a number in a string
	for _, x := range []struct{ val, rule string }{
		{"100.00", "int_eq:100"}, {"18.000", "int_eq:18"}, {"-0.0", "required|int_eq:0"}, {"+18.0", "int_eq:18"},
		{"18,5", "int_eq:18"}, {"1,000", "int_eq:1000"}, {"18.", "int_eq:18"}, {"1.85e1", "int_eq:19"},
		{"0x12", "int_eq:18"}, {"0x1.2p4", "int_eq:18"}, {"0x1.28p4", "int_eq:19"}, {"1_8", "int_eq:18"},
		{"1.2.3", "int_eq:1"}, {"-.5", "int_eq:-1"}, {"+17.5", "int_eq:18"}, {"17.5\n", "int_eq:18"}, {"0.4", "required|int_eq:0"},
	} {
		show(fmt.Sprintf("spelling %q [%s]", x.val, x.rule), rule(x.val, x.rule))
	}

	// entry points that no earlier case has
	show("http json 18.9", func() any {
		r, _ := http.NewRequest("POST", "/", strings.NewReader(`{"num": 18.9}`))
		r.Header.Set("Content-Type", "application/json")
		d, err := validate.FromRequest(r)
		if err != nil {
			return err
		}
		v := d.Create()
		v.StringRule("num", "required|int_eq:18")
		return fmt.Sprint(v.Validate(), " ", v.Errors.One())
	})
	show("http form 100.00", func() any {
		r, _ := http.NewRequest("POST", "/", strings.NewReader(url.Values{"num": {"100.00"}}.Encode()))
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		d, err := validate.FromRequest(r)
		if err != nil {
			return err
		}
		v := d.Create()
		v.StringRule("num", "required|int_eq:100")
		return v.Validate()
	})
	show("struct *float64 18.9", func() any { return validate.Struct(&tagged{Num: &f}).Validate() })
	show("struct *float64 nil", func() any { return validate.Struct(&tagged{}).Validate() })
	show("struct any 18.9", func() any { return validate.Struct(&anyField{Num: 18.9}).Validate() })
	show("struct any 18", func() any { return validate.Struct(&anyField{Num: 18.0}).Validate() })
	show("Val 18.9", func() any { return validate.Val(18.9, "int_eq:18") == nil })
	show("AddRule 18.9", func() any {
		v := validate.Map(map[string]any{"n": 18.9})
		v.AddRule("n", "intEqual", 18)
		return v.Validate()
	})
	show("rule argument with the same fraction, float64 18.4", rule(18.4, "int_eq:18.4"))
	show("rule argument with the same fraction, string 18.4", rule("18.4", "int_eq:18.4"))
	show("rule argument 18.0, float64 18", rule(18.0, "int_eq:18.0"))
	show("AddRule argument 18.4, float64 18.4", func() any {
		v := validate.Map(map[string]any{"n": 18.4})
		v.AddRule("n", "intEqual", 18.4)
		return v.Validate()
	})
	show("computed 1.1*100 [int_eq:110]", rule(func() any { a := 1.1; return a * 100 }(), "int_eq:110"))
	show("string 17.99999999", rule("17.99999999", "int_eq:18"))
	show("string blank to 0", rule(" ", "int_eq:0"))
	validate.AddCustomType(func(rv reflect.Value) any { return rv.Interface().(wrapped).V }, wrapped{})
	show("custom type 18.9", func() any { return validate.Struct(&wrappedField{Num: wrapped{18.9}}).Validate() })
	show("custom type 18", func() any { return validate.Struct(&wrappedField{Num: wrapped{18}}).Validate() })
}
