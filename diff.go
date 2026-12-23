package main

import (
	"fmt"
	"slices"
	"strings"
)

// operation is the first character of a line in a unified diff.
type operation byte

const (
	keep   operation = ' '
	remove operation = '-'
	add    operation = '+'
)

type edit struct {
	op   operation
	text string
}

// unifiedDiff compares a file with its formatted text. Formatting adds, removes
// and rewrites lines but only adds or removes blank ones, so lines pair up in
// order without a general diff.
func unifiedDiff(name, before, after string) string {
	const context = 3
	edits := pairLines(slices.Collect(strings.Lines(before)), slices.Collect(strings.Lines(after)))
	var out strings.Builder
	fmt.Fprintf(&out, "--- %s.orig\n+++ %s\n", name, name)
	oldLine, newLine := 1, 1
	for start := 0; start < len(edits); {
		end, last := start, -1
		for ; end < len(edits) && (last < 0 || end-last <= 2*context); end++ {
			if edits[end].op != keep {
				last = end
			}
		}
		if last < 0 {
			break
		}
		first := start
		for edits[first].op == keep {
			first++
		}
		from, to := max(start, first-context), min(len(edits), last+context+1)
		oldLine += from - start
		newLine += from - start
		var removed, added int
		for _, e := range edits[from:to] {
			if e.op != add {
				removed++
			}
			if e.op != remove {
				added++
			}
		}
		fmt.Fprintf(&out, "@@ -%s +%s @@\n", span(oldLine, removed), span(newLine, added))
		for _, e := range edits[from:to] {
			out.WriteByte(byte(e.op))
			out.WriteString(e.text)
			if !strings.HasSuffix(e.text, "\n") {
				out.WriteString("\n\\ No newline at end of file\n")
			}
		}
		oldLine += removed
		newLine += added
		start = to
	}
	return out.String()
}

func span(line, count int) string {
	if count == 0 {
		line--
	}
	return fmt.Sprintf("%d,%d", line, count)
}

func pairLines(before, after []string) []edit {
	var edits, added []edit
	isBlank := func(s string) bool { return strings.TrimSpace(s) == "" }
	for len(before) > 0 || len(after) > 0 {
		if len(before) > 0 && len(after) > 0 && before[0] == after[0] {
			edits = append(append(edits, added...), edit{keep, before[0]})
			added = added[:0]
			before, after = before[1:], after[1:]
			continue
		}
		blankAdded := len(before) == 0 || len(after) > 0 && isBlank(after[0]) && !isBlank(before[0])
		blankRemoved := len(after) == 0 || len(before) > 0 && isBlank(before[0]) && !isBlank(after[0])
		if !blankAdded {
			edits = append(edits, edit{remove, before[0]})
			before = before[1:]
		}
		if !blankRemoved {
			added = append(added, edit{add, after[0]})
			after = after[1:]
		}
	}
	return append(edits, added...)
}
