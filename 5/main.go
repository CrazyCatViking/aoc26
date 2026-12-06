package main

import (
	"bufio"
	"maps"
	"os"
	"strings"
)

func main() {
	instructions := readStdIo()

	part1(instructions)
	part2(instructions)
}

func part2(input []string) {
	instructions := make([]Instruction, 0)

	for _, instruction := range input {
		instructions = append(instructions, ParseInstruction(instruction))
	}

	queue := []int{0}
	visited := make(map[int]struct{})
	visited[0] = struct{}{}

	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]

		for _, instruction := range instructions {
			number := ApplyInstruction(current, instruction)

			if number > 9999 {
				continue
			}

			if _, exists := visited[number]; exists {
				continue
			}

			visited[number] = struct{}{}
			queue = append(queue, number)
		}
	}

	total := 0

	for value := range maps.Keys(visited) {
		total += value	
	}

	println(total)
}

func part1(instructions []string) {
	combinations := make([][]Instruction, 0)

	for i := 0; i < len(instructions); i++ {
		instructionI := ParseInstruction(instructions[i])
		combinations = append(combinations, []Instruction{instructionI})

		for j := 0; j < len(instructions); j++ {
			instructionJ := ParseInstruction(instructions[j])
			combinations = append(combinations, []Instruction{instructionI, instructionJ})

			for k := 0; k < len(instructions); k++ {
				instructionK := ParseInstruction(instructions[k])
				combinations = append(combinations, []Instruction{instructionI, instructionJ, instructionK})
			} 
		}
	}

	result := make(map[int]struct{})

	for _, combination := range combinations {
		number := 0
			
		for _, instruction := range combination {
			number = ApplyInstruction(number, instruction)
		}

		result[number] = struct{}{}
	}

	total := 0

	for value := range maps.Keys(result) {
		total += value
	}

	println(total)
}

func readStdIo() []string {
	scanner := bufio.NewScanner(os.Stdin)

	parts := []string{}

	for scanner.Scan() {
		parts = strings.Fields(scanner.Text())
	}

	if err := scanner.Err(); err != nil {
		panic(err)
	}

	return parts
}
