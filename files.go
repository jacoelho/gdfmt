package main

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// visitScripts calls visit with path itself when it is a file, and with the .gd
// files below it when it is a directory. It skips directories that Godot does
// not import.
func visitScripts(path string, visit func(name string, err error)) {
	info, err := os.Stat(path)
	if err != nil || !info.IsDir() {
		visit(path, err)
		return
	}
	// The separator makes WalkDir enter a path that is a symbolic link.
	root := path + string(filepath.Separator)
	_ = filepath.WalkDir(root, func(name string, entry fs.DirEntry, err error) error {
		switch {
		case err != nil:
			visit(name, err)
		case entry.IsDir():
			if name != root && ignored(name) {
				return fs.SkipDir
			}
		case entry.Type().IsRegular() && filepath.Ext(name) == ".gd":
			visit(name, nil)
		}
		return nil
	})
}

func ignored(dir string) bool {
	if strings.HasPrefix(filepath.Base(dir), ".") {
		return true
	}
	_, err := os.Stat(filepath.Join(dir, ".gdignore"))
	return err == nil
}

// replaceFile swaps in the new content with a rename, so an interrupted write
// leaves the old file whole.
func replaceFile(name string, content string) (err error) {
	target, err := filepath.EvalSymlinks(name)
	if err != nil {
		return err
	}
	// A rename succeeds on a read-only file, so opening it checks the permission.
	file, err := os.OpenFile(target, os.O_WRONLY, 0)
	if err != nil {
		return err
	}
	info, err := file.Stat()
	if err = errors.Join(err, file.Close()); err != nil {
		return err
	}
	temp, err := os.CreateTemp(filepath.Dir(target), ".gdfmt-*")
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			temp.Close()
			os.Remove(temp.Name())
		}
	}()
	if _, err = temp.WriteString(content); err != nil {
		return err
	}
	if err = temp.Chmod(info.Mode().Perm()); err != nil {
		return err
	}
	if err = temp.Sync(); err != nil {
		return err
	}
	if err = temp.Close(); err != nil {
		return err
	}
	return os.Rename(temp.Name(), target)
}
