package day1

import (
	"bufio"
	"fmt"
	"os"
	"slices"
	"strings"
)

type kv struct {
	id string
	n  int
}

func Day1(idfile *os.File, mostCommon bool) int {
	counts := map[string]int{}
	sc := bufio.NewScanner(idfile)
	for sc.Scan() {
		if id := strings.TrimSpace(sc.Text()); id != "" {
			counts[id]++
		}
	}

	var all []kv
	for id, n := range counts {
		all = append(all, kv{id, n})
	}
	slices.SortFunc(all, func(a, b kv) int {
		if mostCommon {
			return b.n - a.n
		} else {
			return a.n - b.n
		}
	})

	prod := 1
	for _, e := range all[:3] {
		var v int
		_, _ = fmt.Sscan(e.id, &v)
		prod *= v
	}

	return prod
}
