package format

import (
	"slices"
	"strings"
)

const tabWidth = 4

var brackets = []string{"()", "[]", "{}"}

// maxLevel bounds the size of the output, which repeats the indentation on every
// line.
const maxLevel level = 100

// level is an indentation to print, in tabs.
type level int

// noFunction is the level of a "func" line when there is none.
const noFunction level = -1

// column is an indentation in the source, in spaces.
type column int

// blockID indexes the blocks of a file.
type blockID int

const (
	noBlock   blockID = -1
	fileBlock blockID = 0
)

// line is the run of tokens between two line breaks.
type line struct {
	// keyword is the first token of the statement other than annotations and
	// "static", or "" when the line holds only annotations.
	keyword string
	tokens  []token
	level   level
	// depth counts the blocks and brackets around the line.
	depth int
	// block indexes the innermost block, or is noBlock inside brackets.
	block blockID
	// starts reports whether a statement starts here.
	starts bool
}

type block struct {
	// header is the keyword of the statement that opened the block.
	header string
	column column
	level  level
}

type statement struct {
	keyword string
	// first indexes the line where the statement starts.
	first int
	level level
	// body is the level of a block opened by the statement.
	body level
	// colon reports whether a ":" outside brackets has been read.
	colon bool
}

// frameKind is a region with its own rule for line breaks.
type frameKind uint8

const (
	fileFrame frameKind = iota
	bracketFrame
	// lambdaFrame is the body of a lambda written inside brackets.
	lambdaFrame
)

type frame struct {
	// open is the innermost opening bracket.
	open token
	// outer is the statement that contains a lambda, and blocks counts the
	// blocks around it.
	outer  statement
	blocks int
	// level is the level of the line that holds open. Only a bracketFrame has it.
	level level
	// function is the level of a line holding a "func" whose ":" has not been
	// read, or noFunction.
	function level
	kind     frameKind
}

type outliner struct {
	lines  []line
	blocks []block
	// open indexes the blocks around the current token.
	open     []blockID
	frames   []frame
	comments []int
	prev     token
	stmt     statement
	indent   byte
}

// outline finds the block structure of tokens and the level of every line. It
// refuses indentation that Godot refuses.
func outline(tokens []token) ([]line, []block, error) {
	o := &outliner{frames: []frame{{kind: fileFrame, function: noFunction}}}
	o.push(block{})
	count := 0
	for _, t := range tokens {
		if t.startsLine() {
			count++
		}
	}
	o.lines = make([]line, 0, count)
	for i := 0; i < len(tokens); {
		end := i + 1
		for end < len(tokens) && !tokens[end].startsLine() {
			end++
		}
		o.lines = append(o.lines, line{tokens: tokens[i:end], block: noBlock})
		if err := o.line(len(o.lines) - 1); err != nil {
			return nil, nil, err
		}
		i = end
	}
	if o.top().kind != fileFrame {
		return nil, nil, errorAt(o.top().open.line, "%q is not closed", o.top().open.text)
	}
	if o.prev.is(":") {
		return nil, nil, errorAt(o.prev.line, "expected an indented block")
	}
	before := o.open
	o.open = o.open[:1]
	o.placeComments(before, 0)
	return o.lines, o.blocks, nil
}

func (o *outliner) top() *frame { return &o.frames[len(o.frames)-1] }

func (o *outliner) inBrackets() bool { return o.top().kind == bracketFrame }

func (o *outliner) inLambda() bool { return o.top().kind == lambdaFrame }

func (o *outliner) innermost() block { return o.blocks[o.open[len(o.open)-1]] }

func (o *outliner) push(b block) {
	o.open = append(o.open, blockID(len(o.blocks)))
	o.blocks = append(o.blocks, b)
}

func (o *outliner) line(index int) error {
	l := &o.lines[index]
	first := l.tokens[0]
	if first.kind == comment {
		o.comments = append(o.comments, index)
		return nil
	}
	before := o.open
	switch {
	case o.inBrackets():
		l.level = o.bracketLevel(first)
	case o.prev.kind == continuation:
		l.level = o.stmt.level + 1
	default:
		if err := o.newline(l, first); err != nil {
			return err
		}
	}
	if o.inBrackets() && len(o.open) == len(before) {
		o.placeComments(nil, o.top().level+1)
	} else {
		o.placeComments(before, l.level)
	}
	l.depth = len(o.open) + len(o.frames)
	if l.level > maxLevel {
		return errorAt(first.line, "indentation is deeper than %d levels", maxLevel)
	}
	for _, t := range l.tokens {
		if err := o.token(l, t); err != nil {
			return err
		}
	}
	return nil
}

func (o *outliner) bracketLevel(first token) level {
	if first.closes() {
		return o.top().level
	}
	return o.top().level + 1
}

// newline handles a line break that ends a statement or opens a block.
func (o *outliner) newline(l *line, first token) error {
	col, err := o.column(first)
	if err != nil {
		return err
	}
	if o.prev.is(":") {
		if col <= o.innermost().column {
			return errorAt(first.line, "expected an indented block")
		}
		o.push(block{column: col, level: o.stmt.body, header: o.stmt.keyword})
		o.start()
		return nil
	}
	enclosing := o.top().blocks
	inline := len(o.open) == enclosing
	ends := o.inLambda() && (first.closes() || first.is(","))
	if col > o.innermost().column && !inline && !ends {
		return errorAt(first.line, "unexpected indentation")
	}
	n := len(o.open)
	for o.blocks[o.open[n-1]].column > col {
		n--
	}
	if n < len(o.open) && o.blocks[o.open[n-1]].column != col {
		return errorAt(first.line, "indentation does not match an enclosing block")
	}
	if n > enclosing && !ends {
		o.open = o.open[:n]
		o.start()
		return nil
	}
	o.endLambda()
	l.level = o.bracketLevel(first)
	if !inline {
		// Godot checks the indentation of the line after a lambda body against
		// the enclosing blocks, and refuses the level of a nested bracket.
		l.level = o.innermost().level
	}
	return nil
}

func (o *outliner) start() {
	first := len(o.lines) - 1
	l := &o.lines[first]
	l.level = o.innermost().level
	l.block = o.open[len(o.open)-1]
	l.starts = true
	o.stmt = statement{first: first, level: l.level, body: l.level + 1}
	o.top().function = noFunction
}

func (o *outliner) column(first token) (column, error) {
	if first.indent == "" {
		return 0, nil
	}
	if o.indent == 0 {
		o.indent = first.indent[0]
	}
	if strings.Trim(first.indent, string(o.indent)) != "" {
		return 0, errorAt(first.line, "indentation mixes tabs and spaces")
	}
	return width(first.indent), nil
}

func width(indent string) column {
	return column(len(indent) + strings.Count(indent, "\t")*(tabWidth-1))
}

func (o *outliner) token(l *line, t token) error {
	if t.kind == comment {
		return nil
	}
	o.classify(t)
	switch {
	case t.opens():
		o.frames = append(o.frames, frame{kind: bracketFrame, open: t, level: l.level, function: noFunction})
	case t.closes():
		if o.inLambda() {
			o.endLambda()
		}
		if !o.inBrackets() || !slices.Contains(brackets, o.top().open.text+t.text) {
			return errorAt(t.line, "unexpected %q", t.text)
		}
		o.frames = o.frames[:len(o.frames)-1]
	case t.is("func"):
		o.top().function = l.level
	case t.is(":"):
		o.colon()
	case t.is(",") && o.inLambda() && !o.inPattern():
		o.endLambda()
	}
	o.prev = t
	return nil
}

func (o *outliner) colon() {
	function := o.top().function
	o.top().function = noFunction
	switch {
	case function != noFunction && o.inBrackets():
		o.frames = append(o.frames, frame{
			kind:     lambdaFrame,
			open:     o.top().open,
			function: noFunction,
			blocks:   len(o.open),
			outer:    o.stmt,
		})
		o.stmt = statement{level: function, keyword: "func", body: function + 1}
	case function != noFunction:
		o.stmt.body = function + 1
	case !o.inBrackets():
		o.stmt.colon = true
	}
}

func (o *outliner) endLambda() {
	o.open = o.open[:o.top().blocks]
	o.stmt = o.top().outer
	o.frames = o.frames[:len(o.frames)-1]
}

// inPattern reports whether the current token is in a match pattern, where a
// comma does not end the lambda around it.
func (o *outliner) inPattern() bool {
	return len(o.open) > o.top().blocks && o.innermost().header == "match" && !o.stmt.colon
}

func (o *outliner) classify(t token) {
	if o.inBrackets() || o.stmt.keyword != "" || t.kind == annotation || t.kind == continuation ||
		t.is("static") || t.is("(") && o.prev.kind == annotation {
		return
	}
	o.stmt.keyword = t.text
	o.lines[o.stmt.first].keyword = t.text
}

// placeComments sets the level of the comment lines read since the last
// statement, where next is the level of the line after them. A comment stays in
// the innermost block it is indented to, among the blocks in before that have
// now ended.
func (o *outliner) placeComments(before []blockID, next level) {
	for _, index := range o.comments {
		l := &o.lines[index]
		l.level = next
		if before == nil {
			continue
		}
		l.block = o.open[len(o.open)-1]
		for i := len(before) - 1; i >= len(o.open); i-- {
			if b := o.blocks[before[i]]; b.column <= width(l.tokens[0].indent) {
				l.level, l.block = b.level, before[i]
				break
			}
		}
	}
	o.comments = o.comments[:0]
}
