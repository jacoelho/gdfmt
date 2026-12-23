package format

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

type kind uint8

const (
	noToken kind = iota
	word
	number
	text
	annotation
	symbol
	comment
	continuation
)

// lineBreak says what separates a token from the one before it.
type lineBreak uint8

const (
	sameLine lineBreak = iota
	newLine
	blankLine
)

// token is a view of the source: text and indent share its memory.
type token struct {
	text   string
	indent string
	line   int
	kind   kind
	lead   lineBreak
}

func (t token) startsLine() bool { return t.lead != sameLine }

func (t token) is(s string) bool {
	return (t.kind == symbol || t.kind == word) && t.text == s
}

func (t token) opens() bool { return t.is("(") || t.is("[") || t.is("{") }

func (t token) closes() bool { return t.is(")") || t.is("]") || t.is("}") }

// symbols lists longer operators before their prefixes.
var symbols = []string{
	"**=", "<<=", ">>=", "...",
	"&&", "||", "==", "!=", "<=", ">=", "<<", ">>", "+=", "-=", "*=", "/=", "%=", "&=", "|=", "^=", "->", "**", "..",
	"+", "-", "*", "/", "%", "=", "<", ">", "!", "&", "|", "^", "~", ".", ",", ":", ";", "$",
	"(", ")", "[", "]", "{", "}",
}

// nonOperands holds the words after which Godot reads a sign as part of a number.
var nonOperands = map[string]bool{
	"_":   true,
	"and": true, "as": true, "assert": true, "await": true, "break": true, "breakpoint": true,
	"class": true, "class_name": true, "const": true, "continue": true, "elif": true, "else": true,
	"enum": true, "extends": true, "for": true, "func": true, "if": true, "in": true, "is": true,
	"match": true, "namespace": true, "not": true, "or": true, "pass": true, "preload": true,
	"return": true, "signal": true, "static": true, "super": true, "trait": true,
	"var": true, "void": true, "when": true, "while": true, "yield": true,
}

var conflictMarkers = []string{"<<<<<<<", "=======", ">>>>>>>"}

type scanner struct {
	src    string
	tokens []token
	pos    int
	line   int
}

// scan splits src into tokens the way Godot's text tokenizer does, and keeps
// comments and line continuations. It allocates room for size tokens at first.
func scan(src string, size int) ([]token, error) {
	s := &scanner{src: src, line: 1, tokens: make([]token, 0, size)}
	lead := newLine
	for {
		start := s.pos
		for s.pos < len(s.src) && (s.src[s.pos] == ' ' || s.src[s.pos] == '\t') {
			s.pos++
		}
		if s.pos == len(s.src) {
			return s.tokens, nil
		}
		if strings.HasPrefix(s.src[s.pos:], "\r\n") {
			s.pos++
		}
		if s.src[s.pos] == '\n' {
			if lead == sameLine {
				lead = newLine
			} else {
				lead = blankLine
			}
			s.pos++
			s.line++
			continue
		}
		t := token{line: s.line, lead: lead}
		if t.startsLine() {
			t.indent = s.src[start:s.pos]
		}
		begin := s.pos
		var err error
		if t.kind, err = s.next(t.startsLine()); err != nil {
			return nil, err
		}
		t.text = s.src[begin:s.pos]
		s.line += strings.Count(t.text, "\n")
		if t.kind == comment {
			t.text = strings.TrimRight(t.text, " \t\r")
		}
		s.tokens = append(s.tokens, t)
		lead = sameLine
	}
}

func (s *scanner) next(startsLine bool) (kind, error) {
	rest := s.src[s.pos:]
	c := rest[0]
	switch {
	case c == '#':
		if end := strings.IndexByte(rest, '\n'); end >= 0 {
			s.pos += end
		} else {
			s.pos = len(s.src)
		}
		return comment, nil
	case c == '\\':
		if !strings.HasPrefix(rest, "\\\n") && !strings.HasPrefix(rest, "\\\r\n") {
			return 0, errorAt(s.line, "expected a new line after %q", "\\")
		}
		s.pos++
		return continuation, nil
	case c == '"', c == '\'':
		return text, s.quoted(0)
	case (c == 'r' || c == '&' || c == '^') && len(rest) > 1 && (rest[1] == '"' || rest[1] == '\''):
		return text, s.quoted(1)
	case c == '@':
		s.pos++
		if !s.identifier() {
			return 0, errorAt(s.line, "expected a name after %q", "@")
		}
		return annotation, nil
	case isDigit(c), c == '.' && len(rest) > 1 && isDigit(rest[1]):
		return number, s.number()
	case (c == '+' || c == '-') && len(rest) > 1 && isDigit(rest[1]) && !s.followsOperand(startsLine):
		s.pos++
		return number, s.number()
	}
	if s.identifier() {
		return word, nil
	}
	for _, marker := range conflictMarkers {
		if strings.HasPrefix(rest, marker) {
			return 0, errorAt(s.line, "merge conflict marker")
		}
	}
	for _, op := range symbols {
		if op[0] == c && strings.HasPrefix(rest, op) {
			s.pos += len(op)
			return symbol, nil
		}
	}
	r, _ := utf8.DecodeRuneInString(rest)
	return 0, errorAt(s.line, "invalid character %q", r)
}

// followsOperand reports whether Godot reads a sign at the current position as
// an operator. Otherwise the sign belongs to the number after it, which matters
// because -2 ** 2 and - 2 ** 2 have different values.
func (s *scanner) followsOperand(startsLine bool) bool {
	i := len(s.tokens) - 1
	continued := false
	for ; i >= 0 && (s.tokens[i].kind == comment || s.tokens[i].kind == continuation); i-- {
		continued = continued || s.tokens[i].kind == continuation
	}
	return i >= 0 && (!startsLine || continued) && endsOperand(s.tokens[i])
}

func endsOperand(t token) bool {
	switch t.kind {
	case number, text:
		return true
	case word:
		return !nonOperands[t.text]
	default:
		return t.closes()
	}
}

// quoted consumes a string literal whose quotes start after prefix bytes.
func (s *scanner) quoted(prefix int) error {
	raw := s.src[s.pos] == 'r'
	body := s.src[s.pos+prefix:]
	quote := body[:1]
	if triple := strings.Repeat(quote, 3); strings.HasPrefix(body, triple) {
		quote = triple
	}
	for i := len(quote); i < len(body); i++ {
		if body[i] == '\\' {
			if !raw || i+1 < len(body) && (body[i+1] == quote[0] || body[i+1] == '\\') {
				i++
			}
			continue
		}
		if strings.HasPrefix(body[i:], quote) {
			s.pos += prefix + i + len(quote)
			return nil
		}
	}
	return errorAt(s.line, "string is not closed")
}

func (s *scanner) number() error {
	begin := s.pos
	operator := s.digits()
	rest := s.src[s.pos:]
	if s.identifier() || !operator && strings.HasPrefix(rest, ".") && !strings.HasPrefix(rest, "..") {
		return errorAt(s.line, "invalid number %q", s.src[begin:s.pos])
	}
	return nil
}

// digits consumes a number and reports whether a "." after it is an operator.
func (s *scanner) digits() bool {
	const decimal = "0123456789_"
	peek := func(offset int) byte {
		if s.pos+offset < len(s.src) {
			return s.src[s.pos+offset]
		}
		return 0
	}
	skip := func(valid string) {
		for s.pos < len(s.src) && strings.IndexByte(valid, s.src[s.pos]) >= 0 {
			s.pos++
		}
	}
	if peek(0) == '0' && (peek(1)|0x20 == 'x' || peek(1)|0x20 == 'b') {
		valid := "01_"
		if peek(1)|0x20 == 'x' {
			valid = decimal + "abcdefABCDEF"
		}
		s.pos += 2
		skip(valid)
		return false
	}
	skip(decimal)
	operator := true
	if peek(0) == '.' && peek(1) != '.' {
		s.pos++
		skip(decimal)
		operator = false
	}
	if peek(0)|0x20 == 'e' {
		s.pos++
		if peek(0) == '+' || peek(0) == '-' {
			s.pos++
		}
		skip(decimal)
	}
	return operator
}

func (s *scanner) identifier() bool {
	start := s.pos
	for s.pos < len(s.src) {
		if c := s.src[s.pos]; c < utf8.RuneSelf {
			letter := c == '_' || 'a' <= c|0x20 && c|0x20 <= 'z'
			if !letter && (s.pos == start || !isDigit(c)) {
				break
			}
			s.pos++
			continue
		}
		r, size := utf8.DecodeRuneInString(s.src[s.pos:])
		// Godot's Unicode tables can be newer than Go's, so a code point unknown
		// to Go counts as a letter.
		starts := unicode.IsLetter(r) || unicode.In(r, unicode.Nl, unicode.Other_ID_Start, unicode.Cn)
		continues := unicode.In(r, unicode.Mn, unicode.Mc, unicode.Nd, unicode.Pc, unicode.Other_ID_Continue)
		if !starts && (s.pos == start || !continues) {
			break
		}
		s.pos += size
	}
	return s.pos > start
}

func isDigit(c byte) bool { return '0' <= c && c <= '9' }
