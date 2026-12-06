package main

import (
	"bufio"
	"os"
	"strings"
)

func main() {
	barcodes := readStdIo()	

	result := calculateInstructions(barcodes)

	println(result)

	concatBarcode := ""

	for _, barcode := range barcodes {
		concatBarcode += barcode
	}

	result = calculateInstructions([]string{ concatBarcode })

	println(result)
}

func calculateInstructions(barcodes []string) int {
	numInstructions := 0

	for _, barcode := range barcodes {
		instruction := make(map[int]rune)
		length := 1 

		for i := 0; i < len(barcode); {
			char := rune(barcode[i])

			if char != '?' {
				position := i % length
				val, ok := instruction[position]

				if (ok && val != char) {
					i = 0
					length++
					instruction = make(map[int]rune)
					continue
				}

				instruction[position] = char
			}

			i++
		}

		numInstructions += length
	}

	return numInstructions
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
