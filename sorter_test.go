package main

import (
	"reflect"
	"testing"
)

func TestSortAlphabetical(t *testing.T) {
	counts := map[string]int{
		"миша":  1,
		"алёна": 2,
		"дима":  1,
	}
	got := SortAlphabetical(counts)
	want := []NameCount{
		{Name: "алёна", Count: 2},
		{Name: "дима", Count: 1},
		{Name: "миша", Count: 1},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("SortAlphabetical() = %v, want %v", got, want)
	}
}

func TestSortByFrequency(t *testing.T) {
	counts := map[string]int{
		"миша":  1,
		"алёна": 3,
		"дима":  2,
		"ваня":  1,
	}
	got := SortByFrequency(counts)
	want := []NameCount{
		{Name: "алёна", Count: 3},
		{Name: "дима", Count: 2},
		{Name: "ваня", Count: 1},
		{Name: "миша", Count: 1},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("SortByFrequency() = %v, want %v", got, want)
	}
}

func TestSortEmpty(t *testing.T) {
	if got := SortAlphabetical(map[string]int{}); len(got) != 0 {
		t.Errorf("SortAlphabetical(empty) = %v, want empty slice", got)
	}
	if got := SortByFrequency(map[string]int{}); len(got) != 0 {
		t.Errorf("SortByFrequency(empty) = %v, want empty slice", got)
	}
}

func TestSortByFrequencyDeterministic(t *testing.T) {
	counts := map[string]int{
		"г": 1, "е": 1, "а": 1, "б": 1, "д": 1, "в": 1,
	}
	first := SortByFrequency(counts)
	for i := 0; i < 20; i++ {
		got := SortByFrequency(counts)
		if !reflect.DeepEqual(got, first) {
			t.Fatalf("sort order changed across runs: %v vs %v", first, got)
		}
	}
}
