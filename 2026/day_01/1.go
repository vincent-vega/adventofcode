package main

import (
	"adventofcode/internal/aoc"
	"cmp"
	"fmt"
	"log"
	"maps"
	"os"
	"slices"
	"strconv"
)

func main() {
	lines, err := aoc.ReadLines(os.Args[1])
	if err != nil {
		log.Fatal(err)
	}
	counts := map[int]int{}
	for _, s := range lines {
		n, err := strconv.Atoi(s)
		if err != nil {
			log.Fatalf("parse %q: %v", s, err)
		}
		counts[n]++
	}
	keys := slices.Collect(maps.Keys(counts))
	slices.SortFunc(keys, func(a, b int) int {
		return cmp.Compare(counts[a], counts[b])
	})
	fmt.Println(keys[len(keys)-1] * keys[len(keys)-2] * keys[len(keys)-3]) // 51261734
	fmt.Println(keys[0] * keys[1] * keys[2])                               // 317759715
}
