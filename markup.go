package directives

import (
	"encoding/json"
	"fmt"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"github.com/bowerbird-si/goblade"
	icons "github.com/bowerbird-si/goblade-icons"
)

var htmlEscaper = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", "'", "&#039;", "\"", "&quot;")

func echo(ctx *goblade.DirectiveContext) (goblade.HTML, error) {
	if err := arity(ctx, "inline condition", 1, 1); err != nil {
		return goblade.HTML{}, err
	}
	if html, ok := ctx.Args[0].Value.(goblade.HTML); ok {
		return html, nil
	}
	text, err := phpString(ctx.Args[0].Value)
	if err != nil {
		return goblade.HTML{}, err
	}
	return escapeText(ctx, text)
}

func escapeText(ctx *goblade.DirectiveContext, s string) (goblade.HTML, error) {
	if err := ctx.ChargeWork(len(s)); err != nil {
		return goblade.HTML{}, err
	}
	return goblade.TrustedHTML(htmlEscaper.Replace(s)), nil
}

func assetTag(name string) goblade.DirectiveFunc {
	return func(ctx *goblade.DirectiveContext) (goblade.HTML, error) {
		if err := arity(ctx, name, 0, 1); err != nil {
			return goblade.HTML{}, err
		}
		if len(ctx.Args) == 0 || phpType(ctx.Args[0].Value) == "integer" && phpInt(ctx.Args[0].Value) == 0 {
			return goblade.TrustedHTML("<" + name + ">"), nil
		}
		raw, err := phpString(ctx.Args[0].Value)
		if err != nil {
			return goblade.HTML{}, err
		}
		return assetLink(ctx, name, raw)
	}
}

func assetLink(ctx *goblade.DirectiveContext, name, path string) (goblade.HTML, error) {
	escaped, err := escapeText(ctx, path)
	if err != nil {
		return goblade.HTML{}, err
	}
	if name == "style" {
		return goblade.TrustedHTML(`<link rel="stylesheet" href="` + escaped.String() + `">`), nil
	}
	return goblade.TrustedHTML(`<script src="` + escaped.String() + `"></script>`), nil
}

var iconClasses = map[string]string{
	"fa": "fa", "fab": "fab", "fad": "fad", "fal": "fal", "far": "far",
	"fas": "fas", "mdi": "mdi", "bi": "bi", "glyph": "glyphicons", "glyphicon": "glyphicons",
}

func (cfg Config) icon(class string) goblade.DirectiveFunc {
	return func(ctx *goblade.DirectiveContext) (goblade.HTML, error) {
		if err := arity(ctx, class, 0, 2); err != nil {
			return goblade.HTML{}, err
		}
		var args [2]string
		for i, arg := range ctx.Args {
			text, err := phpString(arg.Value)
			if err != nil {
				return goblade.HTML{}, err
			}
			if err := ctx.ChargeWork(len(text)); err != nil {
				return goblade.HTML{}, err
			}
			args[i] = text
		}
		if cfg.icons != nil {
			prefix := class
			if prefix == "fa" {
				prefix = "fas"
			}
			svg, err := cfg.icons.SVGExact(prefix, args[0], args[1], icons.Attributes{}.Decorative().Set("focusable", "false"))
			if err != nil {
				return goblade.HTML{}, err
			}
			return goblade.TrustedHTML(svg.String()), nil
		}
		prefix := class
		if strings.HasPrefix(class, "fa") {
			prefix = "fa"
		}
		return goblade.TrustedHTML(`<i class="` + class + " " + prefix + "-" + htmlEscaper.Replace(args[0]) + " " + htmlEscaper.Replace(args[1]) + `"></i>`), nil
	}
}

func window(ctx *goblade.DirectiveContext) (goblade.HTML, error) {
	if err := arity(ctx, "window", 2, 2); err != nil {
		return goblade.HTML{}, err
	}
	name, _ := phpString(ctx.Args[0].Value)
	if !windowName(name) {
		return goblade.HTML{}, fmt.Errorf("@window expects a JavaScript identifier other than __proto__")
	}
	encoded, ok := ctx.Args[1].Value.(string)
	if !ok {
		return goblade.HTML{}, fmt.Errorf("@window expects a JSON value")
	}
	if err := ctx.ChargeWork(len(encoded)); err != nil {
		return goblade.HTML{}, err
	}
	if !json.Valid([]byte(encoded)) {
		return goblade.HTML{}, fmt.Errorf("@window cannot encode its value")
	}
	if len(encoded)+len(name)+30 > ctx.RemainingOutput() {
		return goblade.HTML{}, fmt.Errorf("%w: @window output", goblade.ErrLimit)
	}
	return goblade.TrustedHTML("<script>\nwindow." + name + " = " + windowLiteral(encoded) + ";\n</script>"), nil
}

func windowName(name string) bool {
	if name == "" || name == "__proto__" || digit(name[0]) {
		return false
	}
	for i := range len(name) {
		if !word(name[i]) && name[i] != '$' {
			return false
		}
	}
	return true
}

var jsEscaper = strings.NewReplacer("<", `\u003C`, ">", `\u003E`, "\u2028", `\u2028`, "\u2029", `\u2029`)

func windowLiteral(jsonText string) string {
	var out strings.Builder
	start := 0
	for i := 0; i < len(jsonText); {
		if jsonText[i] != '"' {
			i++
			continue
		}
		end := quoteEnd(jsonText, i, true)
		tail := strings.TrimLeft(jsonText[end:], "\t\r\n ")
		if strings.HasPrefix(tail, ":") {
			// Inspect actual key tokens rather than replacing across arbitrary strings.
			token := jsonText[i:end]
			var key string
			if token == `"__proto__"` || strings.Contains(token, "\\") && json.Unmarshal([]byte(token), &key) == nil && key == "__proto__" {
				out.WriteString(jsonText[start:i])
				out.WriteString(`["__proto__"]`)
				start = end
			}
		}
		i = end
	}
	out.WriteString(jsonText[start:])
	return jsEscaper.Replace(out.String())
}

func dataAttributes(ctx *goblade.DirectiveContext) (goblade.HTML, error) {
	if err := arity(ctx, "dataAttributes", 1, 1); err != nil {
		return goblade.HTML{}, err
	}
	x := ctx.Args[0].Value
	if isNil(x) {
		return goblade.HTML{}, nil
	}
	v := reflect.ValueOf(x)
	var entries []goblade.OrderedEntry
	switch {
	case phpType(x) != "array":
		entries = []goblade.OrderedEntry{{Key: 0, Value: x}}
	case size(x) > 1000:
		return goblade.HTML{}, fmt.Errorf("%w: @dataAttributes entries", goblade.ErrLimit)
	case v.Kind() == reflect.Map:
		keys := v.MapKeys()
		slices.SortFunc(keys, func(a, b reflect.Value) int {
			left, _ := phpString(a.Interface())
			right, _ := phpString(b.Interface())
			return strings.Compare(left, right)
		})
		for _, k := range keys {
			entries = append(entries, goblade.OrderedEntry{Key: k.Interface(), Value: v.MapIndex(k).Interface()})
		}
	case v.Kind() == reflect.Slice || v.Kind() == reflect.Array:
		for i := range v.Len() {
			entries = append(entries, goblade.OrderedEntry{Key: i, Value: v.Index(i).Interface()})
		}
	default:
		var err error
		entries, err = ctx.Entries(0)
		if err != nil {
			return goblade.HTML{}, err
		}
	}
	var out strings.Builder
	for _, entry := range entries {
		key, err := phpString(entry.Key)
		if err != nil || !attributeName(key) {
			return goblade.HTML{}, fmt.Errorf("@dataAttributes expects a valid attribute name")
		}
		text, err := phpString(entry.Value)
		if err != nil {
			return goblade.HTML{}, err
		}
		if err := ctx.ChargeWork(len(key) + len(text) + 1); err != nil {
			return goblade.HTML{}, err
		}
		if out.Len() != 0 {
			out.WriteByte(' ')
		}
		out.WriteString("data-" + key + `="`)
		out.WriteString(htmlEscaper.Replace(text))
		out.WriteByte('"')
		if out.Len() > ctx.RemainingOutput() {
			return goblade.HTML{}, fmt.Errorf("%w: @dataAttributes output", goblade.ErrLimit)
		}
	}
	return goblade.TrustedHTML(out.String()), nil
}

func attributeName(key string) bool {
	if key == "" {
		return false
	}
	for i := range len(key) {
		c := key[i]
		if c < '!' || c > '~' || strings.ContainsRune("\"'<>/=`&*", rune(c)) {
			return false
		}
	}
	return true
}

func size(x any) int {
	if v, ok := x.(sized); ok {
		return v.Len()
	}
	v := reflect.ValueOf(x)
	switch v.Kind() {
	case reflect.Map, reflect.Slice, reflect.Array:
		return v.Len()
	default:
		return 0
	}
}

func count(ctx *goblade.DirectiveContext) (goblade.HTML, error) {
	if err := arity(ctx, "count", 1, 1); err != nil {
		return goblade.HTML{}, err
	}
	x := ctx.Args[0].Value
	if phpType(x) != "array" {
		return goblade.HTML{}, fmt.Errorf("@count expects a list or map")
	}
	return goblade.TrustedHTML(strconv.Itoa(size(x))), nil
}

var breaks = strings.NewReplacer("\r\n", "<br />\r\n", "\n\r", "<br />\n\r", "\n", "<br />\n", "\r", "<br />\r")

func nl2br(ctx *goblade.DirectiveContext) (goblade.HTML, error) {
	value, err := echo(ctx)
	if err != nil {
		return goblade.HTML{}, err
	}
	return goblade.TrustedHTML(breaks.Replace(value.String())), nil
}

func caseDirective(name string) goblade.DirectiveFunc {
	return func(ctx *goblade.DirectiveContext) (goblade.HTML, error) {
		if err := arity(ctx, name, 1, 1); err != nil {
			return goblade.HTML{}, err
		}
		s, err := phpString(ctx.Args[0].Value)
		if err != nil {
			return goblade.HTML{}, err
		}
		if err := ctx.ChargeWork(len(s)); err != nil {
			return goblade.HTML{}, err
		}
		var out strings.Builder
		if name == "camel" {
			upper := false
			// PHP applies Str::camel to the source with its opening quote,
			// which leaves a leading capital untouched.
			for _, r := range s {
				if r == ' ' || r == '-' || r == '_' {
					upper = true
					continue
				}
				if upper {
					r = unicode.ToUpper(r)
					upper = false
				}
				out.WriteRune(r)
			}
		} else {
			delimiter := byte('_')
			if name == "kebab" {
				delimiter = '-'
			}
			upper := false
			for _, r := range s {
				if unicode.IsSpace(r) {
					upper = true
					continue
				}
				if upper || unicode.IsUpper(r) {
					out.WriteByte(delimiter)
					r = unicode.ToLower(r)
				}
				upper = false
				out.WriteRune(r)
			}
		}
		return escapeText(ctx, out.String())
	}
}

func (cfg Config) debugDirective(abort bool) goblade.DirectiveFunc {
	return func(ctx *goblade.DirectiveContext) (goblade.HTML, error) {
		if !cfg.debug {
			return goblade.HTML{}, nil
		}
		if abort {
			return goblade.HTML{}, goblade.ErrDebugAbort
		}
		if err := arity(ctx, "dump", 1, 1); err != nil {
			return goblade.HTML{}, err
		}
		text, err := phpString(ctx.Args[0].Value)
		if err != nil {
			return goblade.HTML{}, err
		}
		escaped, err := escapeText(ctx, text)
		if err != nil {
			return goblade.HTML{}, err
		}
		return goblade.TrustedHTML(`<pre class="blade-dump">` + escaped.String() + "</pre>"), nil
	}
}
