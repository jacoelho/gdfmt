# Layout

## LAY-1 Line breaks

Rule: gdfmt keeps the author's line breaks.
Case: a 140-column call written on one line, and a three-element array the author spread over three lines.
Rejected: The call is wrapped inside its brackets and the array keeps its breaks. | The call is wrapped and the array is joined onto one line.

## LAY-3 Indentation

Rule: Each block level is indented with one tab.
Case: a function body written with four spaces.

## LAY-4 Continuation lines

Rule: A line inside brackets is indented one tab deeper than the line that opened them.
Case: the second line of `foo(` holds `bar,`.

## LAY-5 Closing bracket

Rule: A line that starts with a closing bracket aligns with the line that opened it.
Case: `)` alone on the line after the last argument.

## LAY-6 Lambda bodies

Rule: A multi-line lambda body is indented one tab deeper than the line holding its `func`.
Case: `func(i: int) -> float:` starting a line inside `map(`.

## LAY-7 One-line blocks

Rule: A block written on its header line stays there.
Case: `for i in 4: await process_frame`.

## LAY-8 Blank lines around functions

Rule: Exactly two blank lines separate a function or inner class from its neighbours at the top level.
Case: two functions with no blank line between them.

## LAY-9 Comments above functions

Rule: Blank lines go above the comment block attached to a function, never between them.
Case: a `##` comment directly above `func run()`.

## LAY-10 Other blank lines

Rule: Runs of blank lines inside a function shrink to one.
Case: three blank lines between two statements.

## LAY-11 Trailing comments

Rule: A comment after code is preceded by two spaces.
Case: `var a = 1 # one`.

## LAY-12 Dictionary braces

Rule: No space is placed inside the braces of a dictionary.
Case: `{ "a": 1 }` becomes `{"a": 1}`.

## LAY-13 Line endings

Rule: Output uses LF line endings outside strings and ends with one newline.
Case: a file saved with CRLF and no final newline.

## LAY-14 Line after a lambda body

Rule: Inside brackets, the line after a multi-line lambda body is indented like the enclosing statement, because Godot refuses other levels.
Case: `, 1)` on the line after a lambda body inside `map(`.

## LAY-15 Enum braces

Rule: One space is placed inside the braces of an enum that has values.
Case: `enum Fold {FLAT, FRONT}` becomes `enum Fold { FLAT, FRONT }`.

## LAY-16 Functions in inner classes

Rule: Exactly one blank line separates a function from its neighbours inside an inner class.
Case: two methods of `class Inner` with no blank line between them.

## LAY-17 Blank lines between other declarations

Rule: Runs of blank lines between other top-level declarations shrink to one.
Case: three blank lines between two `const` lines.

## LAY-18 Blank lines at the edge of a block

Rule: Blank lines directly after a block header or opening bracket, or before a closing bracket, are removed.
Case: a blank line between `func run():` and its first statement.

## LAY-19 Backslash continuation

Rule: A line after a backslash is indented one tab deeper than its statement.
Case: `var a = 1 + \` followed by `2`.

## LAY-20 Comments on their own line

Rule: A comment line belongs to the deepest open block that it is indented to.
Case: a comment after the last statement of an `if`, aligned with the `if`.

## LAY-21 Minus before a number

Rule: A space between a unary sign and a number that starts with a digit is kept.
Case: `- 2 ** 2` is -4 and `-2 ** 2` is 4 in Godot.

## LAY-22 Default arguments

Rule: One space is placed on each side of `=` in default arguments.
Case: `func f(a=1)` becomes `func f(a = 1)`.

## LAY-23 End of a region above a function

Rule: The blank lines go between `#endregion` and the function below it.
Case: `#endregion` is on the line directly above `func f():`.
