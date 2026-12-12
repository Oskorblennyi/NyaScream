package main

import (
	"archive/zip"
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func put(t *testing.T, root, n, s string) {
	t.Helper()
	p := filepath.Join(root, filepath.FromSlash(n))
	if e := os.MkdirAll(filepath.Dir(p), 0755); e != nil {
		t.Fatal(e)
	}
	if e := os.WriteFile(p, []byte(s), 0644); e != nil {
		t.Fatal(e)
	}
}
func read(t *testing.T, root, n, s string) {
	t.Helper()
	b, e := os.ReadFile(filepath.Join(root, filepath.FromSlash(n)))
	if e != nil || string(b) != s {
		t.Fatalf("%s got %q %v", n, b, e)
	}
}
func root(t *testing.T) string {
	t.Helper()
	r := t.TempDir()
	put(t, r, "WowFlashWindow.exe", "original client")
	return r
}
func TestInstallAndUpdate(t *testing.T) {
	r := root(t)
	f := map[string][]byte{"Interface/AddOns/NyaScream/NyaScream.lua": []byte("new"), "NyaScream/NyaScream.exe": []byte("exe")}
	put(t, r, "WTF/Account/User/SavedVariables/NyaScream.lua", "settings")
	put(t, r, "NyaScream/Sounds/Custom.wav", "custom")
	put(t, r, "Interface/AddOns/NyaScream/NyaScream.lua", "old")
	if e := deploy(r, f); e != nil {
		t.Fatal(e)
	}
	read(t, r, "Interface/AddOns/NyaScream/NyaScream.lua", "new")
	read(t, r, "NyaScream/NyaScream.exe", "exe")
	read(t, r, "WTF/Account/User/SavedVariables/NyaScream.lua", "settings")
	read(t, r, "NyaScream/Sounds/Custom.wav", "custom")
	read(t, r, "WowFlashWindow.exe", "original client")
	if e := deploy(r, f); e != nil {
		t.Fatal(e)
	}
}
func TestRemovePreservesUserFiles(t *testing.T) {
	r := root(t)
	f := map[string][]byte{"Interface/AddOns/NyaScream/NyaScream.lua": []byte("new"), "NyaScream/NyaScream.exe": []byte("exe")}
	if e := deploy(r, f); e != nil {
		t.Fatal(e)
	}
	put(t, r, "NyaScream/Sounds/Custom.wav", "custom")
	put(t, r, "WTF/config.wtf", "settings")
	if e := removeFiles(r, f); e != nil {
		t.Fatal(e)
	}
	for n := range f {
		if _, e := os.Stat(filepath.Join(r, filepath.FromSlash(n))); !os.IsNotExist(e) {
			t.Fatal(n, e)
		}
	}
	read(t, r, "NyaScream/Sounds/Custom.wav", "custom")
	read(t, r, "WTF/config.wtf", "settings")
	read(t, r, "WowFlashWindow.exe", "original client")
	if e := removeFiles(r, f); e != nil {
		t.Fatal(e)
	}
}
func TestInvalidRoot(t *testing.T) {
	r := t.TempDir()
	if e := deploy(r, map[string][]byte{"NyaScream/test": []byte("x")}); e == nil {
		t.Fatal("accepted invalid root")
	}
	put(t, r, "Wow.exe", "client")
	if !validRoot(r) {
		t.Fatal("regular client not detected")
	}
}
func TestPaths(t *testing.T) {
	r := root(t)
	for _, n := range []string{"WTF/Config.wtf", "NyaScream/../Wow.exe", "NyaScream//x", "NyaScream/x:stream", "NyaScream/./x", "Interface/AddOns/Other/x", "NyaScream/../../x", `NyaScream/a\b`} {
		if _, e := safePath(r, n); e == nil {
			t.Fatal(n)
		}
	}
	put(t, r, "Interface/AddOns/NyaScream/a", "original")
	if e := deploy(r, map[string][]byte{"Interface/AddOns/NyaScream/a": []byte("new"), "NyaScream/../Wow.exe": []byte("bad")}); e == nil {
		t.Fatal("unsafe payload")
	}
	read(t, r, "Interface/AddOns/NyaScream/a", "original")
}
func TestPreflightDirectoryConflict(t *testing.T) {
	r := root(t)
	put(t, r, "NyaScream/one", "original")
	if e := os.MkdirAll(filepath.Join(r, "NyaScream", "two"), 0755); e != nil {
		t.Fatal(e)
	}
	if e := deploy(r, map[string][]byte{"NyaScream/one": []byte("new"), "NyaScream/two": []byte("bad")}); e == nil {
		t.Fatal("directory replaced")
	}
	read(t, r, "NyaScream/one", "original")
}
func TestSymlink(t *testing.T) {
	r := root(t)
	out := t.TempDir()
	if e := os.Symlink(out, filepath.Join(r, "NyaScream")); e != nil {
		t.Skip(e)
	}
	if _, e := safePath(r, "NyaScream/x"); e == nil {
		t.Fatal("link accepted")
	}
}
func TestPayload(t *testing.T) {
	b, e := os.ReadFile("payload.zip")
	if e != nil {
		t.Fatal(e)
	}
	f, e := payload(b)
	if e != nil {
		t.Fatal(e)
	}
	if len(f) != 29 {
		t.Fatalf("unexpected payload files: %d", len(f))
	}
	r := root(t)
	for n := range f {
		if _, e := safePath(r, n); e != nil {
			t.Fatal(e)
		}
	}
	if e := deploy(r, f); e != nil {
		t.Fatal(e)
	}
	for n, b := range f {
		got, e := os.ReadFile(filepath.Join(r, filepath.FromSlash(n)))
		if e != nil || !bytes.Equal(got, b) {
			t.Fatal(n, e)
		}
	}
}
func TestDuplicateArchive(t *testing.T) {
	var b bytes.Buffer
	z := zip.NewWriter(&b)
	for i := 0; i < 2; i++ {
		w, e := z.Create("NyaScream/x")
		if e != nil {
			t.Fatal(e)
		}
		w.Write([]byte("x"))
	}
	z.Close()
	_, e := payload(b.Bytes())
	if e == nil || !strings.Contains(e.Error(), "duplicate") {
		t.Fatal(e)
	}
}
