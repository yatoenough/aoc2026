package day2

import (
	"bufio"
	"strings"
	"testing"

	"github.com/yatoenough/aoc2026/internal/utils"
)

func readPrograms(t *testing.T, path string) []string {
	t.Helper()
	f := utils.GetInputFile(path)
	defer f.Close()

	var programs []string
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		if p := strings.TrimSpace(sc.Text()); p != "" {
			programs = append(programs, p)
		}
	}
	return programs
}

func TestPart1(t *testing.T) {
	programs := readPrograms(t, "test1.txt")
	want := []int{16, 11, 30, 35}

	for i, p := range programs {
		got := Day2(strings.NewReader(p), false)
		if got != want[i] {
			t.Errorf("Part 1 result for %q = %d, want %d", p, got, want[i])
		}
	}
}

func TestPart2(t *testing.T) {
	programs := readPrograms(t, "test2.txt")
	want := []int{32, 33, 55, 103}

	for i, p := range programs {
		got := Day2(strings.NewReader(p), true)
		if got != want[i] {
			t.Errorf("Part 2 result for %q = %d, want %d", p, got, want[i])
		}
	}
}
