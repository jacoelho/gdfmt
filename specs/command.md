# Command

## CMD-1 Default action on a path

Rule: The formatted text is printed, and `-w`, `-l` and `-d` write, list and show differences.
Case: `gdfmt main.gd`, where main.gd needs formatting.
Rejected: main.gd is rewritten, and `-check` only reports it.

## CMD-2 Name

Rule: The command is named `gdfmt` and leaves the installed `godot-fmt` in place.
Case: both commands are on PATH.

## CMD-3 Style options

Rule: No flag or configuration file changes the style.
Case: a user looks for a way to indent with spaces.

## CMD-4 Exit code for unformatted files

Rule: `-d` exits 1 when it shows a difference.
Case: a CI script runs `gdfmt -d .` on a project with one unformatted file.

## CMD-5 Exit code for errors

Rule: Any file that cannot be read, formatted or written, or output that cannot be printed, makes the command exit 2.
Case: one of ten files has an unclosed string.

## CMD-6 Other files after an error

Rule: The remaining files are still processed after one file fails.
Case: the second of ten files has an unclosed string.

## CMD-7 Standard input

Rule: With no path, source is read from standard input and the result is printed.
Case: an editor pipes its buffer through the command.

## CMD-8 Skipped directories

Rule: A directory scan skips hidden directories and directories that contain `.gdignore`.
Case: a project holding `.godot/` and `build/.gdignore`.

## CMD-9 Symbolic links

Rule: A directory scan does not follow symbolic links.
Case: `addons/shared` links to a directory outside the project.

## CMD-10 Exit code when listing

Rule: `-l` exits 0 even when it lists files.
Case: a script runs `gdfmt -l .` on a project with one unformatted file.

## CMD-11 Writing standard input

Rule: `-w` without a path is an error with exit code 2.
Case: `cat main.gd | gdfmt -w`.

## CMD-12 Directory named on the command line

Rule: A directory named on the command line is always scanned.
Case: `gdfmt -l build`, where `build/` contains `.gdignore`.

## CMD-13 Link named on the command line

Rule: `-w` on a symbolic link rewrites the file it points to and keeps the link.
Case: `gdfmt -w main.gd`, where main.gd links to `../shared/main.gd`.

## CMD-14 Read-only files

Assumed: `-w` reports a file without write permission as an error and leaves it unchanged.
Case: `gdfmt -w main.gd`, where main.gd has mode 444.

## CMD-15 Owner of a rewritten file

Assumed: `-w` replaces the file with a new one that belongs to the user who runs gdfmt.
Case: `sudo gdfmt -w main.gd`, where another user owns main.gd.
