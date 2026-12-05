package main

import (
	"io"
	"os"
	"strings"
)

func main() {
	data, err := io.ReadAll(os.Stdin)

	if err != nil {
		panic(err)
	}

	input := strings.TrimSpace(string(data))

	positions := map[rune]int{
		'r': 0,
		'o': 1,
		'y': 2,
		'g': 3,
		'b': 4,
		'v': 5,
	}

	current := 'r'

	distanceTraveled := 0
		
	for _, next := range(input) {
		currentPos := positions[current]
		nextPos := positions[next]

		if current == next {
			distanceTraveled += 6
		} else {
			diff := abs(positions[next] - positions[current])

			if (currentPos > nextPos) {
				distanceTraveled += 6 - diff
			} else {
				distanceTraveled += diff
			}
		}

		current = next
	}

	println(distanceTraveled)

	counts := make(map[rune]int)

	for _, char := range(input) {
		counts[char]++
	}

	ordered := []rune {
		'r',
		'v',
		'b',
		'g',
		'y',
		'o',
	}

	distanceTraveled = 0;
	current = 'r'

	for _, p := range(ordered) {
		occurences := counts[p]

		if (occurences == 0) {
			continue
		}
				
		if (current != p) {
			currentPos := positions[current]
			nextPos := positions[p]

			diff := abs(positions[p] - positions[current])

			if (currentPos > nextPos) {
				distanceTraveled += 6 - diff	
			} else {
				distanceTraveled += diff
			}

			occurences--
		}

		distanceTraveled += occurences * 6
		current = p
	}

	println(distanceTraveled)
}

func abs(n int) int {
	if n < 0 {
		return -n
	}

	return n
}
