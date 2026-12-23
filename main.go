// Gdfmt formats GDScript source.
//
// Without a path it formats standard input. Given a file it formats that file,
// and given a directory all .gd files below it. By default it prints the result.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/jacoelho/gdfmt/internal/format"
)

type exitCode int

const (
	success exitCode = iota
	differs
	failed
)

func main() {
	os.Exit(int(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr)))
}

func run(args []string, stdin io.Reader, stdout, stderr io.Writer) exitCode {
	flags := flag.NewFlagSet("gdfmt", flag.ContinueOnError)
	flags.SetOutput(stderr)
	flags.Usage = func() {
		fmt.Fprintln(stderr, "usage: gdfmt [flags] [path ...]")
		flags.PrintDefaults()
	}
	list := flags.Bool("l", false, "list files whose formatting differs from gdfmt's")
	write := flags.Bool("w", false, "write result to (source) file instead of stdout")
	showDiff := flags.Bool("d", false, "display diffs instead of rewriting files")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return success
		}
		return failed
	}

	code := success
	fail := func(err error) {
		fmt.Fprintln(stderr, err)
		code = failed
	}
	process := func(name, src string) error {
		formatted, err := format.Source(src)
		if err != nil {
			if _, ok := errors.AsType[*format.SyntaxError](err); ok {
				return fmt.Errorf("%s:%w", name, err)
			}
			return fmt.Errorf("%s: %w", name, err)
		}
		if !*list && !*write && !*showDiff {
			_, err := io.WriteString(stdout, formatted)
			return err
		}
		if src == formatted {
			return nil
		}
		if *list {
			if _, err := fmt.Fprintln(stdout, name); err != nil {
				return err
			}
		}
		if *write {
			if err := replaceFile(name, formatted); err != nil {
				return err
			}
		}
		if *showDiff {
			code = max(code, differs)
			if _, err := io.WriteString(stdout, unifiedDiff(name, src, formatted)); err != nil {
				return err
			}
		}
		return nil
	}

	if flags.NArg() == 0 {
		if *write {
			fail(errors.New("gdfmt: cannot use -w with standard input"))
			return code
		}
		src, err := io.ReadAll(stdin)
		if err == nil {
			err = process("<standard input>", string(src))
		}
		if err != nil {
			fail(err)
		}
		return code
	}
	for _, path := range flags.Args() {
		visitScripts(path, func(name string, err error) {
			var src []byte
			if err == nil {
				src, err = os.ReadFile(name)
			}
			if err == nil {
				err = process(name, string(src))
			}
			if err != nil {
				fail(err)
			}
		})
	}
	return code
}
