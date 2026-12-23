package main

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const (
	ugly   = "var a=1\nvar b = 2\nfunc f():\n  pass"
	pretty = "var a = 1\nvar b = 2\n\n\nfunc f():\n\tpass\n"
	broken = "var a = (\n"
)

type result struct {
	code           exitCode
	stdout, stderr string
}

func gdfmt(stdin string, args ...string) result {
	var stdout, stderr strings.Builder
	code := run(args, strings.NewReader(stdin), &stdout, &stderr)
	return result{code, stdout.String(), stderr.String()}
}

func project(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for name, content := range files {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func read(t *testing.T, path string) string {
	t.Helper()
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(content)
}

func TestStandardInput(t *testing.T) {
	if got := gdfmt(ugly); got != (result{0, pretty, ""}) {
		t.Errorf("got %+v", got)
	}
	if got := gdfmt(broken); got.code != 2 || got.stdout != "" || !strings.HasPrefix(got.stderr, "<standard input>:1: ") {
		t.Errorf("broken source: got %+v", got)
	}
	if got := gdfmt(ugly, "-w"); got.code != 2 || got.stdout != "" {
		t.Errorf("-w: got %+v", got)
	}
}

func TestListNamesOnlyUnformattedFiles(t *testing.T) {
	dir := project(t, map[string]string{
		"a.gd": ugly, "b.gd": pretty, "sub/c.gd": ugly, "notes.txt": ugly,
		".hidden/d.gd": ugly, "skipped/.gdignore": "", "skipped/e.gd": ugly,
	})
	want := filepath.Join(dir, "a.gd") + "\n" + filepath.Join(dir, "sub/c.gd") + "\n"
	if got := gdfmt("", "-l", dir); got != (result{0, want, ""}) {
		t.Errorf("got %+v, want %q", got, want)
	}
	if got := gdfmt("", "-l", filepath.Join(dir, "skipped")); !strings.Contains(got.stdout, "e.gd") {
		t.Errorf("a directory named on the command line was skipped: %+v", got)
	}
	if read(t, filepath.Join(dir, "a.gd")) != ugly {
		t.Error("-l changed a file")
	}
}

func TestWriteContinuesAfterAnError(t *testing.T) {
	dir := project(t, map[string]string{"a.gd": broken, "b.gd": ugly})
	script := filepath.Join(dir, "b.gd")
	if err := os.Chmod(script, 0o755); err != nil {
		t.Fatal(err)
	}
	got := gdfmt("", "-w", dir)
	if got.code != 2 || !strings.Contains(got.stderr, "a.gd:1: ") {
		t.Errorf("got %+v", got)
	}
	if read(t, filepath.Join(dir, "a.gd")) != broken {
		t.Error("a file with an error was changed")
	}
	if content := read(t, script); content != pretty {
		t.Errorf("b.gd = %q", content)
	}
	if info, err := os.Stat(script); err != nil {
		t.Error(err)
	} else if info.Mode().Perm() != 0o755 {
		t.Errorf("mode = %v", info.Mode())
	}
	if entries, err := os.ReadDir(dir); err != nil || len(entries) != 2 {
		t.Errorf("directory holds %v, %v", entries, err)
	}
}

func TestSymbolicLinks(t *testing.T) {
	dir := project(t, map[string]string{"real/a.gd": ugly, "scan/keep.gd": pretty})
	link := filepath.Join(dir, "scan/link.gd")
	if err := os.Symlink(filepath.Join(dir, "real/a.gd"), link); err != nil {
		t.Skip(err)
	}
	if got := gdfmt("", "-w", filepath.Join(dir, "scan")); got.code != 0 || read(t, link) != ugly {
		t.Errorf("a scan followed a link: %+v", got)
	}
	if got := gdfmt("", "-w", link); got.code != 0 || read(t, filepath.Join(dir, "real/a.gd")) != pretty {
		t.Errorf("a named link was not written through: %+v", got)
	}
	if info, err := os.Lstat(link); err != nil || info.Mode()&os.ModeSymlink == 0 {
		t.Errorf("the link was replaced: %v, %v", info, err)
	}
}

func TestDiffAppliesAsAPatch(t *testing.T) {
	patch, err := exec.LookPath("patch")
	if err != nil {
		t.Skip("patch is not installed")
	}
	far := strings.Repeat("var same\n", 20)
	tests := map[string]string{
		"one change":        ugly,
		"distant changes":   "var a=1\n" + far + "var b=2\n" + far + "func f():\n\n\n  pass\n",
		"removed blanks":    "\n\n\nvar a\n\n\n\n\nvar b\n\n\n",
		"only final change": far + "var a",
		"only first change": "var a=1\n" + far,
	}
	for name, src := range tests {
		t.Run(name, func(t *testing.T) {
			dir := project(t, map[string]string{"a.gd": src})
			file := filepath.Join(dir, "a.gd")
			got := gdfmt("", "-d", file)
			if got.code != 1 || got.stderr != "" {
				t.Fatalf("got %+v", got)
			}
			cmd := exec.CommandContext(t.Context(), patch, "-s", file)
			cmd.Stdin = strings.NewReader(got.stdout)
			if out, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("patch: %v\n%s\n%s", err, out, got.stdout)
			}
			if patched, want := read(t, file), gdfmt(src).stdout; patched != want {
				t.Errorf("patched file\n got %q\nwant %q\ndiff:\n%s", patched, want, got.stdout)
			}
		})
	}
	dir := project(t, map[string]string{"a.gd": pretty})
	if got := gdfmt("", "-d", dir); got != (result{0, "", ""}) {
		t.Errorf("formatted file: got %+v", got)
	}
}

type fullDisk struct{}

func (fullDisk) Write([]byte) (int, error) { return 0, errors.New("disk full") }

func TestOutputErrorFailsTheCommand(t *testing.T) {
	name := filepath.Join(t.TempDir(), "a.gd")
	if err := os.WriteFile(name, []byte("var a=1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{name}, {"-l", name}, {"-d", name}} {
		var stderr strings.Builder
		if code := run(args, strings.NewReader(""), fullDisk{}, &stderr); code != failed {
			t.Errorf("run(%q) = %d, want %d; stderr %q", args, code, failed, stderr.String())
		}
	}
}

func TestWriteRefusesReadOnlyFile(t *testing.T) {
	name := filepath.Join(t.TempDir(), "a.gd")
	if err := os.WriteFile(name, []byte(ugly), 0o444); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr strings.Builder
	if code := run([]string{"-w", name}, strings.NewReader(""), &stdout, &stderr); code != failed {
		t.Errorf("run = %d, want %d", code, failed)
	}
	if got, err := os.ReadFile(name); err != nil || string(got) != ugly {
		t.Errorf("file holds %q, %v; want it unchanged", got, err)
	}
}
