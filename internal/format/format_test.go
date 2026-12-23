package format_test

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jacoelho/gdfmt/internal/format"
)

func TestSource(t *testing.T) {
	tests := map[string]struct{ in, want string }{
		"empty":         {"", ""},
		"final newline": {"pass", "pass\n"},
		"CRLF":          {"var a\r\nvar b\r\n", "var a\nvar b\n"},
		"CRLF inside a string is kept": {
			"var a = \"\"\"x\r\ny\"\"\"\r\nvar b = 1 + \\\r\n2 # c\r\n", "var a = \"\"\"x\r\ny\"\"\"\nvar b = 1 + \\\n\t2  # c\n",
		},
		"operators at the start of a statement": {
			"func f():\n\tvar a = b\n\t%C.d()\n\t-x.e()\n\t!g\n\tfoo(func(): return a\n\t)\n\t%D.e()\n",
			"func f():\n\tvar a = b\n\t%C.d()\n\t-x.e()\n\t!g\n\tfoo(func(): return a\n\t)\n\t%D.e()\n",
		},
		"annotation over several lines": {
			"var a\n@rpc(\n\"any_peer\",\n)\nfunc f(): pass\n",
			"var a\n\n\n@rpc(\n\t\"any_peer\",\n)\nfunc f(): pass\n",
		},
		"function after its annotation's last line": {
			"var a\n@rpc(\n\"any_peer\",\n) func f(): pass\nvar b\n",
			"var a\n\n\n@rpc(\n\t\"any_peer\",\n) func f(): pass\n\n\nvar b\n",
		},
		"annotated variable over two lines above a function": {
			"@export \\\nvar a = 1\nfunc f(): pass\n",
			"@export \\\n\tvar a = 1\n\n\nfunc f(): pass\n",
		},
		"blank line after a header over several lines": {
			"func f(\na,\nb):\n\n\tif (a\n\tand b):\n\n\t\tpass\n\tif a \\\n\tand b:\n\n\t\tpass\n",
			"func f(\n\ta,\n\tb):\n\tif (a\n\t\tand b):\n\t\tpass\n\tif a \\\n\t\tand b:\n\t\tpass\n",
		},
		"function first in a class with a header over two lines": {
			"class A \\\nextends B:\n\tfunc f(): pass\n",
			"class A \\\n\textends B:\n\tfunc f(): pass\n",
		},
		"sign before a signed number": {"var a = - -1\nvar b = - - c\n", "var a = - -1\nvar b = - -c\n"},
		"sign before a fraction":      {"var a = - .5 + -.5\n", "var a = -.5 + -.5\n"},
		"end of a named region": {
			"var a\n#endregion A\nfunc f(): pass\n", "var a\n#endregion A\n\n\nfunc f(): pass\n",
		},
		"match and when as variables": {
			"var match=[1]\nvar when = match [0]\nfunc f():\n\tprint(match%2,when-match[0],-when)\n\twhen [0] = 1\n",
			"var match = [1]\nvar when = match[0]\n\n\nfunc f():\n\tprint(match % 2, when - match[0], -when)\n\twhen[0] = 1\n",
		},
		"bracket after a lambda at the depth of the body":       {"func f():\n\tg(func(x):\n\t\t\tif x:\n\t\t\t\tpass\n\t\t\t)\n\tpass\n", "func f():\n\tg(func(x):\n\t\tif x:\n\t\t\tpass\n\t)\n\tpass\n"},
		"comma after a lambda at the depth of the body":         {"func f():\n\tg(func(x):\n\t\t\tif x:\n\t\t\t\tpass\n\t\t\t, 1)\n\tpass\n", "func f():\n\tg(func(x):\n\t\tif x:\n\t\t\tpass\n\t, 1)\n\tpass\n"},
		"bracket after a lambda at the depth of a nested block": {"func f():\n\tg(func(x):\n\t\t\tif x:\n\t\t\t\tpass\n\t\t\t\t)\n\tpass\n", "func f():\n\tg(func(x):\n\t\tif x:\n\t\t\tpass\n\t)\n\tpass\n"},
		"comma after a lambda at the depth of a nested block":   {"func f():\n\tg(func(x):\n\t\t\tif x:\n\t\t\t\tpass\n\t\t\t\t, 1)\n\tpass\n", "func f():\n\tg(func(x):\n\t\tif x:\n\t\t\tpass\n\t, 1)\n\tpass\n"},
		"bracket after a lambda deeper than the body":           {"func f():\n\tg(func(x):\n\t\t\tif x:\n\t\t\t\tpass\n\t\t\t\t\t)\n\tpass\n", "func f():\n\tg(func(x):\n\t\tif x:\n\t\t\tpass\n\t)\n\tpass\n"},
		"comma after a lambda deeper than the body":             {"func f():\n\tg(func(x):\n\t\t\tif x:\n\t\t\t\tpass\n\t\t\t\t\t, 1)\n\tpass\n", "func f():\n\tg(func(x):\n\t\tif x:\n\t\t\tpass\n\t, 1)\n\tpass\n"},
		"brackets after nested lambdas":                         {"func f():\n\tg(func(x):\n\t\t\th(func(y):\n\t\t\t\t\tpass\n\t\t\t\t\t)\n\t\t\t)\n", "func f():\n\tg(func(x):\n\t\th(func(y):\n\t\t\tpass\n\t\t)\n\t)\n"},
		"match and when as keywords": {
			"func f(a):\n\tmatch [a]:\n\t\t[var b] when (b):\n\t\t\tpass\n\t\t_ when -a > 1:\n\t\t\tpass\n",
			"func f(a):\n\tmatch [a]:\n\t\t[var b] when (b):\n\t\t\tpass\n\t\t_ when -a > 1:\n\t\t\tpass\n",
		},
		"byte order mark":  {"\xef\xbb\xbfvar a\n", "var a\n"},
		"operators":        {"var a:=1+2*b\n", "var a := 1 + 2 * b\n"},
		"typed value":      {"var a:int=1\n", "var a: int = 1\n"},
		"inferred, split":  {"var a: = 1\n", "var a := 1\n"},
		"default argument": {"func f(a=1,b:int=2)->void: pass\n", "func f(a = 1, b: int = 2) -> void: pass\n"},
		"lambda":           {"var a = func (x):return x\n", "var a = func(x): return x\n"},
		"named lambda":     {"var a = func  go( x ): return x\n", "var a = func go(x): return x\n"},
		"unary minus":      {"var a = - b\n", "var a = -b\n"},
		"negative number":  {"var a = b ==-1\n", "var a = b == -1\n"},
		"minus before power keeps its meaning": {
			"var a = - 2 ** 2\nvar b = -2 ** 2\n", "var a = - 2 ** 2\nvar b = -2 ** 2\n",
		},
		"subtraction":         {"var a = b-1\n", "var a = b - 1\n"},
		"not and bang":        {"var a = ! b and not c\n", "var a = !b and not c\n"},
		"string name":         {"var a = &\"x\"\nvar b = ^\"y\"\n", "var a = &\"x\"\nvar b = ^\"y\"\n"},
		"quotes are kept":     {"var a = 'it \"is\"'\n", "var a = 'it \"is\"'\n"},
		"string with newline": {"var a = \"\"\"x\n  y  \n\"\"\"\n", "var a = \"\"\"x\n  y  \n\"\"\"\n"},
		"raw string":          {"var a = r\"\\d\\\"\" +b\n", "var a = r\"\\d\\\"\" + b\n"},
		"node paths":          {"var a = $A / B\nvar b = % C.d\n", "var a = $A/B\nvar b = %C.d\n"},
		"absolute node path":  {"var a = $ / root / A.b\n", "var a = $/root/A.b\n"},
		"node path parts":     {"var a = $%A / \"b c\" / %D / if\nvar b = %\"A\" / B\n", "var a = $%A/\"b c\"/%D/if\nvar b = %\"A\"/B\n"},
		"keyword as a name":   {"signal when (a)\nvar b = c . match (d)\n", "signal when(a)\nvar b = c.match(d)\n"},
		"modulo":              {"var a = b%c\n", "var a = b % c\n"},
		"index and call":      {"var a = b [0] (1) . c\n", "var a = b[0](1).c\n"},
		"dictionary":          {"var a = { 1 :2, b = 3 }\n", "var a = {1: 2, b = 3}\n"},
		"enum":                {"enum A {X,Y=1}\nenum {Z}\nenum E {}\n", "enum A { X, Y = 1 }\nenum { Z }\nenum E {}\n"},
		"annotation":          {"@export_range (0,1) var a\n", "@export_range(0, 1) var a\n"},
		"parenthesised keyword operand": {
			"func f():\n\treturn(1)\n", "func f():\n\treturn (1)\n",
		},
		"trailing comment": {"var a # x  \n", "var a  # x\n"},
		"range pattern":    {"var a = [1, ..]\n", "var a = [1, ..]\n"},
		"unicode name":     {"var três=1\nvar ℘=a·b\n", "var três = 1\nvar ℘ = a·b\n"},
		"end of a region": {
			"var a\n#endregion\nfunc f(): pass\n", "var a\n#endregion\n\n\nfunc f(): pass\n",
		},
		"spaces become tabs": {
			"func f():\n  if a:\n    pass\n  pass\n", "func f():\n\tif a:\n\t\tpass\n\tpass\n",
		},
		"one-line blocks stay": {"func f():\n\tif a: return\n", "func f():\n\tif a: return\n"},
		"long lines stay": {
			"var a = [" + strings.Repeat("1, ", 80) + "1]\n", "var a = [" + strings.Repeat("1, ", 80) + "1]\n",
		},
		"brackets": {
			"var a = [\n1,\n   [\n  2,\n],\n    ]\n", "var a = [\n\t1,\n\t[\n\t\t2,\n\t],\n]\n",
		},
		"continuation": {
			"var a = 1 +\\\n  2\n", "var a = 1 + \\\n\t2\n",
		},
		"multi-line lambda in a call": {
			"func f():\n  g(func():\n    pass\n    pass\n  , 1)\n", "func f():\n\tg(func():\n\t\tpass\n\t\tpass\n\t, 1)\n",
		},
		"line after a nested lambda body returns to the statement": {
			"func f():\n  g(\n    [\n      func():\n        pass,\n  1])\n",
			"func f():\n\tg(\n\t\t[\n\t\t\tfunc():\n\t\t\t\tpass,\n\t\t\t1])\n",
		},
		"match pattern inside a lambda": {
			"func f():\n\tg(func(x):\n\t\tmatch x:\n\t\t\t1,2:\n\t\t\t\tpass\n\t)\n",
			"func f():\n\tg(func(x):\n\t\tmatch x:\n\t\t\t1, 2:\n\t\t\t\tpass\n\t)\n",
		},
		"property accessors": {
			"var a:\n  get: return 1\n  set(v):\n    b = v\n", "var a:\n\tget: return 1\n\tset(v):\n\t\tb = v\n",
		},
		"blank lines around functions": {
			"var a\nfunc f():\n\tpass\nfunc g():\n\tpass\n\n\n\nvar b\n",
			"var a\n\n\nfunc f():\n\tpass\n\n\nfunc g():\n\tpass\n\n\nvar b\n",
		},
		"blank lines around methods of an inner class": {
			"class A:\n\n\tvar a\n\tfunc f():\n\t\tpass\n\n\n\tfunc g():\n\t\tpass\n",
			"class A:\n\tvar a\n\n\tfunc f():\n\t\tpass\n\n\tfunc g():\n\t\tpass\n",
		},
		"documentation stays with its function": {
			"var a\n## Doc.\n@rpc\nfunc f():\n\tpass\n", "var a\n\n\n## Doc.\n@rpc\nfunc f():\n\tpass\n",
		},
		"detached comment stays detached": {
			"var a\n# Section\n\nfunc f():\n\tpass\n", "var a\n# Section\n\n\nfunc f():\n\tpass\n",
		},
		"file annotations are not attached": {
			"@tool\nclass A:\n\tpass\n", "@tool\n\n\nclass A:\n\tpass\n",
		},
		"blank lines inside functions": {
			"func f():\n\n\tvar a\n\n\n\n\tvar b = [\n\n\t\t1,\n\n\t]\n", "func f():\n\tvar a\n\n\tvar b = [\n\t\t1,\n\t]\n",
		},
		"comments keep their block": {
			"func f():\n  if a:\n    pass\n    # inner\n  # outer\n# file\nvar b\n",
			"func f():\n\tif a:\n\t\tpass\n\t\t# inner\n\t# outer\n\n\n# file\nvar b\n",
		},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			got, err := format.Source(test.in)
			if err != nil {
				t.Fatalf("Source(%q): %v", test.in, err)
			}
			if got != test.want {
				t.Fatalf("Source(%q)\n got %q\nwant %q", test.in, got, test.want)
			}
			if again, err := format.Source(got); err != nil || again != got {
				t.Errorf("second run on %q\n got %q, %v", got, again, err)
			}
		})
	}
}

func TestSourceRefuses(t *testing.T) {
	tests := map[string]struct {
		in   string
		line int
	}{
		"unclosed string":       {"var a\nvar b = \"x\n", 2},
		"unclosed bracket":      {"var a = [\n1\n", 1},
		"wrong closing bracket": {"var a = [1)\n", 1},
		"extra closing bracket": {"var a\nvar b = 1)\n", 2},
		"mixed indentation":     {"func f():\n\tpass\n    pass\n", 3},
		"unmatched dedent":      {"func f():\n\t\tpass\n\tpass\n", 3},
		"unexpected indent":     {"var a\n\tvar b\n", 2},
		"missing block":         {"func f():\npass\n", 2},
		"missing last block":    {"var a\nfunc f():\n", 2},
		"conflict marker":       {"var a\n<<<<<<< HEAD\nvar b\n", 2},
		"marker inside a line":  {"var a = b =======c\n", 1},
		"two decimal points":    {"var a = 1.2.3\n", 1},
		"hexadecimal fraction":  {"var a = 0x1.2\n", 1},
		"deep nesting":          {strings.Repeat("[\n", 200) + strings.Repeat("]\n", 200), 102},
		"stray CR":              {"var a\rvar b\n", 1},
		"invalid character":     {"var a = ?\n", 1},
		"name after a number":   {"var a = 23test\n", 1},
		"invalid UTF-8":         {"var a = \"\xff\"\n", 1},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			got, err := format.Source(test.in)
			var syntax *format.SyntaxError
			if !errors.As(err, &syntax) {
				t.Fatalf("Source(%q) = %q, %v, want a *SyntaxError", test.in, got, err)
			}
			if syntax.Line != test.line {
				t.Errorf("Source(%q) reports line %d (%v), want line %d", test.in, syntax.Line, err, test.line)
			}
		})
	}
}

func FuzzSource(f *testing.F) {
	program, err := os.ReadFile("testdata/program.gd")
	if err != nil {
		f.Fatal(err)
	}
	f.Add(string(program))
	for _, src := range []string{"A. 0", "!! =", ". .0", "var a = $/root/A", "var a = \"\"\"x\r\ny\"\"\"\r\n"} {
		f.Add(src)
	}
	for _, src := range corpus(f) {
		f.Add(src)
	}
	visible := strings.NewReplacer("\xef\xbb\xbf", "", " ", "", "\t", "", "\r", "", "\n", "")
	f.Fuzz(func(t *testing.T, src string) {
		got, err := format.Source(src)
		if err != nil {
			if _, ok := err.(*format.SyntaxError); !ok { //nolint:errorlint // A wrapped *SyntaxError is a formatter defect.
				t.Fatalf("Source(%q): %v", src, err)
			}
			return
		}
		if visible.Replace(got) != visible.Replace(src) {
			t.Fatalf("Source(%q) changed more than whitespace: %q", src, got)
		}
		if again, err := format.Source(got); err != nil || again != got {
			t.Fatalf("Source(%q)\n first %q\nsecond %q, %v", src, got, again, err)
		}
	})
}

func TestGodotRunsFormattedProgramWithSameResult(t *testing.T) {
	godot, err := exec.LookPath("godot")
	if err != nil {
		t.Skip("godot is not installed")
	}
	src, err := os.ReadFile("testdata/program.gd")
	if err != nil {
		t.Fatal(err)
	}
	formatted, err := format.Source(string(src))
	if err != nil {
		t.Fatal(err)
	}
	if formatted == string(src) {
		t.Fatal("testdata/program.gd is already formatted, so this test shows nothing")
	}
	run := func(program string) string {
		dir := t.TempDir()
		for name, content := range map[string]string{"project.godot": "config_version=5\n", "program.gd": program} {
			if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
				t.Fatal(err)
			}
		}
		cmd := exec.CommandContext(t.Context(), godot, "--headless", "--path", dir, "-s", "res://program.gd")
		cmd.Env = append(os.Environ(), "HOME="+dir)
		out, err := cmd.CombinedOutput()
		if err != nil || strings.Contains(string(out), "ERROR") || !strings.Contains(string(out), "result ") {
			t.Fatalf("godot: %v\n%s\nprogram:\n%s", err, out, program)
		}
		return string(out)
	}
	if before, after := run(string(src)), run(formatted); before != after {
		t.Errorf("output before formatting:\n%s\nafter:\n%s", before, after)
	}
}
