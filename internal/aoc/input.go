package aoc

import (
	"os"
	"strings"
)

func ReadSplit(path, sep string) ([]string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return strings.Split(strings.TrimRight(string(data), "\n"), sep), nil
}

func ReadLines(path string) ([]string, error) {
	return ReadSplit(path, "\n")
}
