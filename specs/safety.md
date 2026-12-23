# Safety

## SAFE-1 Tokens are never changed

Rule: Formatting changes only whitespace, so every token and comment keeps its text and order.
Case: `["a", 'b',]` keeps both quote styles and the trailing comma.

## SAFE-2 Output is checked before use

Rule: A result whose tokens, comments or block structure differ from the input is an error, and the file stays untouched.
Case: a formatter defect would turn `func(i)` into `func func(i)`.

## SAFE-3 Second run

Rule: Formatting already formatted code changes nothing.
Case: running the tool twice over a project reports no file on the second run.

## SAFE-4 Unreadable source

Rule: A file with an unclosed string, unbalanced brackets or inconsistent indentation is reported with its line and left untouched.
Case: `foo.gd` ends inside `print("hello`.

## SAFE-5 Supported language version

Rule: The supported language is GDScript as accepted by Godot 4.8.
Case: `var a := [1].map(func(i): return i)`, which Godot 3 cannot read.

## SAFE-6 Interrupted write

Rule: A file holds either its old content or its full new content after an interrupted write.
Case: the process is killed while it writes `main.gd`.

## SAFE-7 Whitespace at the end of a comment

Rule: Whitespace at the end of a comment is removed.
Case: `# note` followed by three spaces.

## SAFE-8 Byte order mark

Rule: A UTF-8 byte order mark at the start of a file is removed.
Case: a script saved by an editor that writes the mark.

## SAFE-9 Merge conflict markers

Rule: A file with a merge conflict marker is reported with its line and left untouched.
Case: a line that starts with `<<<<<<< HEAD`.

## SAFE-10 CRLF inside strings

Rule: CRLF line endings inside a string are kept.
Case: a multi-line string in a file saved with CRLF, whose length Godot counts with the CR.

## SAFE-11 Deep nesting

Assumed: A file with a line that would be indented by more than 100 tabs is refused.
Case: a generated 60 KB file of 20,000 nested brackets, whose output would be 200 MB.
