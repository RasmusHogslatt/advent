package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strconv"
)

type Instruction struct {
	Direction rune
	Value     int
}

func parseInput(filename string) ([]Instruction, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var instructions []Instruction
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := scanner.Text()
		if len(line) < 2 {
			continue // Empty line
		}

		direction := rune(line[0])
		value, err := strconv.Atoi(line[1:])
		if err != nil {
			return nil, fmt.Errorf("Failed to parse number online '%s': %w", line, err)
		}

		instructions = append(instructions, Instruction{
			Direction: direction,
			Value:     value,
		})
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return instructions, nil
}

func computecode(instructions []Instruction) int {
	position := 50
	counter := 0
	for _, instruction := range instructions {
		if instruction.Direction == 'L' {
			position = position - instruction.Value
		} else {
			position = position + instruction.Value
		}

		position = ((position % 100) + 100) % 100

		// Count landing on 0
		if position == 0 {
			counter++
		}
	}
	return counter
}

func main() {
	instructions, err := parseInput("input.txt")
	if err != nil {
		log.Fatal(err)
	}

	counter := computecode(instructions)

	fmt.Printf("Code is %d", counter)
}
