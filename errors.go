package directives

import (
	"context"
	"fmt"
	"reflect"
	"slices"
	"strings"

	"github.com/bowerbird-si/goblade"
)

// ErrorField is one Laravel MessageBag field and its messages in order.
// For example, ErrorField{Key: "email", Messages: []string{"Invalid address"}}.
type ErrorField struct {
	Key      string
	Messages []string
}

// WithErrorFields supplies ordered request errors for @haserror wildcard
// lookup. For example, pass a function that reads validation errors from ctx.
func WithErrorFields(fields func(context.Context) []ErrorField) Option {
	return func(cfg *Config) { cfg.errorFields = fields }
}

type errorBag struct {
	fields []ErrorField
	any    func() bool
	first  func(...string) string
}

func (cfg Config) hasError(ctx *goblade.DirectiveContext) (bool, error) {
	if len(ctx.Args) < 2 {
		return false, fmt.Errorf("@haserror needs error bindings")
	}
	source := ctx.Args[0].Value
	if bags, ok := ctx.Args[1].Value.(map[string]any); ok && bags["default"] != nil {
		source = bags["default"]
	}
	if errors, ok := source.(map[string]any); ok {
		if nested, ok := errors["default"].(map[string]any); ok {
			source = nested
		}
	}
	var external []ErrorField
	if cfg.errorFields != nil {
		external = cfg.errorFields(ctx.Context)
	}
	if len(ctx.Args) == 2 {
		if isNil(source) && len(external) == 0 {
			return false, nil
		}
		return false, fmt.Errorf("@haserror needs a field")
	}
	bag, err := readBag(ctx, source, external)
	if err != nil {
		return false, err
	}
	if !bag.hasMessages() {
		return false, nil
	}
	if isNil(ctx.Args[2].Value) {
		return true, nil
	}
	var keys []any
	first := reflect.ValueOf(ctx.Args[2].Value)
	switch {
	case first.Kind() == reflect.Array || first.Kind() == reflect.Slice:
		for i := range first.Len() {
			keys = append(keys, first.Index(i).Interface())
		}
	case phpType(first.Interface()) == "array":
		entries, err := ctx.Entries(2)
		if err != nil {
			return false, err
		}
		for _, entry := range entries {
			keys = append(keys, entry.Value)
		}
	default:
		for _, arg := range ctx.Args[2:] {
			keys = append(keys, arg.Value)
		}
	}
	for _, key := range keys {
		if isNil(key) {
			if bag.firstOverall() == "" {
				return false, nil
			}
			continue
		}
		pattern, err := phpString(key)
		if err != nil {
			return false, err
		}
		present, err := bag.has(ctx, pattern)
		if err != nil || !present {
			return false, err
		}
	}
	return true, nil
}

func readBag(ctx *goblade.DirectiveContext, source any, external []ErrorField) (errorBag, error) {
	bag := errorBag{fields: external}
	switch fields := source.(type) {
	case nil:
	case []ErrorField:
		bag.fields = fields
	case map[string]any:
		if any, ok := fields["any"].(func() bool); ok {
			bag.any = any
			bag.first, _ = fields["first"].(func(...string) string)
			break
		}
		bag.fields = nil
		if len(fields) > 10_000 {
			return bag, fmt.Errorf("%w: @haserror fields", goblade.ErrLimit)
		}
		for key, messages := range fields {
			if err := appendFirst(&bag, key, messages); err != nil {
				return bag, err
			}
		}
		sortFields(bag.fields)
	case map[string][]string:
		bag.fields = nil
		if len(fields) > 10_000 {
			return bag, fmt.Errorf("%w: @haserror fields", goblade.ErrLimit)
		}
		for key, messages := range fields {
			bag.fields = append(bag.fields, ErrorField{key, messages})
		}
		sortFields(bag.fields)
	default:
		return bag, fmt.Errorf("@haserror expects a map or an ordered slice of ErrorField")
	}
	if len(bag.fields) > 10_000 {
		return bag, fmt.Errorf("%w: @haserror fields", goblade.ErrLimit)
	}
	return bag, ctx.ChargeWork(len(bag.fields))
}

func sortFields(fields []ErrorField) {
	slices.SortFunc(fields, func(a, b ErrorField) int { return strings.Compare(a.Key, b.Key) })
}

func appendFirst(bag *errorBag, key string, messages any) error {
	field := ErrorField{Key: key}
	if !isNil(messages) {
		v := reflect.ValueOf(messages)
		if v.Kind() == reflect.Slice || v.Kind() == reflect.Array {
			if v.Len() == 0 {
				bag.fields = append(bag.fields, field)
				return nil
			}
			messages = v.Index(0).Interface()
		}
		first, err := phpString(messages)
		if err != nil {
			return err
		}
		field.Messages = []string{first}
	}
	bag.fields = append(bag.fields, field)
	return nil
}

func (bag errorBag) hasMessages() bool {
	if bag.any != nil && bag.any() {
		return true
	}
	for _, field := range bag.fields {
		if len(field.Messages) != 0 {
			return true
		}
	}
	return false
}

func (bag errorBag) firstOverall() string {
	if bag.first != nil {
		return bag.first()
	}
	for _, field := range bag.fields {
		if len(field.Messages) != 0 {
			return field.Messages[0]
		}
	}
	return ""
}

func (bag errorBag) has(ctx *goblade.DirectiveContext, pattern string) (bool, error) {
	if bag.first != nil && !strings.Contains(pattern, "*") {
		return bag.first(pattern) != "", nil
	}
	var wildcard *ErrorField
	for i, field := range bag.fields {
		if err := ctx.ChargeWork(len(pattern) + len(field.Key) + 1); err != nil {
			return false, err
		}
		if field.Key == pattern {
			return len(field.Messages) > 0 && field.Messages[0] != "", nil
		}
		if wildcard == nil && strings.Contains(pattern, "*") && fieldMatch(pattern, field.Key) {
			wildcard = &bag.fields[i]
		}
	}
	return wildcard != nil && (len(wildcard.Messages) == 0 || wildcard.Messages[0] != ""), nil
}
