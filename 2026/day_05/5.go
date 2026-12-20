package main

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
)

type button func(int) int

func parseButton(s string) (button, error) {
	switch {
	case strings.HasPrefix(s, "*"):
		n, err := strconv.Atoi(s[1:])
		if err != nil {
			return nil, fmt.Errorf("button %q: %w", s, err)
		}
		return func(cur int) int { return cur * n }, nil
	case strings.HasPrefix(s, "/"):
		n, err := strconv.Atoi(s[1:])
		if err != nil {
			return nil, fmt.Errorf("button %q: %w", s, err)
		}
		if n == 0 {
			return nil, fmt.Errorf("cannot divide by 0: %q", s)
		}
		return func(cur int) int { return cur / n }, nil
	case strings.Contains(s, "->"):
		from, to, _ := strings.Cut(s, "->")
		if _, err := strconv.Atoi(from); err != nil {
			return nil, fmt.Errorf("button %q: %w", s, err)
		}
		if _, err := strconv.Atoi(to); err != nil {
			return nil, fmt.Errorf("button %q: %w", s, err)
		}
		return func(cur int) int {
			n, err := strconv.Atoi(strings.ReplaceAll(strconv.Itoa(cur), from, to))
			if err != nil {
				log.Panicf("button %q: %v", s, err)
			}
			return n
		}, nil
	case s == "oct":
		return func(cur int) int {
			n, err := strconv.Atoi(strconv.FormatInt(int64(cur), 8))
			if err != nil {
				log.Panicf("button %q: %v", s, err)
			}
			return n
		}, nil
	case s == "bksp":
		return func(cur int) int { return cur / 10 }, nil
	default:
		// append
		if _, err := strconv.Atoi(s); err != nil {
			return nil, fmt.Errorf("button %q: %w", s, err)
		}
		return func(cur int) int {
			n := strconv.Itoa(cur)
			r, err := strconv.Atoi(n + s)
			if err != nil {
				log.Panicf("button %q: %v", s, err)
			}
			return r
		}, nil
	}
}

func parse(data []byte) ([]button, error) {
	var buttons []button
	for _, tok := range strings.Fields(string(data)) {
		label := strings.Trim(tok, "[]")
		b, err := parseButton(label)
		if err != nil {
			return nil, err
		}
		buttons = append(buttons, b)
	}
	return buttons, nil
}

func reachWithin(found map[int]bool, buttons []button, cur, presses int) {
	if presses == 0 {
		return
	}
	for _, b := range buttons {
		n := b(cur)
		found[n] = true
		reachWithin(found, buttons, n, presses-1)
	}
}

func reachAll(found map[int]bool, buttons []button, cur int) {
	for _, b := range buttons {
		n := b(cur)
		if n < 10_000 && !found[n] {
			found[n] = true
			reachAll(found, buttons, n)
		}
	}
}

func sumKeys(m map[int]bool) int {
	sum := 0
	for n := range m {
		sum += n
	}
	return sum
}

func part1(buttons []button) int {
	found := map[int]bool{0: true}
	reachWithin(found, buttons, 0, 3)
	return sumKeys(found)
}

func part2(buttons []button) int {
	found := map[int]bool{0: true}
	reachAll(found, buttons, 0)
	return sumKeys(found)
}

func main() {
	data, err := os.ReadFile(os.Args[1])
	if err != nil {
		log.Fatal(err)
	}
	buttons, err := parse(data)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(part1(buttons)) // 17952
	fmt.Println(part2(buttons)) // 41269647
}
