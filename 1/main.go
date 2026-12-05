package main

import (
	"bufio"
	"cmp"
	"maps"
	"os"
	"slices"
	"strconv"
	"strings"
)

func main() {
	numbers := readStdIo()

	counts := make(map[int]int)

	for _, n := range numbers {
		counts[n]++ 
	}

	ranked := slices.Collect(maps.Keys(counts))

	slices.SortFunc(ranked, func (a int, b int) int {
		return cmp.Compare(counts[b], counts[a]);
	})

	println(ranked[0] * ranked[1] * ranked[2])

	length := len(ranked)

	println(ranked[length - 1] * ranked[length - 2] * ranked[length - 3])
}

func readStdIo() []int {
	scanner := bufio.NewScanner(os.Stdin)

	numbers := []int{}

	for scanner.Scan() {
		number, err := strconv.Atoi(strings.TrimSpace(scanner.Text()))

		if err != nil {
			panic(err)	
		}

		numbers = append(numbers, number)
	}

	if err := scanner.Err(); err != nil {
		panic(err)
	}

	return numbers
}
