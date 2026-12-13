package main

import (
	"adventofcode/internal/aoc"
	"fmt"
	"log"
	"maps"
	"os"
	"slices"
)

var cmps = map[string]func(a, b int) bool{
	"==": func(a, b int) bool { return a == b },
	"!=": func(a, b int) bool { return a != b },
	"<":  func(a, b int) bool { return a < b },
	"<=": func(a, b int) bool { return a <= b },
	">":  func(a, b int) bool { return a > b },
	">=": func(a, b int) bool { return a >= b },
}

type instruction struct {
	reg, condReg   string
	delta, condVal int
	cmp            func(a, b int) bool
}

func parse(line string) (instruction, error) {
	var in instruction
	var op, cmp string
	if _, err := fmt.Sscanf(line, "%s %s %d if %s %s %d",
		&in.reg, &op, &in.delta, &in.condReg, &cmp, &in.condVal); err !=
		nil {
		return in, fmt.Errorf("parse %q: %w", line, err)
	}
	switch op {
	case "inc":
	case "dec":
		in.delta = -in.delta
	default:
		return in, fmt.Errorf("parse %q: unknown op %q", line, op)
	}
	var ok bool
	if in.cmp, ok = cmps[cmp]; !ok {
		return in, fmt.Errorf("parse %q: unknown comparison %q", line, cmp)
	}
	return in, nil
}

func run(prog []instruction) (final, peak int) {
	regs := map[string]int{}
	for _, in := range prog {
		if in.cmp(regs[in.condReg], in.condVal) {
			regs[in.reg] += in.delta
			peak = max(peak, regs[in.reg])
		}
	}
	return slices.Max(slices.Collect(maps.Values(regs))), peak
}

func main() {
	lines, err := aoc.ReadLines(os.Args[1])
	if err != nil {
		log.Fatal(err)
	}
	prog := make([]instruction, 0, len(lines))
	for _, line := range lines {
		in, err := parse(line)
		if err != nil {
			log.Fatal(err)
		}
		prog = append(prog, in)
	}
	final, peak := run(prog)
	fmt.Println(final) // 4448
	fmt.Println(peak)  // 6582
}
