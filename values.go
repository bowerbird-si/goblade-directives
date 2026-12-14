package directives

import (
	"context"
	"fmt"
	"math"
	"reflect"
	"strconv"
	"strings"

	"github.com/bowerbird-si/goblade"
)

type sized interface{ Len() int }

func isNil(x any) bool {
	v := reflect.ValueOf(x)
	switch v.Kind() {
	case reflect.Invalid:
		return true
	case reflect.Pointer, reflect.Map, reflect.Slice, reflect.Interface:
		return v.IsNil()
	default:
		return false
	}
}

func phpBool(x any) bool {
	if isNil(x) {
		return false
	}
	if v, ok := x.(goblade.HTML); ok {
		return phpBool(v.String())
	}
	if v, ok := x.(sized); ok {
		return v.Len() != 0
	}
	v := reflect.ValueOf(x)
	switch v.Kind() {
	case reflect.Bool:
		return v.Bool()
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return v.Int() != 0
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		return v.Uint() != 0
	case reflect.Float32, reflect.Float64:
		return v.Float() != 0
	case reflect.String:
		return v.Len() != 0 && v.String() != "0"
	case reflect.Map, reflect.Array, reflect.Slice:
		return v.Len() != 0
	default:
		return true
	}
}

func phpString(x any) (string, error) {
	if isNil(x) {
		return "", nil
	}
	if v, ok := x.(goblade.HTML); ok {
		return v.String(), nil
	}
	v := reflect.ValueOf(x)
	switch v.Kind() {
	case reflect.String:
		return v.String(), nil
	case reflect.Bool:
		if v.Bool() {
			return "1", nil
		}
		return "", nil
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return strconv.FormatInt(v.Int(), 10), nil
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		return strconv.FormatUint(v.Uint(), 10), nil
	case reflect.Float32, reflect.Float64:
		return formatPHPFloat(v.Float(), v.Type().Bits()), nil
	default:
		return "", fmt.Errorf("%T cannot be converted to a string", x)
	}
}

func phpInt(x any) int64 {
	if isNil(x) {
		return 0
	}
	v := reflect.ValueOf(x)
	switch v.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return v.Int()
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		return int64(min(v.Uint(), math.MaxInt64))
	case reflect.Float32, reflect.Float64:
		return clippedInt(v.Float())
	case reflect.String:
		s := strings.TrimLeft(v.String(), " \t\r\n\v\f")
		if s == "" {
			return 0
		}
		i := 0
		if s[0] == '+' || s[0] == '-' {
			i++
		}
		seenDot := false
		for i < len(s) {
			if digit(s[i]) {
				i++
			} else if s[i] == '.' && !seenDot {
				seenDot = true
				i++
			} else {
				break
			}
		}
		if i > 0 && i < len(s) && (s[i] == 'e' || s[i] == 'E') {
			end := i + 1
			if end < len(s) && (s[end] == '+' || s[end] == '-') {
				end++
			}
			start := end
			for end < len(s) && digit(s[end]) {
				end++
			}
			if end > start {
				i = end
			}
		}
		n, _ := strconv.ParseFloat(s[:i], 64)
		return clippedInt(n)
	default:
		if phpBool(x) {
			return 1
		}
		return 0
	}
}

func formatPHPFloat(f float64, bits int) string {
	s := strconv.FormatFloat(f, 'G', 14, bits)
	mantissa, exp, hasExp := strings.Cut(s, "E")
	if !hasExp {
		return s
	}
	if !strings.ContainsRune(mantissa, '.') {
		mantissa += ".0"
	}
	if len(exp) >= 2 && (exp[0] == '+' || exp[0] == '-') {
		sign := exp[:1]
		digits := strings.TrimLeft(exp[1:], "0")
		if digits == "" {
			digits = "0"
		}
		exp = sign + digits
	}
	return mantissa + "E" + exp
}

func clippedInt(n float64) int64 {
	switch {
	case math.IsNaN(n):
		return 0
	case n >= math.MaxInt64:
		return math.MaxInt64
	case n <= math.MinInt64:
		return math.MinInt64
	default:
		return int64(n)
	}
}

func phpType(x any) string {
	if isNil(x) {
		return "NULL"
	}
	if _, ok := x.(goblade.HTML); ok {
		return "string"
	}
	if _, ok := x.(sized); ok {
		return "array"
	}
	switch reflect.ValueOf(x).Kind() {
	case reflect.Bool:
		return "boolean"
	case reflect.String:
		return "string"
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		return "integer"
	case reflect.Float32, reflect.Float64:
		return "double"
	case reflect.Array, reflect.Slice, reflect.Map:
		return "array"
	default:
		return "object"
	}
}

func unary(name string, test func(any) bool) goblade.Condition {
	return func(ctx *goblade.DirectiveContext) (bool, error) {
		if err := arity(ctx, name, 1, 1); err != nil {
			return false, err
		}
		return test(ctx.Args[0].Value), nil
	}
}

func typeOf(ctx *goblade.DirectiveContext) (bool, error) {
	if err := arity(ctx, "typeof", 2, 2); err != nil {
		return false, err
	}
	return hasPHPType(ctx.Args[0].Value, ctx.Args[1].Value), nil
}

func phpFalse(value any) bool { return !isNil(value) && !phpBool(value) }

func hasPHPType(value, expected any) bool {
	switch phpType(expected) {
	case "boolean":
		return phpBool(expected)
	case "string":
		name, _ := phpString(expected)
		return phpType(value) == name
	default:
		return false
	}
}

func (cfg Config) instanceOf(ctx *goblade.DirectiveContext) (bool, error) {
	if err := arity(ctx, "instanceof", 2, 2); err != nil {
		return false, err
	}
	value := ctx.Args[0].Value
	if isNil(value) {
		return false, nil
	}
	t := reflect.TypeOf(value)
	switch wanted := ctx.Args[1].Value.(type) {
	case reflect.Type:
		return wanted != nil && t.AssignableTo(wanted), nil
	case string:
		if wanted == "" {
			return false, nil
		}
		for {
			if t.String() == wanted || t.Name() == wanted ||
				t.PkgPath() != "" && t.PkgPath()+"."+t.Name() == wanted ||
				cfg.typeName != nil && cfg.typeName(t) == wanted {
				return true, nil
			}
			if t.Kind() != reflect.Pointer {
				return false, nil
			}
			t = t.Elem()
		}
	default:
		return false, fmt.Errorf("@instanceof expects a Go type name or reflect.Type")
	}
}

func (cfg Config) routeIs(positive bool) goblade.Condition {
	return func(ctx *goblade.DirectiveContext) (bool, error) {
		if err := arity(ctx, "routeis", 1, 1); err != nil {
			return false, err
		}
		pattern, err := phpString(ctx.Args[0].Value)
		if err != nil {
			return false, err
		}
		matched, err := routeMatch(pattern, cfg.currentRoute(ctx.Context), ctx.ChargeWork)
		return matched == positive, err
	}
}

func (cfg Config) currentRoute(ctx context.Context) string {
	name, bound := ctx.Value(routeKey{}).(string)
	if !bound && cfg.routeName != nil {
		return cfg.routeName(ctx)
	}
	return name
}
