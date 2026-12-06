package main

import (
	"bufio"
	"os"
	"strings"
)

func main() {
	lines := readStdIo()

	part1(lines)
	part2(lines)
}

type Tree struct {
	x int
	y int
}

func part2(lines []string) {
	trees := []Tree{}	
		
	for y, line := range lines {
		for x, char := range line {
			if char == '#' {
				trees = append(trees, Tree{ x: x, y: y })
			}
		}
	}

	numSquares := 0

	for i := 0; i < len(trees); i++ {
		tree_a := trees[i]

		for j := i + 1; j < len(trees); j++ {
			tree_b := trees[j]

			dx := tree_b.x - tree_a.x
			dy := tree_b.y - tree_a.y

			tree_c := Tree{ x: tree_a.x - dy, y: tree_a.y + dx }
			tree_d := Tree{ x: tree_b.x - dy, y: tree_b.y + dx }

			if !isBounded(tree_c, len(lines)) || !isBounded(tree_d, len(lines)) {
				continue;
			}

			if lines[tree_c.y][tree_c.x] == '#' && lines[tree_d.y][tree_d.x] == '#' {
				numSquares++	
			}
		}
	}

	println(numSquares / 2)
}

func isBounded(t Tree, limit int) bool {
	return t.x >= 0 && t.x < limit && t.y >= 0 && t.y < limit
}

func part1(lines []string) {
	cols := make([][]int, len(lines[0]))

	for y, row := range lines {
		for x, char := range row {
			if char == '#' {
				cols[y] = append(cols[y], x)
			}
		}
	}

	numSquares := 0

	for row := range lines {
		colsWithTrees := cols[row]

		if len(colsWithTrees) < 2 {
			continue;
		}

		x := 0
		nextX := 1

		for x < len(colsWithTrees) {
			if nextX == len(colsWithTrees) {
				x++
				nextX = x + 1
				continue
			}

			col := colsWithTrees[x]
			nextCol := colsWithTrees[nextX]

			nextRow := row + (nextCol - col)

			if nextRow >= len(lines) {
				nextX++
				continue;
			}

			if lines[nextRow][col] == '#' && lines[nextRow][nextCol] == '#' {
				numSquares++				
			}

			nextX++
		}
	}

	println(numSquares)
}

func readStdIo() []string {
	scanner := bufio.NewScanner(os.Stdin)

	lines := []string{}

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())

		lines = append(lines, line)
	}

	if err := scanner.Err(); err != nil {
		panic(err)
	}

	return lines
}

