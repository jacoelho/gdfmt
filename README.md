# gdfmt

gdfmt formats GDScript for Godot 4.8. It works like gofmt: there is one style, and no option changes it.

gdfmt changes only whitespace. It keeps your line breaks, so it does not wrap long lines or join short ones.

## Install

gdfmt needs Go 1.27 or later.

```sh
go install github.com/jacoelho/gdfmt@latest
```

## Format your scripts

Print the formatted version of one file:

```sh
gdfmt player.gd
```

Rewrite every `.gd` file below the current directory:

```sh
gdfmt -w .
```

| Command | Result |
| --- | --- |
| `gdfmt player.gd` | Prints the formatted file |
| `gdfmt < player.gd` | Formats standard input and prints the result |
| `gdfmt -w .` | Rewrites the files that need formatting |
| `gdfmt -l .` | Lists the files that need formatting |
| `gdfmt -d .` | Shows the differences, and exits with code 1 if there are any |

`-w` replaces each changed file with a new one, which belongs to the user who runs gdfmt. It does not change read-only files.

When you give a directory, gdfmt skips hidden directories inside it and directories that contain `.gdignore`.

## Before and after

### Spacing, indentation and blank lines

Each block level is one tab. Two blank lines separate top-level functions, and a documentation comment stays with its function.

Before:

```gdscript
extends Node2D
const SPEED=200.0
enum State {IDLE,RUN}
var direction:=Vector2.ZERO # last input
func _process(delta:float)->void:
    direction=Input.get_vector("left","right","up","down")


    if direction!=Vector2.ZERO:
        position+=direction*SPEED*delta
## Returns the current state.
func state()->State:
    return State.RUN if direction else State.IDLE
```

After:

```gdscript
extends Node2D
const SPEED = 200.0
enum State { IDLE, RUN }
var direction := Vector2.ZERO  # last input


func _process(delta: float) -> void:
	direction = Input.get_vector("left", "right", "up", "down")

	if direction != Vector2.ZERO:
		position += direction * SPEED * delta


## Returns the current state.
func state() -> State:
	return State.RUN if direction else State.IDLE
```

### Lambdas inside calls

The body of a lambda is one tab deeper than the line that holds its `func`.

Before:

```gdscript
func total_scores(names:Array)->Array:
	return names.map(func(name:String)->int:
			var total:=0
			for c in name:
				total+=c.unicode_at(0)
			return total
			)
```

After:

```gdscript
func total_scores(names: Array) -> Array:
	return names.map(func(name: String) -> int:
		var total := 0
		for c in name:
			total += c.unicode_at(0)
		return total
	)
```

### Lines inside brackets

A line inside brackets is one tab deeper than the line that opened them. Node paths have no spaces.

Before:

```gdscript
func setup(menu:Control)->void:
	menu.configure({ "size":Vector2(4,-1),"tags":["a","b"] },
	$Menu / Items, true)
```

After:

```gdscript
func setup(menu: Control) -> void:
	menu.configure({"size": Vector2(4, -1), "tags": ["a", "b"]},
		$Menu/Items, true)
```

The full set of rules is in [`specs/layout.md`](specs/layout.md).

## Files it refuses

gdfmt checks its own result before it returns it. If a token, a line break or the block structure would change, it reports an error and leaves the file as it was.

It also refuses a file that it cannot read as GDScript, such as one with an unclosed bracket or a merge conflict marker. A file that needs more than 100 levels of indentation is refused too. The error names the file and line:

```text
player.gd:2: "(" is not closed
```

The exit code is then 2. gdfmt still processes the other files.

gdfmt does not check that a script is valid. It formats some code that Godot rejects, such as a string with an invalid escape.

## Use it in CI

This command fails when a file needs formatting or cannot be read:

```sh
gdfmt -d .
```

Do not use `-l` for this check, because it exits with code 0 even when it lists files.

## Development

The formatter has four steps. It builds no syntax tree.

| Step | File | Task |
| --- | --- | --- |
| scan | `internal/format/scan.go` | Split the source into tokens as Godot does |
| outline | `internal/format/outline.go` | Find the blocks, and the indentation of each line |
| render | `internal/format/print.go` | Choose the whitespace between tokens |
| verify | `internal/format/format.go` | Read the result again and compare it with the source |

Run the tests:

```sh
go test ./...
```

One test runs a script in Godot before and after formatting. It is skipped when `godot` is not on `PATH`.

The decisions about behaviour are in [`specs/`](specs).

## Licence

gdfmt is released under the [MIT licence](LICENSE).
