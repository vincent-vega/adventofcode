package main

import (
	"adventofcode/internal/aoc"
	"fmt"
	"log"
	"os"
)

type point = aoc.Point2D

func part1(trees []point, isTree map[point]bool) int {
	count := 0
	for i, p := range trees {
		for _, q := range trees[i+1:] {
			if p.Y != q.Y {
				break // trees are row-major: no more trees in this row
			}
			down := point{X: 0, Y: q.X - p.X}
			if isTree[p.Add(down)] && isTree[q.Add(down)] {
				count++
			}
		}
	}
	return count
}

func part2(trees []point, isTree map[point]bool) int {
	count := 0
	for i, p := range trees {
		for _, q := range trees[i+1:] {
			dx, dy := q.X-p.X, q.Y-p.Y
			for _, r := range [...]point{{X: -dy, Y: dx}, {X: dy, Y: -dx}} {
				if isTree[p.Add(r)] && isTree[q.Add(r)] {
					count++
				}
			}
		}
	}
	return count / 4 // each square is found once from each of its 4 sides
}

func parse(lines []string) ([]point, map[point]bool) {
	var trees []point
	isTree := map[point]bool{}
	for y, row := range lines {
		for x, c := range row {
			if c == '#' {
				p := point{X: x, Y: y}
				trees = append(trees, p)
				isTree[p] = true
			}
		}
	}
	return trees, isTree
}

func main() {
	lines, err := aoc.ReadLines(os.Args[1])
	if err != nil {
		log.Fatal(err)
	}
	trees, isTree := parse(lines)
	fmt.Println(part1(trees, isTree)) // 405
	fmt.Println(part2(trees, isTree)) // 2433
}
