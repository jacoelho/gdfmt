package format

import (
	"slices"
	"strings"
)

// render lays out lines. It allocates room for size bytes at first.
func render(lines []line, blocks []block, size int) string {
	var out strings.Builder
	out.Grow(size)
	var s spacer
	blank := blankLines(lines, blocks)
	for i, l := range lines {
		if l.starts {
			s = spacer{}
		}
		out.WriteString(strings.Repeat("\n", blank[i]))
		out.WriteString(strings.Repeat("\t", int(l.level)))
		for j, t := range l.tokens {
			if j > 0 {
				var next token
				if j+1 < len(l.tokens) {
					next = l.tokens[j+1]
				}
				out.WriteString(s.gap(l.tokens[j-1], t, next))
			}
			out.WriteString(t.text)
			s.advance(t)
		}
		out.WriteByte('\n')
	}
	return out.String()
}

// role is what the previous token means where the token alone does not say.
type role uint8

const (
	plain role = iota
	// name is a name although the word is a keyword elsewhere.
	name
	// sign is an operator that applies to what follows.
	sign
	// pathStart is a "$", "%" or "/" with a part of a node path after it.
	pathStart
	pathPart
)

// spacer decides the space between two tokens from the tokens before them.
type spacer struct {
	// last is the previous token that is not a comment or continuation.
	last token
	// earlier is the token before last.
	earlier token
	role    role
	// enumBraces counts the open braces of an enum body.
	enumBraces int
}

func (s *spacer) operand() bool {
	return s.role == name || s.role == pathPart || endsOperand(s.last)
}

func (s *spacer) advance(t token) {
	if t.kind == comment || t.kind == continuation {
		return
	}
	switch {
	case t.is("{") && (s.enumBraces > 0 || s.last.is("enum") || s.earlier.is("enum")):
		s.enumBraces++
	case t.is("}") && s.enumBraces > 0:
		s.enumBraces--
	}
	s.earlier, s.last, s.role = s.last, t, s.next(t)
}

func (s *spacer) next(t token) role {
	inPath := s.role == pathStart || s.role == pathPart
	switch {
	case t.is("$"), t.is("%") && !s.operand(), t.is("/") && inPath:
		return pathStart
	case s.role == pathStart && (t.kind == word || t.kind == text):
		return pathPart
	case t.kind == word && (s.last.is(".") || s.last.is("func") || s.last.is("signal")),
		t.is("match") && s.last.kind != noToken && !s.last.is(";"),
		t.is("when") && !s.operand() && !s.last.is("_"):
		return name
	case (t.is("+") || t.is("-") || t.is("~") || t.is("!") || t.is("...")) && !s.operand():
		return sign
	}
	return plain
}

func (s *spacer) gap(a, b, next token) string {
	const none, space = "", " "
	enumBrace := s.enumBraces == 1 && a.is("{") != b.is("}")
	switch {
	case b.kind == comment:
		return "  "
	case b.kind == continuation, enumBrace:
		return space
	case a.opens(), b.closes(), b.is(","), b.is(";"):
		return none
	case wouldMerge(a, b):
		return space
	case b.is(":") && next.is("="):
		return space
	case b.is(":"), a.is(":") && b.is("="):
		return none
	case a.is("."), b.is("."):
		return none
	case s.role == pathStart, s.role == pathPart && b.is("/"):
		return none
	case s.role == sign:
		return none
	case b.is("(") && (s.operand() || a.kind == annotation || takesArguments(a)):
		return none
	case b.is("[") && s.operand():
		return none
	}
	return space
}

// wouldMerge reports whether a and b can scan as other tokens, or look like "--"
// or "++", when no space separates them.
func wouldMerge(a, b token) bool {
	switch {
	case a.kind == number:
		return b.is(".")
	case (a.is("+") || a.is("-")) && (isDigit(b.text[0]) || b.text[0] == '+' || b.text[0] == '-'),
		a.is(".") && isDigit(b.text[0]):
		return true
	}
	return a.kind == symbol && b.kind != word && slices.Contains(symbols, a.text+b.text[:1])
}

func takesArguments(t token) bool {
	return t.is("func") || t.is("preload") || t.is("assert") || t.is("super") || t.is("yield")
}

// blankLines returns the number of blank lines to print before each line.
func blankLines(lines []line, blocks []block) []int {
	blank := make([]int, len(lines))
	afterBody := map[blockID]bool{}
	for i, l := range lines {
		if i > 0 {
			blank[i] = keptBlank(lines[i-1], l)
		}
		if l.block == noBlock || l.block != fileBlock && blocks[l.block].header != "class" {
			continue
		}
		separation := 1
		if l.block == fileBlock {
			separation = 2
		}
		if afterBody[l.block] {
			blank[i] = separation
		}
		body := l.starts && (l.keyword == "func" || l.keyword == "class")
		if body {
			if start := attachedStart(lines, i); start > 0 && !lines[start-1].last().is(":") {
				blank[start] = separation
			}
		}
		afterBody[l.block] = body
	}
	return blank
}

// last returns the last token of l before any comment.
func (l line) last() token {
	last := len(l.tokens) - 1
	if last > 0 && l.tokens[last].kind == comment {
		last--
	}
	return l.tokens[last]
}

func keptBlank(previous, l line) int {
	last := previous.last()
	opened := last.opens() || last.is(":") && l.block != noBlock
	if l.tokens[0].lead != blankLine || opened || l.tokens[0].closes() {
		return 0
	}
	return 1
}

// attachedStart returns the first of the comment and annotation lines attached
// to the declaration on line i. Godot reads "##" comments as documentation only
// when they touch the declaration, so blank lines go above them.
func attachedStart(lines []line, i int) int {
	for i > 0 {
		above := i - 1
		for lines[above].block == noBlock {
			above--
		}
		first := lines[above].tokens[0]
		attached := lines[above].starts && lines[above].keyword == "" && !appliesToFile(first) ||
			first.kind == comment && lines[i].tokens[0].lead != blankLine && !strings.HasPrefix(first.text, "#endregion")
		if !attached || lines[above].block != lines[i].block {
			break
		}
		i = above
	}
	return i
}

func appliesToFile(t token) bool {
	switch t.text {
	case "@tool", "@icon", "@static_unload", "@export_category", "@export_group", "@export_subgroup",
		"@warning_ignore_start", "@warning_ignore_restore":
		return true
	}
	return false
}
