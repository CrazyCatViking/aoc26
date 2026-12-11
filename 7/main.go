package main

import (
	"bufio"
	"os"
	"strconv"
	"strings"
)

type Location struct {
	x int
	y int
}

var raw_locations = make(map[string]string)
var locations = make(map[string]Location)

func main() {
	lines := readStdIo()

	raw_locations = make(map[string]string)

	for _, line := range lines {
		id, rawLocation, ok := strings.Cut(line, " is ")

		if !ok {
			panic("Invalid location")
		}

		raw_locations[id] = rawLocation
	}

	shovel := resolveLocation("SHOVEL")

	print(shovel.x, ",", shovel.y)
}

func resolveLocation(id string) Location {
	// Is already resolved, return
	if location, exists := locations[id]; exists {
		return location
	}

	raw_location := raw_locations[id]

	// Is relative coordinate, resolve A
	if strings.Contains(raw_location, "from") {
		deltas, relative_to_id, ok := strings.Cut(raw_location, " from ")

		if !ok {
			panic("Invalid relative location")
		}

		relative_to_location := resolveLocation(relative_to_id)

		delta_x, delta_y, ok := strings.Cut(deltas, ",")

		if !ok {
			panic("Invalid deltas")
		}

		location := Location{
			x: relative_to_location.x + toInt(delta_x),
			y: relative_to_location.y + toInt(delta_y),
		}

		locations[id] = location

		return location
	}

	// Is between coordinate, resolve A, B
	if strings.Contains(raw_location, "between") {
		parts := strings.Split(raw_location, " ")

		if len(parts) != 4 {
			panic("Invalid between location")
		}

		a_location := resolveLocation(parts[1])
		b_location := resolveLocation(parts[3])

		location := Location{
			x: a_location.x + (b_location.x - a_location.x) / 2,
			y: a_location.y + (b_location.y - a_location.y) / 2,
		}

		locations[id] = location

		return location
	}

	// Is absolute coordinate, return
	value := strings.TrimLeft(raw_location, "at ")
	x, y, ok := strings.Cut(value, ",")

	if !ok {
		panic("Invalid absolute location")
	}

	location := Location{x: toInt(x), y: toInt(y)}

	locations[id] = location

	return location
}

func toInt(x string) int {
	num, err := strconv.Atoi(x)

	if err != nil {
		panic("Value is not a number")
	}

	return num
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
