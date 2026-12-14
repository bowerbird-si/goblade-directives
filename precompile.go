package directives

import (
	"strconv"
	"strings"
)

// Scan original source once. Successful scans consume their entire span.
// A shared allowance bounds rescans after malformed expressions or tags.
func precompile(source string, namespaces map[string]string) string {
	s := templateScanner{text: source, remaining: len(source) * 8}
	var out strings.Builder
	copied, tagEnd := 0, 0
	commentStart, commentEnd := -1, -1
	for i := 0; i < len(source) && s.remaining > 0; {
		start := i
		tail := source[i:]
		switch {
		case strings.HasPrefix(tail, "{{--"):
			if i != commentEnd {
				commentStart = i
			}
			i = skipThrough(source, i+4, "--}}")
			commentEnd = i
		case strings.HasPrefix(tail, "<!--"):
			i = skipThrough(source, i+4, "-->")
		case strings.HasPrefix(tail, "<?=") || len(tail) >= 5 && strings.EqualFold(tail[:5], "<?php"):
			i = skipThrough(source, i+3, "?>")
		case source[i] == '<':
			i++
			if end, component := s.tagEnd(i, namespaces); end > i {
				if component {
					i = end
				} else {
					tagEnd = end
				}
			}
		case i < tagEnd && (source[i] == '"' || source[i] == '\''):
			if end := s.tagQuoteEnd(i); end >= 0 {
				i = end
			} else {
				i++
			}
		case echoOpen(tail):
			if end := s.echoEnd(i); end >= 0 {
				i = end
			} else {
				i += 2
			}
		case source[i] == '@' && statementBoundary(source, i, commentStart, commentEnd):
			nameStart := i + 1
			escaped := nameStart < len(source) && source[nameStart] == '@'
			if escaped {
				nameStart++
			}
			i = nameStart
			for i < len(source) && word(source[i]) {
				i++
			}
			if i == nameStart {
				continue
			}
			if strings.HasPrefix(source[i:], "::") && i+2 < len(source) && word(source[i+2]) {
				i += 2
				for i < len(source) && word(source[i]) {
					i++
				}
			}
			name := strings.ToLower(source[nameStart:i])
			nameEnd := i
			for i < len(source) && (source[i] == ' ' || source[i] == '\t') {
				i++
			}
			hasArgs := i < len(source) && source[i] == '('
			if !escaped && (name == "verbatim" || !hasArgs && (name == "php" || name == "code")) {
				i = s.rawEnd(i, name)
				continue
			}
			var args string
			var commas []int
			argsStart := i + 1
			if hasArgs {
				end, separators := s.expression(argsStart, ")", true)
				if end < 0 {
					i = argsStart
					continue
				}
				args, commas, i = source[argsStart:end], separators, end+1
			} else {
				i = nameEnd
			}
			if escaped {
				continue
			}
			if start < tagEnd && name == "style" {
				continue
			}
			replacement := rewrite(name, args, commas, hasArgs, newlineAfter(source[i:]))
			if replacement == "" {
				continue
			}
			out.WriteString(source[copied:start])
			out.WriteString(replacement)
			copied = i
		default:
			i++
		}
	}
	if copied == 0 {
		return source
	}
	out.WriteString(source[copied:])
	return out.String()
}

type templateScanner struct {
	text      string
	remaining int
}

func skipThrough(source string, start int, close string) int {
	if offset := strings.Index(source[start:], close); offset >= 0 {
		return start + offset + len(close)
	}
	return len(source)
}

func (s *templateScanner) rawEnd(i int, name string) int {
	close := "@end" + name
	for i < len(s.text) {
		if name == "code" {
			if end, ok := s.quotedOrComment(i); ok {
				i = end
				continue
			}
		}
		if len(s.text)-i >= len(close) && strings.EqualFold(s.text[i:i+len(close)], close) {
			end := i + len(close)
			if name != "code" || ((i == 0 || !word(s.text[i-1]) && s.text[i-1] != '@') &&
				(end == len(s.text) || !word(s.text[end]) && s.text[end] != ':')) {
				return end
			}
		}
		i++
	}
	return len(s.text)
}

// expression finds a delimiter at nesting depth zero and records top-level commas.
func (s *templateScanner) expression(start int, close string, split bool) (int, []int) {
	var stack []byte
	var commas []int
	for i := start; i < len(s.text) && s.remaining > 0; {
		s.remaining--
		if len(stack) == 0 && strings.HasPrefix(s.text[i:], close) {
			return i, commas
		}
		if end, ok := s.quotedOrComment(i); ok {
			s.remaining -= end - i - 1
			i = end
			continue
		}
		switch c := s.text[i]; c {
		case '(', '[', '{':
			stack = append(stack, c)
		case ')', ']', '}':
			if len(stack) == 0 || !paired(stack[len(stack)-1], c) {
				return -1, nil
			}
			stack = stack[:len(stack)-1]
		case ',':
			if split && len(stack) == 0 {
				commas = append(commas, i-start)
			}
		}
		i++
	}
	return -1, nil
}

func (s *templateScanner) quotedOrComment(i int) (int, bool) {
	tail := s.text[i:]
	switch {
	case strings.HasPrefix(tail, "/*"):
		return skipThrough(s.text, i+2, "*/"), true
	case strings.HasPrefix(tail, "//"):
		if n := strings.IndexAny(tail, "\r\n"); n >= 0 {
			return i + n, true
		}
		return len(s.text), true
	case strings.HasPrefix(tail, "{{--"):
		return skipThrough(s.text, i+4, "--}}"), true
	case tail[0] == '"' || tail[0] == '\'' || tail[0] == '`':
		return quoteEnd(s.text, i, tail[0] != '`'), true
	default:
		return i, false
	}
}

func quoteEnd(source string, i int, escapes bool) int {
	q := source[i]
	for j := i + 1; j < len(source); j++ {
		if source[j] == q {
			return j + 1
		}
		if source[j] == '\\' && escapes {
			j++
		}
	}
	return len(source)
}

func (s *templateScanner) tagEnd(i int, namespaces map[string]string) (int, bool) {
	if i < len(s.text) && s.text[i] == '/' {
		i++
	}
	if i == len(s.text) || !letter(s.text[i]) {
		return -1, false
	}
	start := i
	for i < len(s.text) && (word(s.text[i]) || strings.ContainsRune("-.:", rune(s.text[i]))) {
		i++
	}
	name := s.text[start:i]
	ns, _, _ := strings.Cut(name, ":")
	_, registered := namespaces[ns]
	component := registered || strings.HasPrefix(name, "x-") || strings.HasPrefix(name, "x:")
	if i == len(s.text) || !strings.ContainsRune(" /\t\r\n>", rune(s.text[i])) {
		return -1, false
	}
	for ; i < len(s.text) && s.remaining > 0; i++ {
		s.remaining--
		switch s.text[i] {
		case '>':
			return i + 1, component
		case '<':
			return -1, false
		case '"', '\'':
			end := s.tagQuoteEnd(i)
			if end < 0 {
				return -1, false
			}
			i = end - 1
		case '@':
			at := i + 1
			for at < len(s.text) && word(s.text[at]) {
				at++
			}
			for at < len(s.text) && (s.text[at] == ' ' || s.text[at] == '\t') {
				at++
			}
			if at < len(s.text) && s.text[at] == '(' {
				if end, _ := s.expression(at+1, ")", false); end >= 0 {
					i = end
				}
			}
		case '{':
			if echoOpen(s.text[i:]) {
				end := s.echoEnd(i)
				if end < 0 {
					return -1, false
				}
				i = end - 1
			}
		}
	}
	return -1, false
}

func echoOpen(tail string) bool {
	return strings.HasPrefix(tail, "{{") || strings.HasPrefix(tail, "{!!")
}

func (s *templateScanner) echoEnd(i int) int {
	open, close := 2, "}}"
	if strings.HasPrefix(s.text[i:], "{{{") {
		open, close = 3, "}}}"
	} else if strings.HasPrefix(s.text[i:], "{!!") {
		open, close = 3, "!!}"
	}
	end, _ := s.expression(i+open, close, false)
	if end < 0 {
		return -1
	}
	return end + len(close)
}

func (s *templateScanner) tagQuoteEnd(i int) int {
	quote := s.text[i]
	for i++; i < len(s.text) && s.remaining > 0; i++ {
		s.remaining--
		if s.text[i] == quote {
			return i + 1
		}
		if echoOpen(s.text[i:]) {
			end := s.echoEnd(i)
			if end < 0 {
				return -1
			}
			i = end - 1
		}
	}
	return -1
}

func newlineAfter(source string) string {
	for _, newline := range []string{"\r\n", "\n", "\r"} {
		if strings.HasPrefix(source, newline) {
			return newline
		}
	}
	return ""
}

func rewrite(name, args string, commas []int, hasArgs bool, newline string) string {
	preserve := func(directive string) string {
		if newline != "" {
			// A zero-width raw block prevents goblade's PHP-tag newline elision.
			return directive + "@verbatim@endverbatim"
		}
		return directive
	}
	switch name {
	case "istrue", "isfalse", "isnull", "isnotnull", "routeis", "routeisnot":
		if len(commas) == 0 {
			return ""
		}
		// The echo expression stays inside the conditional branch.
		first := commas[0]
		second := args[first+1:]
		if len(commas) > 1 {
			second = args[first+1 : commas[1]]
		}
		extra := args[first+1+len(second):]
		return "@" + name + "(" + args[:first] + ")@blade_directives_echo(" + second + ")@end" + name +
			"(/*" + strings.Repeat("\n", strings.Count(extra, "\n")) + "*/)"
	case "style":
		return preserve("@blade_directives_style(" + args + ")")
	case "endstyle":
		return preserve("@blade_directives_endstyle(" + args + ")")
	case "mix":
		trimmed := strings.TrimSpace(args)
		if strings.HasSuffix(trimmed, ".js'") || strings.HasSuffix(trimmed, ".css'") {
			return preserve("@blade_directives_mixtag(" + args + ")")
		}
	case "script", "endscript", "inline", "fa", "fad", "fas", "far", "fal", "fab", "bi", "mdi", "glyph", "glyphicon":
		if hasArgs {
			return preserve("@" + name + "(" + args + ")")
		}
		return preserve("@" + name + "()")
	case "dump", "dd":
		return "@blade_directives_debug()@" + name + "(json([" + args + "], 0))@endblade_directives_debug()"
	case "window":
		if len(commas) == 1 {
			at := commas[0]
			return preserve("@window(" + args[:at] + ",json(" + args[at+1:] + ", 1))")
		}
	case "haserror":
		// Optional bindings are read through a nil-coalescing expression.
		if strings.TrimSpace(args) == "" {
			return "@blade_directives_haserror(errors ?? nil, form_errors ?? nil" + args + ")"
		}
		return "@blade_directives_haserror(errors ?? nil, form_errors ?? nil, " + args + ")"
	case "endhaserror":
		return "@endblade_directives_haserror(" + args + ")"
	case "repeat":
		if hasArgs && len(commas) == 0 {
			return "@for(iteration, blade_directives_limit := 0, blade_directives_int(" + args + "); iteration < blade_directives_limit; iteration++)"
		}
	case "endrepeat":
		return "@endfor(" + args + ")"
	case "pushonce":
		if len(commas) == 0 {
			// Rewrite colon syntax only for a complete string literal. Native
			// one- and two-argument goblade forms keep their existing meaning.
			value, ok := stringLiteral(strings.TrimSpace(args))
			if ok && strings.Contains(value, ":") {
				return "@pushonce(" + quoteTemplateString(pushStack(value)) + ", " + quoteTemplateString(pushKey(value)) +
					"/*" + strings.Repeat("\n", strings.Count(args, "\n")) + "*/)"
			}
		}
	}
	return ""
}

func stringLiteral(text string) (string, bool) {
	if len(text) < 2 || (text[0] != '"' && text[0] != '\'') || text[len(text)-1] != text[0] {
		return "", false
	}
	quote := text[0]
	text = text[1 : len(text)-1]
	var out strings.Builder
	for len(text) > 0 {
		r, _, tail, err := strconv.UnquoteChar(text, quote)
		if err != nil {
			return "", false
		}
		out.WriteRune(r)
		text = tail
	}
	return out.String(), true
}

func paired(open, close byte) bool {
	return open == '(' && close == ')' || open == '[' && close == ']' || open == '{' && close == '}'
}

func statementBoundary(source string, i, commentStart, commentEnd int) bool {
	if i == commentEnd {
		i = commentStart
	}
	return i == 0 || !word(source[i-1])
}

var bladeLiteralEscaper = strings.NewReplacer("@", "\\x40", "{", "\\x7b", "<", "\\x3c")

// Blade masks raw regions, comments and component tags before parsing
// expressions. Keep their opener bytes out of re-encoded string literals.
func quoteTemplateString(value string) string {
	return bladeLiteralEscaper.Replace(strconv.Quote(value))
}
