package day1

import (
	"os"
	"testing"
)

func TestPart1(t *testing.T) {
	f, err := os.Open("test.txt")
	if err != nil {
		panic(err)
	}
	defer f.Close()

	got := Day1(f, true) // most common
	want := 186276
	if got != want {
		t.Errorf("Part 1 result = %d, want %d", got, want)
	}
}

func TestPart2(t *testing.T) {
	f, err := os.Open("test.txt")
	if err != nil {
		panic(err)
	}
	defer f.Close()

	got := Day1(f, false) // least common
	want := 193050
	if got != want {
		t.Errorf("Part 1 result = %d, want %d", got, want)
	}
}
