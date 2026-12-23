package main

import (
	"bufio"
	"cmp"
	"io"
	"log"
	"maps"
	"os"
	"slices"
	"strconv"
)

type Input []int

func In(r io.Reader) (res Input) {
	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		line := scanner.Text()
		if iLine, err := strconv.Atoi(line); err == nil {
			res = append(res, iLine)
		} else {
			log.Fatalf("invalid input: %s", line)
		}
	}

	return
}

func Part1(in Input) (res int) {
	totals := make(map[int]int)
	for _, v := range in {
		totals[v]++
	}

	values := slices.SortedFunc(maps.Keys(totals), func(a, b int) int {
		return cmp.Compare(totals[b], totals[a])
	})

	return values[0] * values[1] * values[2]
}

func Part2(in Input) (res int) {
	totals := make(map[int]int)
	for _, v := range in {
		totals[v]++
	}

	values := slices.SortedFunc(maps.Keys(totals), func(a, b int) int {
		return cmp.Compare(totals[a], totals[b])
	})

	return values[0] * values[1] * values[2]
}

func main() {
	i := In(os.Stdin)
	log.Printf("part1: %d", Part1(i))
	log.Printf("part2: %d", Part2(i))
}
