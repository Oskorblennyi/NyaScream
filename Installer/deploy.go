package main

import (
	"archive/zip"
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

func validRoot(root string) bool {
	if root == "" || !filepath.IsAbs(root) {
		return false
	}
	for _, n := range []string{"Wow.exe", "WowFlashWindow.exe", "wow-64.exe"} {
		if s, e := os.Stat(filepath.Join(root, n)); e == nil && s.Mode().IsRegular() {
			return true
		}
	}
	return false
}
func safePath(root, name string) (string, error) {
	if !strings.HasPrefix(name, "Interface/AddOns/NyaScream/") && !strings.HasPrefix(name, "NyaScream/") {
		return "", fmt.Errorf("invalid payload path: %s", name)
	}
	if strings.ContainsAny(name, `\:`) || !filepath.IsLocal(filepath.FromSlash(name)) {
		return "", fmt.Errorf("unsafe path: %s", name)
	}
	for _, p := range strings.Split(name, "/") {
		if p == "" || p == "." || p == ".." {
			return "", fmt.Errorf("unsafe path: %s", name)
		}
	}
	dst := filepath.Join(root, filepath.FromSlash(name))
	cur := root
	for _, p := range strings.Split(name, "/") {
		cur = filepath.Join(cur, p)
		s, e := os.Lstat(cur)
		if e == nil && s.Mode()&os.ModeSymlink != 0 {
			return "", fmt.Errorf("symbolic link: %s", cur)
		}
		if e != nil && !os.IsNotExist(e) {
			return "", e
		}
	}
	return dst, nil
}
func payload(data []byte) (map[string][]byte, error) {
	z, e := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if e != nil {
		return nil, e
	}
	out := map[string][]byte{}
	for _, f := range z.File {
		if !f.Mode().IsRegular() || f.UncompressedSize64 > 20<<20 {
			return nil, fmt.Errorf("invalid file: %s", f.Name)
		}
		if _, ok := out[f.Name]; ok {
			return nil, fmt.Errorf("duplicate file")
		}
		r, e := f.Open()
		if e != nil {
			return nil, e
		}
		b, e := io.ReadAll(io.LimitReader(r, 20<<20+1))
		r.Close()
		if e != nil {
			return nil, e
		}
		if uint64(len(b)) != f.UncompressedSize64 {
			return nil, fmt.Errorf("length mismatch")
		}
		out[f.Name] = b
	}
	return out, nil
}

type change struct {
	dst, backup string
	placed      bool
}

// All files are staged before any replacement. Existing unrelated files are untouched.
func deploy(root string, files map[string][]byte) error {
	if !validRoot(root) {
		return fmt.Errorf("не найден Wow.exe или WowFlashWindow.exe")
	}
	stage, e := os.MkdirTemp(root, ".nya-install-")
	if e != nil {
		return e
	}
	cleanup := true
	defer func() {
		if cleanup {
			os.RemoveAll(stage)
		}
	}()
	type item struct{ dst, src, bak string }
	items := []item{}
	for name, b := range files {
		dst, e := safePath(root, name)
		if e != nil {
			return e
		}
		if s, e := os.Stat(dst); e == nil && !s.Mode().IsRegular() {
			return fmt.Errorf("не обычный файл: %s", dst)
		} else if e != nil && !os.IsNotExist(e) {
			return e
		}
		i := len(items)
		src := filepath.Join(stage, fmt.Sprintf("new-%d", i))
		bak := filepath.Join(stage, fmt.Sprintf("old-%d", i))
		if e = os.WriteFile(src, b, 0644); e != nil {
			return e
		}
		items = append(items, item{dst, src, bak})
	}
	changes := []change{}
	fail := func(cause error) error {
		var errs []string
		for i := len(changes) - 1; i >= 0; i-- {
			c := changes[i]
			if c.placed {
				if e := os.Remove(c.dst); e != nil {
					errs = append(errs, e.Error())
				}
			}
			if c.backup != "" {
				if e := os.Rename(c.backup, c.dst); e != nil {
					errs = append(errs, e.Error())
				}
			}
		}
		if len(errs) > 0 { // preserve backup files by moving them out of the stage directory
			cleanup = false
			rescue := stage + "-recovery"
			if e := os.Rename(stage, rescue); e != nil {
				return fmt.Errorf("%v; rollback failed: %v; backup move failed: %v", cause, errs, e)
			}
			return fmt.Errorf("%v; rollback failed: %v; backups: %s", cause, errs, rescue)
		}
		return cause
	}
	for _, it := range items {
		if e := os.MkdirAll(filepath.Dir(it.dst), 0755); e != nil {
			return fail(e)
		}
		c := change{dst: it.dst}
		if _, e := os.Stat(it.dst); e == nil {
			if e = os.Rename(it.dst, it.bak); e != nil {
				return fail(e)
			}
			c.backup = it.bak
		} else if !os.IsNotExist(e) {
			return fail(e)
		}
		changes = append(changes, c)
		if e = os.Rename(it.src, it.dst); e != nil {
			return fail(e)
		}
		changes[len(changes)-1].placed = true
	}
	return nil
}
func removeFiles(root string, files map[string][]byte) error {
	if !validRoot(root) {
		return fmt.Errorf("не найден клиент WoW")
	}
	// Preflight every path; never recursively delete user directories.
	paths := []string{}
	dirs := map[string]bool{}
	for n := range files {
		p, e := safePath(root, n)
		if e != nil {
			return e
		}
		if s, e := os.Lstat(p); e == nil && !s.Mode().IsRegular() {
			return fmt.Errorf("не обычный файл: %s", p)
		} else if e != nil && !os.IsNotExist(e) {
			return e
		}
		paths = append(paths, p)
		dirs[filepath.Dir(p)] = true
	}
	for _, p := range paths {
		if e := os.Remove(p); e != nil && !os.IsNotExist(e) {
			return e
		}
	}
	for d := range dirs {
		_ = os.Remove(d)
	}
	_ = os.Remove(filepath.Join(root, "Interface", "AddOns", "NyaScream"))
	_ = os.Remove(filepath.Join(root, "NyaScream"))
	return nil
}
