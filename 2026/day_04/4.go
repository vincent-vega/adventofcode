package main

import (
	"adventofcode/internal/aoc"
	"fmt"
	"log"
	"os"
	"strings"
)

func minInstructions(barCode string) int {
	uniqueColors := map[byte]bool{}
	for _, c := range []byte(barCode) {
		if c != '?' {
			uniqueColors[c] = true
		}
	}
	if len(uniqueColors) == 0 {
		return 1
	}
	count := len(uniqueColors)
next:
	for {
		slots := map[int]byte{}
		for i, c := range []byte(barCode) {
			if c != '?' {
				if v, ok := slots[i%count]; !ok {
					slots[i%count] = c
				} else if v != c {
					count++
					continue next
				}
			}
		}
		return count
	}
}

func part1(barCodes []string) int {
	counter := map[string]int{}
	for _, code := range barCodes {
		counter[code]++
	}
	count := 0
	for code, n := range counter {
		count += minInstructions(code) * n
	}
	return count
}

func part2(barCodes []string) int {
	return minInstructions(strings.Join(barCodes, ""))
}

func main() {
	barCodes, err := aoc.ReadLines(os.Args[1])
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(part1(barCodes)) // 8221
	fmt.Println(part2(barCodes)) // 1837
}
