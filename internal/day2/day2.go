package day2

import (
	"io"
	"strings"
)

const colors = "roygbv"

func Day2(r io.Reader, rearrange bool) int {
	data, err := io.ReadAll(r)
	if err != nil {
		panic(err)
	}

	program := strings.Map(func(c rune) rune {
		if strings.ContainsRune(colors, c) {
			return c
		}
		return -1
	}, string(data))

	if rearrange {
		return farthest(program)
	}
	return distance(program)
}

func distance(program string) int {
	pos, total := 0, 0
	for _, c := range program {
		target := strings.IndexRune(colors, c)
		d := (target - pos + 6) % 6
		if d == 0 {
			d = 6
		}
		total += d
		pos = target
	}
	return total
}

func farthest(program string) int {
	var counts [6]int
	for _, c := range program {
		counts[strings.IndexRune(colors, c)]++
	}

	pos, total := 0, 0
	for range len(program) {
		for d := 6; d >= 1; d-- {
			next := (pos + d) % 6
			if counts[next] > 0 {
				counts[next]--
				total += d
				pos = next
				break
			}
		}
	}
	return total
}
