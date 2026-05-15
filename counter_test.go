package main

import (
	"errors"
	"strings"
	"testing"
)

func TestCount(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  map[string]int
	}{
		{
			name:  "empty input",
			input: "",
			want:  map[string]int{},
		},
		{
			name:  "single name",
			input: "Алёна\n",
			want:  map[string]int{"алёна": 1},
		},
		{
			name:  "example from the task",
			input: "Алёна\nМиша\nАлёна\nДима\n",
			want:  map[string]int{"алёна": 2, "миша": 1, "дима": 1},
		},
		{
			name:  "trims whitespace",
			input: "  Алёна  \n\tМиша\t\n",
			want:  map[string]int{"алёна": 1, "миша": 1},
		},
		{
			name:  "skips empty and whitespace-only lines",
			input: "Алёна\n\n\nМиша\n   \n",
			want:  map[string]int{"алёна": 1, "миша": 1},
		},
		{
			name:  "case-insensitive",
			input: "алёна\nАЛЁНА\nАлёна\n",
			want:  map[string]int{"алёна": 3},
		},
		{
			name:  "no trailing newline on last line",
			input: "Алёна\nМиша",
			want:  map[string]int{"алёна": 1, "миша": 1},
		},
		{
			name:  "latin names work too",
			input: "Anna\nIvan\nAnna\n",
			want:  map[string]int{"anna": 2, "ivan": 1},
		},
	}

	for _, tc := range tests {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			got, err := Count(strings.NewReader(tc.input))
			if err != nil {
				t.Fatalf("Count returned error: %v", err)
			}
			if !mapsEqual(got, tc.want) {
				t.Errorf("Count() = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestCountNFCNormalization(t *testing.T) {
	composed := "Алёна"         // ё = U+0451 — one code point
	decomposed := "Але\u0308на" // е + U+0308 — two code points

	input := composed + "\n" + decomposed + "\n"
	got, err := Count(strings.NewReader(input))
	if err != nil {
		t.Fatalf("Count returned error: %v", err)
	}
	if len(got) != 1 {
		t.Fatalf("expected 1 unique name after NFC normalization, got %d: %v", len(got), got)
	}
	for _, c := range got {
		if c != 2 {
			t.Errorf("expected count of 2, got %d", c)
		}
	}
}

func TestCountReaderError(t *testing.T) {
	_, err := Count(&errReader{})
	if err == nil {
		t.Fatal("expected error from failing reader, got nil")
	}
}

type errReader struct{}

func (errReader) Read(p []byte) (int, error) {
	return 0, errors.New("simulated read failure")
}

func mapsEqual(a, b map[string]int) bool {
	if len(a) != len(b) {
		return false
	}
	for k, v := range a {
		if b[k] != v {
			return false
		}
	}
	return true
}
