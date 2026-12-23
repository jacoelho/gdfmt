// Package format lays out GDScript source.
//
// Formatting chooses only the whitespace between the tokens of its input. The
// result is scanned again and compared with the input before it is returned.
package format

import (
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"
)

// SyntaxError reports source that cannot be formatted.
type SyntaxError struct {
	Message string
	Line    int
}

func (e *SyntaxError) Error() string { return fmt.Sprintf("%d: %s", e.Line, e.Message) }

func errorAt(line int, message string, args ...any) error {
	return &SyntaxError{Line: line, Message: fmt.Sprintf(message, args...)}
}

// bytesPerToken is a low estimate for typical source, so that the token slice
// rarely grows.
const bytesPerToken = 4

// Source returns src in the standard format. It returns a *SyntaxError when src
// cannot be read as GDScript.
func Source(src string) (string, error) {
	if !utf8.ValidString(src) {
		return "", errorAt(1, "source is not valid UTF-8")
	}
	src = strings.TrimPrefix(src, "\xef\xbb\xbf")
	tokens, err := scan(src, len(src)/bytesPerToken)
	if err != nil {
		return "", err
	}
	lines, blocks, err := outline(tokens)
	if err != nil {
		return "", err
	}
	output := render(lines, blocks, len(src))
	if err := verify(tokens, lines, output); err != nil {
		return "", fmt.Errorf("formatter defect, source left unchanged: %v", err) //nolint:errorlint // Wrapping would expose a *SyntaxError, but the fault is not in src.
	}
	return output, nil
}

// verify checks that output has the tokens, line breaks and block structure of
// the source it was made from.
func verify(tokens []token, lines []line, output string) error {
	result, err := scan(output, len(tokens))
	if err != nil {
		return err
	}
	if len(result) != len(tokens) {
		return errors.New("the number of tokens would change")
	}
	for i, t := range tokens {
		if r := result[i]; r.kind != t.kind || r.text != t.text || r.startsLine() != t.startsLine() {
			return errorAt(t.line, "%q would change", t.text)
		}
	}
	after, _, err := outline(result)
	if err != nil {
		return err
	}
	for i, l := range lines {
		if a := after[i]; a.depth != l.depth || a.level != l.level || a.starts != l.starts {
			return errorAt(l.tokens[0].line, "the block structure would change")
		}
	}
	return nil
}
