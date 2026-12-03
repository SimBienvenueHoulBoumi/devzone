package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestReadGoVersion(t *testing.T) {
	dir := t.TempDir()
	df := filepath.Join(dir, "Dockerfile")
	content := "FROM ubuntu\nARG GO_VERSION=1.23.4\nRUN echo ok\n"
	if err := os.WriteFile(df, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := readGoVersion(df)
	if err != nil {
		t.Fatal(err)
	}
	if got != "1.23.4" {
		t.Fatalf("want 1.23.4, got %q", got)
	}
}

func TestReadGoVersionMissing(t *testing.T) {
	dir := t.TempDir()
	df := filepath.Join(dir, "Dockerfile")
	if err := os.WriteFile(df, []byte("FROM ubuntu\nRUN echo ok\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	_, err := readGoVersion(df)
	if err == nil {
		t.Fatal("want error for missing ARG GO_VERSION")
	}
}

func TestSha256File(t *testing.T) {
	dir := t.TempDir()
	f := filepath.Join(dir, "test.bin")
	if err := os.WriteFile(f, []byte("hello"), 0o644); err != nil {
		t.Fatal(err)
	}
	sum, err := sha256File(f)
	if err != nil {
		t.Fatal(err)
	}
	const want = "2cf24dba5fb0a30e26e83b2ac5b9e29e1b161e5c1fa7425e73043362938b9824"
	if sum != want {
		t.Fatalf("want %s, got %s", want, sum)
	}
}

func TestCopyFile(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "src.txt")
	dst := filepath.Join(dir, "sub", "dst.txt")
	if err := os.WriteFile(src, []byte("content"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := copyFile(src, dst, 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(dst)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "content" {
		t.Fatalf("want content, got %q", string(got))
	}
}

// Without the devcontainer Dockerfile (devzone-core), the go directive of go.mod
// gives the version.
func TestGoVersionOfFallsBackToGoMod(t *testing.T) {
	repo := t.TempDir()
	core := filepath.Join(repo, "core")
	if err := os.MkdirAll(core, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(core, "go.mod"), []byte("module x\n\ngo 1.27\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := goVersionOf(repo, core)
	if err != nil {
		t.Fatal(err)
	}
	if got != "1.27" {
		t.Fatalf("want 1.27, got %q", got)
	}
}
