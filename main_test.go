package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeTestFile(t *testing.T, content string) string {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "names.txt")
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("writeTestFile: %v", err)
	}
	return path
}

func TestRunAlphabetical(t *testing.T) {
	path := writeTestFile(t, "Алёна\nМиша\nАлёна\nДима\n")
	var stdout, stderr bytes.Buffer
	if code := run([]string{path}, &stdout, &stderr); code != 0 {
		t.Fatalf("exit code %d, stderr: %s", code, stderr.String())
	}
	want := "алёна:2\nдима:1\nмиша:1\n"
	if got := stdout.String(); got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

func TestRunSortByFrequency(t *testing.T) {
	path := writeTestFile(t, "Алёна\nМиша\nАлёна\nДима\n")
	var stdout, stderr bytes.Buffer
	if code := run([]string{"-sort", path}, &stdout, &stderr); code != 0 {
		t.Fatalf("exit code %d", code)
	}
	want := "алёна:2\nдима:1\nмиша:1\n"
	if got := stdout.String(); got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

func TestRunTop(t *testing.T) {
	content := strings.Repeat("Анна\n", 5) + strings.Repeat("Борис\n", 3) + "Виктор\n"
	path := writeTestFile(t, content)
	var stdout, stderr bytes.Buffer
	if code := run([]string{"-sort", "-top", "2", path}, &stdout, &stderr); code != 0 {
		t.Fatalf("exit code %d", code)
	}
	want := "анна:5\nборис:3\n"
	if got := stdout.String(); got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

func TestRunEmptyFile(t *testing.T) {
	path := writeTestFile(t, "")
	var stdout, stderr bytes.Buffer
	if code := run([]string{path}, &stdout, &stderr); code != 0 {
		t.Fatalf("exit code %d", code)
	}
	if got := stdout.String(); got != "" {
		t.Errorf("expected empty output, got %q", got)
	}
}

func TestRunFileNotFound(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if code := run([]string{"/nonexistent/file.txt"}, &stdout, &stderr); code == 0 {
		t.Error("expected non-zero exit code for missing file")
	}
}

func TestRunNoArgs(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if code := run([]string{}, &stdout, &stderr); code != 2 {
		t.Errorf("expected exit code 2, got %d", code)
	}
}

func TestRunNegativeTop(t *testing.T) {
	path := writeTestFile(t, "Анна\n")
	var stdout, stderr bytes.Buffer
	if code := run([]string{"-top", "-1", path}, &stdout, &stderr); code != 2 {
		t.Errorf("expected exit code 2, got %d", code)
	}
}