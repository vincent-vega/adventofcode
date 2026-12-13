package main

import (
	"adventofcode/internal/aoc"
	"fmt"
	"log"
	"os"
)

func part1(lines []string) int { return 0 }
func part2(lines []string) int { return 0 }

func main() {
	lines, err := aoc.ReadLines(os.Args[1])
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(part1(lines))
	fmt.Println(part2(lines))
}
