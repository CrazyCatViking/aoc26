package main

import (
	"bufio"
	"os"
	"strings"
)

func main() {
	lines := readStdIo()

	lights := make(map[string]map[string]struct{})

	for _, line := range lines {
		parts := strings.Split(line, "-")

		id := parts[0]
		connections := strings.Split(parts[1], ",")

		light, exists := lights[id]

		if !exists {
			light = make(map[string]struct{})
		}

		for _, connection := range connections {
			light[connection] = struct{}{}

			connectedLight, connectionExists := lights[connection]

			if !connectionExists {
				connectedLight = make(map[string]struct{})
			}

			connectedLight[id] = struct{}{}

			lights[connection] = connectedLight
		}

		lights[id] = light
	}

	part1(lights)
	part2(lights)
}

type Point struct {
	x int
	y int
}

func part2(lights map[string]map[string]struct{}) {
	corners := make([]string, 0)

	for id, connections := range lights {
		if len(connections) == 2 {
			corners = append(corners, id)
		}
	}

	corner_a := corners[0]
	distance_from_a := bfs(lights, corner_a)

	corner_b := ""
	distance_a_b := 0

	for i := 1; i < len(corners); i++ {
		if corner_b != "" {
			break
		}

		i_corner := corners[i]
		i_distance := distance_from_a[i_corner]
			
		for j := 1; j < len(corners); j++ {
			if i == j {
				continue
			}

			j_corner := corners[j]
			j_distance := distance_from_a[j_corner]

			if j_distance > i_distance {
				corner_b = i_corner
				distance_a_b = i_distance
				break
			}
		}
	}

	distance_from_b := bfs(lights, corner_b)

	point_one := calculatePoint(distance_from_a, distance_from_b, distance_a_b, "1")
	point_two := calculatePoint(distance_from_a, distance_from_b, distance_a_b, "2")
	point_three := calculatePoint(distance_from_a, distance_from_b, distance_a_b, "3")

	options := []bool{false, true}

	for _, swapXY := range options {
		for _, flipX := range options {
			for _, flipY := range options {
				p1 := transformPoint(point_one, swapXY, flipX, flipY)
				p2 := transformPoint(point_two, swapXY, flipX, flipY)
				p3 := transformPoint(point_three, swapXY, flipX, flipY)

				offsetX := 47 - p1.x
				offsetY := 30 - p1.y

				if p2.x + offsetX != 29 || p2.y + offsetY != 59 {
					continue
				}

				if p3.x + offsetX != 56 || p3.y + offsetY != 35 {
					continue
				}

				target := calculatePoint(distance_from_a, distance_from_b, distance_a_b, "2026")
				transformedTarget := transformPoint(target, swapXY, flipX, flipY)

				println(transformedTarget.x + offsetX, transformedTarget.y + offsetY)
			}
		}
	}
}

func transformPoint(p Point, swapXY, flipX, flipY bool) Point {
	if swapXY {
		p.x, p.y = p.y, p.x
	}

	if flipX {
		p.x = -p.x
	}

	if flipY {
		p.y = -p.y
	}

	return p
}

func calculatePoint(distances_a, distances_b map[string]int, distance_a_b int, id string) Point {
	x := (distances_a[id] - distances_b[id] + distance_a_b) / 2
	y := distances_a[id] - x

	return Point{ x: x, y: y }
}

func bfs(lights map[string]map[string]struct{}, start string) map[string]int {
	queue := make([]string, 0)
	visited := make(map[string]int)
	visited[start] = 0

	queue = append(queue, start)

	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]

		for connection, _ := range lights[current] {
			if _, exists := visited[connection]; exists {
				continue
			}

			visited[connection] = visited[current] + 1
			queue = append(queue, connection)
		}
	}

	return visited
}

func part1(lights map[string]map[string]struct{}) {
	queue := make([]string, 0)
	visited := make(map[string]struct{})

	for id, connections := range lights {
		if len(connections) < 4 {
			queue = append(queue, id)
			visited[id] = struct{}{}
		}
	}

	previous := ""

	for len(queue) > 0 {
		current := queue[0]	
		queue = queue[1:]

		for connection, _ := range lights[current] {
			if _, exists := visited[connection]; exists {
				continue;			
			}

			visited[connection] = struct{}{}
			queue = append(queue, connection)
		}

		previous = current
	}

	println(previous)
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

func abs(n int) int {
	if n < 0 {
		return -n
	}

	return n
}
