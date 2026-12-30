package main

import (
	"adventofcode/internal/aoc"
	"errors"
	"fmt"
	"log"
	"os"
	"slices"
	"strconv"
	"strings"
)

type grid map[int][]int

func (g grid) connect(a, b int) {
	if !slices.Contains(g[a], b) {
		g[a] = append(g[a], b)
	}
}

func flip(p aoc.Point2D, size int) aoc.Point2D {
	return aoc.Point2D{X: size - 1 - p.X, Y: p.Y}
}

func rotate90Deg(p aoc.Point2D, size int) aoc.Point2D {
	return aoc.Point2D{X: p.Y, Y: size - 1 - p.X}
}

func part2(lights grid, want [3]aoc.Point2D) (string, error) {
	coordinates, size, err := layout(lights)
	if err != nil {
		return "", err
	}
	c1, ok := coordinates[1]
	if !ok {
		return "", errors.New("light 1 not in grid")
	}
	c2, ok := coordinates[2]
	if !ok {
		return "", errors.New("light 2 not in grid")
	}
	c3, ok := coordinates[3]
	if !ok {
		return "", errors.New("light 3 not in grid")
	}
	c2026, ok := coordinates[2026]
	if !ok {
		return "", errors.New("light 2026 not in grid")
	}

	for range 2 {
		for range 4 {
			finalC2026, ok := checkOrientation(c1, c2, c3, c2026, want)
			if ok {
				return fmt.Sprintf("%d,%d", finalC2026.X, finalC2026.Y), nil
			}
			c1, c2, c3, c2026 = rotate90Deg(c1, size), rotate90Deg(c2, size), rotate90Deg(c3, size), rotate90Deg(c2026, size)
		}
		c1, c2, c3, c2026 = flip(c1, size), flip(c2, size), flip(c3, size), flip(c2026, size)
	}
	return "", errors.New("unable to find grid orientation")
}

func layout(lights grid) (map[int]aoc.Point2D, int, error) {
	vertexes, err := findVertexes(lights)
	if err != nil {
		return nil, 0, err
	}
	edge := findAnyEdge(lights, vertexes[0], vertexes)
	size := len(edge)
	opposite := findOppositeEdge(lights, vertexes, edge)
	coordinates := make(map[int]aoc.Point2D)
	for i, e := range edge {
		col, err := findColumn(lights, e, opposite)
		if err != nil {
			return nil, 0, fmt.Errorf("invalid grid: %w", err)
		}
		if len(col) != size {
			return nil, 0, fmt.Errorf("invalid column size: %d (%d)", len(col), size)
		}
		for j, c := range col {
			coordinates[c] = aoc.Point2D{X: i, Y: j}
		}
	}
	return coordinates, size, nil
}

func checkOrientation(c1, c2, c3, c2026 aoc.Point2D, want [3]aoc.Point2D) (aoc.Point2D, bool) {
	delta := want[0].Sub(c1)
	if c2.Add(delta) == want[1] && c3.Add(delta) == want[2] {
		return c2026.Add(delta), true
	}
	return aoc.Point2D{}, false
}

func findOppositeEdge(lights grid, vertexes, edge []int) []int {
	var oppositeVertexIndex int
	for i, v := range vertexes {
		if v != edge[0] && v != edge[len(edge)-1] {
			oppositeVertexIndex = i
			break
		}
	}
	vertexNeighbors := lights[vertexes[oppositeVertexIndex]]
	seen := map[int]bool{vertexNeighbors[0]: true}
	opposite := findEdge(lights, vertexes[oppositeVertexIndex], nil, vertexes, seen)
	if slices.Contains(opposite, edge[0]) || slices.Contains(opposite, edge[len(edge)-1]) {
		seen = map[int]bool{vertexNeighbors[1]: true}
		opposite = findEdge(lights, vertexes[oppositeVertexIndex], nil, vertexes, seen)
	}
	return opposite
}

func part1(lights grid) (int, error) {
	vertexes, err := findVertexes(lights)
	if err != nil {
		return 0, err
	}
	edge := findAnyEdge(lights, vertexes[0], vertexes)
	opposite := findOppositeEdge(lights, vertexes, edge)
	from, to := edge[len(edge)/2], opposite[len(edge)/2]
	path, err := findColumn(lights, from, []int{to})
	if err != nil {
		return 0, fmt.Errorf("invalid grid: %w", err)
	}
	return path[len(path)/2], nil
}

func findColumn(lights grid, from int, to []int) ([]int, error) {
	prev := map[int]int{from: from}
	queue := []int{from}
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		for _, n := range lights[cur] {
			if _, ok := prev[n]; ok {
				continue
			}
			prev[n] = cur
			if slices.Contains(to, n) {
				return pathTo(prev, n), nil
			}
			queue = append(queue, n)
		}
	}
	return nil, fmt.Errorf("unable to find path from %d to %d", from, to)
}

func pathTo(prev map[int]int, n int) []int {
	var path []int
	for {
		path = append(path, n)
		if n == prev[n] {
			break
		}
		n = prev[n]
	}
	slices.Reverse(path)
	return path
}

func findVertexes(lights grid) ([]int, error) {
	var vertexes []int
	for k, v := range lights {
		if len(v) == 2 {
			vertexes = append(vertexes, k)
		}
	}
	if len(vertexes) != 4 {
		return nil, errors.New("unable to find vertexes")
	}
	slices.Sort(vertexes) // deterministic execution
	return vertexes, nil
}

func findAnyEdge(lights grid, firstVertex int, vertexes []int) []int {
	vertexNeighbors := lights[firstVertex]
	seen := map[int]bool{vertexNeighbors[0]: true}
	return findEdge(lights, firstVertex, nil, vertexes, seen)
}

func findEdge(lights grid, firstVertex int, edge, vertexes []int, seen map[int]bool) []int {
	if seen[firstVertex] || len(lights[firstVertex]) == 4 {
		return edge
	}
	seen[firstVertex] = true
	edge = append(edge, firstVertex)
	isVertex := slices.Contains(vertexes, firstVertex)
	if len(seen) > 2 && isVertex {
		return edge
	}
	for _, n := range lights[firstVertex] {
		if !seen[n] {
			edge = findEdge(lights, n, edge, vertexes, seen)
		}
	}
	return edge
}

func parse(lines []string) (grid, error) {
	lights := make(grid, len(lines))
	for _, line := range lines {
		fromStr, toStr, found := strings.Cut(line, "-")
		if !found {
			return nil, fmt.Errorf("invalid line: %q", line)
		}
		from, err := strconv.Atoi(fromStr)
		if err != nil {
			return nil, fmt.Errorf("invalid light id %q: %w", fromStr, err)
		}
		for chunk := range strings.SplitSeq(toStr, ",") {
			to, err := strconv.Atoi(chunk)
			if err != nil {
				return nil, fmt.Errorf("invalid light id %q: %w", chunk, err)
			}
			lights.connect(from, to)
			lights.connect(to, from)
		}
	}
	return lights, nil
}

func main() {
	lines, err := aoc.ReadLines(os.Args[1])
	if err != nil {
		log.Fatal(err)
	}
	lights, err := parse(lines)
	if err != nil {
		log.Fatal(err)
	}
	n, err := part1(lights)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(n) // 397
	finalOrientation := [3]aoc.Point2D{
		{X: 47, Y: 30},
		{X: 29, Y: 59},
		{X: 56, Y: 35},
	}
	s, err := part2(lights, finalOrientation)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(s) // 27,49
}
