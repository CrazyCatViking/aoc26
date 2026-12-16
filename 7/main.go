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
	
	part1(lines)
	part2(lines)
}

type Equation struct {
	Coefficients map[string]float64
	X, Y float64
}

type Pivot struct {
	Row int
	Col int
}

// Gaussian elimination
func part2(lines []string) {
	id_map := make(map[string]int)
	equations := make([]Equation, 0)

	for _, line := range lines {	
		id, location, ok := strings.Cut(line, " is ")

		if !ok {
			panic("Invalid location")
		}

		if _, exists := id_map[id]; !exists {
			id_map[id] = len(id_map)
		}

		// Relative: B - A = dx, dy
		if strings.Contains(location, "from") {
			parts := strings.Split(location, " ")	

			if len(parts) != 3 {
				panic("Invalid relative location")
			}

			x, y, ok := strings.Cut(parts[0], ",")

			if !ok {
				panic("Invalid deltas")
			}

			if _, exists := id_map[parts[2]]; !exists {
				id_map[parts[2]] = len(id_map)
			}

			equations = append(equations, Equation{
				X: toFloat(x),
				Y: toFloat(y),
				Coefficients: map[string]float64{
					id: 1,
					parts[2]: -1,
				},
			})
		} else if strings.Contains(location, "between") {
			// Between
			parts := strings.Split(location, " ")

			if len(parts) != 4 {
				panic("Invalid between location")
			}

			if _, exists := id_map[parts[1]]; !exists {
				id_map[parts[1]] = len(id_map)
			}

			if _, exists := id_map[parts[3]]; !exists {
				id_map[parts[3]] = len(id_map)
			}

			equations = append(equations, Equation{
				X: 0,
				Y: 0,
				Coefficients: map[string]float64{
					id: 2,
					parts[1]: -1,
					parts[3]: -1,
				},
			})
		} else {
			// Absolute: A = x, y
			x, y, ok := strings.Cut(strings.Trim(location, "at "), ",")

			if !ok {
				panic("Invalid absolute location")
			}

			equations = append(equations, Equation{
				X: toFloat(x), 
				Y: toFloat(y),
				Coefficients: map[string]float64{ id: 1 },
			})
		}
	}

	matrix := make([][]float64, len(equations))
	right_hand := make([][]float64, len(equations))

	// Construct matrix
	for i, equation := range equations {
		row := make([]float64, len(id_map))

		for id, value := range equation.Coefficients {
			row[id_map[id]] = value
		}

		matrix[i] = row
		right_hand[i] = []float64{ equation.X, equation.Y }
	}

	// printMatrix(matrix)

	col_to_id := make(map[int]string)

	for id, col := range id_map {
		col_to_id[col] = id
	}

	pivot_col := 0
	pivot_row := 0
	current_row := 0

	free_variables := make(map[string]struct{})
	pivots := make([]Pivot, 0)
	
	// Forward elimination
	for pivot_col < len(id_map) {
		// No valid pivot
		if pivot_row == len(matrix) {
			id := col_to_id[pivot_col]
			free_variables[id] = struct{}{}

			pivot_row = current_row
			pivot_col++
		}

		if current_row >= len(matrix) {
			id := col_to_id[pivot_col]
			free_variables[id] = struct{}{}

			pivot_col++

			continue
		}

		if matrix[pivot_row][pivot_col] != 0 {
			pivots = append(pivots, Pivot{ Row: current_row, Col: pivot_col })

			if pivot_row != current_row {
				temp := matrix[pivot_row]
				matrix[pivot_row] = matrix[current_row]
				matrix[current_row] = temp

				temp = right_hand[pivot_row]
				right_hand[pivot_row] = right_hand[current_row]
				right_hand[current_row] = temp

				pivot_row = current_row
			}

			row := matrix[pivot_row]
			pivot := row[pivot_col]

			for i := pivot_row + 1; i < len(matrix); i++ {
				elimination_row := matrix[i]
				target := elimination_row[pivot_col]

				factor := target / pivot
					
				for j := pivot_col; j < len(elimination_row); j++ {
					elimination_row[j] -= row[j] * factor
				}

				right_hand[i][0] -= right_hand[pivot_row][0] * factor
				right_hand[i][1] -= right_hand[pivot_row][1] * factor
			}

			current_row++
			pivot_col++
		}

		pivot_row++
	}

	results := make(map[string][]float64)

	for row := len(pivots) - 1; row >= 0; row-- {
		pivot := pivots[row]

		row := matrix[pivot.Row]

		pivot_value := row[pivot.Col]
		value := right_hand[pivot.Row]

		id := col_to_id[pivot.Col]

		if _, exists := results[id]; !exists {
			results[id] = make([]float64, 0)
		}

		for col := pivot.Col + 1; col < len(matrix[0]); col++ {
			coefficient_id := col_to_id[col]

			// We assign free variables 0,0
			if _, exists := free_variables[coefficient_id]; exists {
				continue;
			}

			constant := row[col]

			value[0] -= constant * results[coefficient_id][0]
			value[1] -= constant * results[coefficient_id][1]
		}

		results[id] = []float64{ value[0] / pivot_value, value[1] / pivot_value }
	}

	println(results["X"][0], results["X"][1])
}

func printMatrix(matrix [][]float64) {
	for _, row := range matrix {
		for _, value := range row {
			if value >= 0 {
				print(" ")
			}

			print(value, " ")
		}

		print("\n")
	}

	print("\n")
}

// Depth first search
func part1(lines []string) {
	for _, line := range lines {
		id, rawLocation, ok := strings.Cut(line, " is ")

		if !ok {
			panic("Invalid location")
		}

		raw_locations[id] = rawLocation
	}

	shovel := resolveLocation("SHOVEL")

	println(shovel.x, shovel.y)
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

func toFloat(x string) float64 {
	num, err := strconv.ParseFloat(x, 64)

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
