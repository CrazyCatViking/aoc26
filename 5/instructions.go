package main

import (
	"strconv"
	"strings"
)

type Instruction interface {
	instruction()
}

type NumberInstruction struct {
	Value int
}

type OctInstruction struct {}

type BackspaceInstruction struct {}

type MultiplicationInstruction struct {
	Multiplier int
}

type DivisionInstruction struct {
	Divisor int
}

type ReplaceInstruction struct {
	TargetValue string
	NewValue string
}

func (NumberInstruction) instruction() {}
func (OctInstruction) instruction() {}
func (BackspaceInstruction) instruction() {}
func (MultiplicationInstruction) instruction() {}
func (DivisionInstruction) instruction() {}
func (ReplaceInstruction) instruction() {}

func ParseInstruction(s string) Instruction {
	trimmed := strings.Trim(s, "[]")

	switch {
	case strings.Contains(trimmed, "->"):
		return ReplaceInstruction{
			TargetValue: string(trimmed[0]),
			NewValue: string(trimmed[3]),
		}
	case strings.Contains(trimmed, "*"):
		return MultiplicationInstruction{
			Multiplier: readNumber(string(trimmed[1])),	
		}	
	case strings.Contains(trimmed, "/"):
		return DivisionInstruction{
			Divisor: readNumber(string(trimmed[1])),	
		}	
	case strings.Contains(trimmed, "bksp"):
		return BackspaceInstruction{}
	case strings.Contains(trimmed, "oct"):
		return OctInstruction{}
	default:
		return NumberInstruction{
			Value: readNumber(trimmed),
		}
	}
}

func readNumber(s string) int {	
	value, err := strconv.Atoi(s)

	if err != nil {
		panic("value is not a number")
	}

	return value
}

func ApplyInstruction(number int, instruction Instruction) int {
	switch inst := instruction.(type) {
	case NumberInstruction:	
		if number == 0 {
			return inst.Value
		}

		return number * 10 + inst.Value
	case OctInstruction:	
		result := 0
		multiplier := 1

		for number > 0 {
			result += (number % 8) * multiplier
			number /= 8
			multiplier *= 10
		}

		return result
	case BackspaceInstruction:	
		return number / 10
	case MultiplicationInstruction:	
		return number * inst.Multiplier
	case DivisionInstruction:	
		return number / inst.Divisor	
	case ReplaceInstruction:	
		str := strconv.Itoa(number)

		str = strings.ReplaceAll(str, inst.TargetValue, inst.NewValue)

		return readNumber(str)
	default:
		panic("Unknown instruction")
	}
}
