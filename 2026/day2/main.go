package main

import (
	"bufio"
	"io"
	"log"
	"os"
)

type Input []rune

var track = map[rune]int{
	'r': 0,
	'o': 1,
	'y': 2,
	'g': 3,
	'b': 4,
	'v': 5,
}

func In(r io.Reader) (res Input) {
	scanner := bufio.NewScanner(r)
	scanner.Scan()
	line := scanner.Text()
	for _, v := range line {
		res = append(res, v)
	}

	return
}

func dist(i, j int) (res int) {
	res = j - i
	if res == 0 {
		res = 6
	} else if res < 0 {
		res = 6 + res
	}
	return
}

func Part1(in Input) (res int) {
	curr := 0
	for _, v := range in {
		res += dist(curr, track[v])
		curr = track[v]
	}

	return
}

func Part2(in Input) (res int) {
	//for k, v := range in {
	//	log.Printf("%d: %s", k, v)
	//}

	return
}

func main() {
	i := In(os.Stdin)
	log.Printf("part1: %d", Part1(i))
	log.Printf("part2: %d", Part2(i))
}
