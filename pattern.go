package directives

import (
	"fmt"
	"strings"

	"github.com/bowerbird-si/goblade"
)

const maxPatternBytes = 4096
const maxPatternWork = 1 << 20

func letter(c byte) bool { return c >= 'A' && c <= 'Z' || c >= 'a' && c <= 'z' }
func digit(c byte) bool  { return c >= '0' && c <= '9' }
func word(c byte) bool   { return letter(c) || digit(c) || c == '_' }

type patternItem struct {
	star bool
	set  [4]uint64
}

func (item *patternItem) add(c byte) { item.set[c/64] |= 1 << (c % 64) }
func (item patternItem) matches(c byte) bool {
	return item.set[c/64]&(1<<(c%64)) != 0
}

// routeMatch implements PHP fnmatch in the C locale. It parses sets once,
// then keeps a single retry point at the latest star. Retries have a work cap.
func routeMatch(pattern, name string, charge func(int) error) (bool, error) {
	if len(pattern) > maxPatternBytes {
		return false, fmt.Errorf("%w: route pattern too long", goblade.ErrLimit)
	}
	if err := charge(len(pattern) + len(name)); err != nil {
		return false, err
	}
	items := make([]patternItem, 0, len(pattern))
	lastBracket := strings.LastIndexByte(pattern, ']')
	parseWork := 0
	for i := 0; i < len(pattern); i++ {
		var item patternItem
		switch pattern[i] {
		case '*':
			item.star = true
		case '?':
			for n := range item.set {
				item.set[n] = ^uint64(0)
			}
		case '\\':
			i++
			if i == len(pattern) {
				return false, nil
			}
			item.add(pattern[i])
		case '[':
			if i < lastBracket {
				parsed, end, work := bracket(pattern, i+1, &item, maxPatternWork-parseWork)
				parseWork += work
				if parseWork > maxPatternWork {
					return false, fmt.Errorf("%w: route pattern parsing work", goblade.ErrLimit)
				}
				if end < 0 {
					return false, nil
				}
				if parsed {
					i = end
					break
				}
			}
			item.add('[')
		default:
			item.add(pattern[i])
		}
		items = append(items, item)
	}
	if err := charge(parseWork); err != nil {
		return false, err
	}
	i, j, star, retry, work := 0, 0, -1, 0, 0
	for j < len(name) {
		work++
		if work > maxPatternWork {
			return false, fmt.Errorf("%w: route pattern matching work", goblade.ErrLimit)
		}
		if work%256 == 0 {
			if err := charge(256); err != nil {
				return false, err
			}
		}
		switch {
		case i < len(items) && items[i].star:
			star, retry = i, j
			i++
		case i < len(items) && items[i].matches(name[j]):
			i++
			j++
		case star >= 0:
			retry++
			i, j = star+1, retry
		default:
			return false, charge(work % 256)
		}
	}
	for i < len(items) && items[i].star {
		i++
	}
	return i == len(items), charge(work % 256)
}

func bracket(p string, i int, out *patternItem, budget int) (bool, int, int) {
	var item patternItem
	work := 0
	negated := p[i] == '!' || p[i] == '^'
	if negated {
		i++
	}
	for start := i; i < len(p); {
		work++
		if work > budget {
			return false, -1, work
		}
		if p[i] == ']' && i > start {
			if negated {
				for n := range item.set {
					item.set[n] = ^item.set[n]
				}
			}
			*out = item
			return true, i, work
		}
		if i+1 < len(p) && p[i] == '[' && strings.ContainsRune(":.=", rune(p[i+1])) {
			marker := p[i+1 : i+2]
			end := strings.Index(p[i+2:], marker+"]")
			if end < 0 {
				return false, -1, work + len(p) - i
			}
			work += end + 128
			if !addClass(&item, marker, p[i+2:i+2+end]) {
				return false, -1, work
			}
			i += end + 4
			continue
		}
		low, next := bracketByte(p, i)
		if next > len(p) {
			return false, 0, work
		}
		high := low
		if next+1 < len(p) && p[next] == '-' && p[next+1] != ']' {
			high, next = bracketByte(p, next+1)
			if next > len(p) {
				return false, 0, work
			}
		}
		work += max(0, int(high)-int(low)+1)
		for c := int(low); c <= int(high); c++ {
			item.add(byte(c))
		}
		i = next
	}
	return false, 0, work
}

func bracketByte(p string, i int) (byte, int) {
	if p[i] == '\\' {
		i++
	}
	if i == len(p) {
		return 0, i + 1
	}
	return p[i], i + 1
}

func addClass(item *patternItem, marker, name string) bool {
	if marker != ":" {
		if len(name) != 1 {
			return false
		}
		item.add(name[0])
		return true
	}
	for n := range 128 {
		c := byte(n)
		var matches bool
		switch name {
		case "alpha":
			matches = letter(c)
		case "digit":
			matches = digit(c)
		case "alnum":
			matches = letter(c) || digit(c)
		case "space":
			matches = c == ' ' || c >= '\t' && c <= '\r'
		case "upper":
			matches = c >= 'A' && c <= 'Z'
		case "lower":
			matches = c >= 'a' && c <= 'z'
		case "punct":
			matches = c > ' ' && c < 127 && !letter(c) && !digit(c)
		case "print":
			matches = c >= ' ' && c < 127
		case "graph":
			matches = c > ' ' && c < 127
		case "cntrl":
			matches = c < ' ' || c == 127
		case "xdigit":
			matches = digit(c) || c >= 'a' && c <= 'f' || c >= 'A' && c <= 'F'
		case "blank":
			matches = c == ' ' || c == '\t'
		default:
			return false
		}
		if matches {
			item.add(c)
		}
	}
	return true
}

// fieldMatch implements Laravel Str::is, where only * is special.
func fieldMatch(pattern, field string) bool {
	first, rest, more := strings.Cut(pattern, "*")
	if !more {
		return field == first
	}
	field, ok := strings.CutPrefix(field, first)
	if !ok {
		return false
	}
	last := strings.LastIndexByte(rest, '*') + 1
	field, ok = strings.CutSuffix(field, rest[last:])
	if !ok {
		return false
	}
	for part := range strings.SplitSeq(rest[:last], "*") {
		at := strings.Index(field, part)
		if at < 0 {
			return false
		}
		field = field[at+len(part):]
	}
	return true
}
