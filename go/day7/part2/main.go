/*
--- Part Two ---
The Elves excitedly locate the shovel under a pile of excellent metamorphic rocks! Unfortunately, there's another problem.

As an even further layer of security, the Elves also don't actually know where the barrel of quantum uncertainty was buried.

Fortunately, the Elf who gave you the instructions remembers one important detail: they buried it under a giant X.

Check your location instructions again. What are the coordinates of the X?
*/
package main

import (
	"advent-2026/helpers"
	"fmt"
	"strconv"
	"strings"
)

type Point struct {
	x int
	y int
}

type InstructionKind int

const (
	Known    InstructionKind = iota // 0
	Relative                        // 1
	Between                         // 2
)

/*
A is at 10606,13707
B is +17,-161 from A
D is between E and B
*/
type Instruction struct {
	location string
	kind     InstructionKind

	// Known
	knownLocation Point

	// Relative
	relativePoint    Point
	relativeLocation string

	// Between
	betweenStart string
	betweenEnd   string
}

/*
Plan:
 1. Read all instructions
 2. Create a dependency graph (e.g., SHOVEL --> F/C... C-->D)
 3. Maintain a map of location to Point mappings
 4. Loop through the instructions resolving iteratively until no new instructions are resolved in any given iteration
*/
func main() {
	instructions := readInstructions()
	instructions = inferAdditionalInstructions(instructions)
	dependencies := createDependencyGraph(instructions)
	knownLocations := initKnownLocations(instructions)

	for true {
		numResolvedStart := len(knownLocations)
		for _, instruction := range instructions {
			resolveInstruction(instruction, dependencies, knownLocations)
		}
		numResolvedEnd := len(knownLocations)
		if numResolvedStart == numResolvedEnd {
			break
		}
	}

	for location, point := range knownLocations {
		fmt.Printf("Location %s is at point %+v\n", location, point)
	}

	// write out the Z3 file
	writeZ3File(instructions)

	// NOTE: Then ran z3 ~/Desktop/problem_x.smt2 and z3 ~/Desktop/problem_y.smt2 from the z3 CLI
}

// Ran once for the x-coord (".x") and again for the y-coord (".y")
func writeZ3File(instructions []Instruction) {
	println("; 1. Declare every point name once (even if it only appears on the right side)")
	// (declare-const MFDHC Real)
	// NOTE: only unique values
	uniqueLocations := make(map[string]bool)
	for _, instruction := range instructions {
		uniqueLocations[instruction.location] = true
		uniqueLocations[instruction.relativeLocation] = true
		uniqueLocations[instruction.betweenStart] = true
		uniqueLocations[instruction.betweenEnd] = true
	}
	delete(uniqueLocations, "")
	for location := range uniqueLocations {
		fmt.Printf("(declare-const %s Real)\n", location)
	}

	println("; 2. Your asserts (1 per instruction)")
	for _, instruction := range instructions {
		switch instruction.kind {
		case Known:
			// KTN is at 11346,20966           --> (assert (= KTN 11346))
			fmt.Printf("(assert (= %s %s))\n", instruction.location, formatNumForZ3(instruction.knownLocation.y))
		case Relative:
			// "BQN is -184,+196 from MFDHC"   --> (assert (= BQN (+ MFDHC (- 184))))
			fmt.Printf("(assert (= %s (+ %s %s)))\n", instruction.location, instruction.relativeLocation, formatNumForZ3(instruction.relativePoint.y))
		case Between:
			// "BQN is between WKBV and CJ"    --> (assert (= (* 2 BQN) (+ WKBV CJ)))
			fmt.Printf("(assert (= (* 2 %s) (+ %s %s)))\n", instruction.location, instruction.betweenStart, instruction.betweenEnd)
		}
	}

	println(`; 3. Tell Z3 to solve and print what you care about
(check-sat)
(get-value (X))`)
}

func formatNumForZ3(val int) string {
	if val < 0 {
		return fmt.Sprintf("(- %d)", val*-1)
	}
	return strconv.Itoa(val)
}

// Because "CWBWCS is +80,-135 from SPH" we can infer "SPH is -80,+135 from CWBWCS"
func inferAdditionalInstructions(instructions []Instruction) []Instruction {
	var newInstructions []Instruction
	for _, instruction := range instructions {
		if instruction.kind == Relative {
			newPoint := Point{x: instruction.relativePoint.x * -1, y: instruction.relativePoint.y * -1}
			newInstructions = append(newInstructions, Instruction{location: instruction.relativeLocation, kind: Relative, relativeLocation: instruction.location, relativePoint: newPoint})
		}
		newInstructions = append(newInstructions, instruction)
	}
	return newInstructions
}

func resolveInstruction(instruction Instruction, dependencies map[string][]string, knownLocations map[string]Point) {
	// get the dependencies
	deps := dependencies[instruction.location]
	if len(deps) == 0 {
		return
	}

	switch instruction.kind {
	case Relative:
		// B is +17,-161 from A
		// check if the relative location is resolvd yet
		if otherLocation, ok := knownLocations[instruction.relativeLocation]; ok {
			knownLocations[instruction.location] = Point{x: otherLocation.x + instruction.relativePoint.x, y: otherLocation.y + instruction.relativePoint.y}
		}

	case Between:
		// D is between E and B
		// check if the between locations are resolved
		bothResolved := true
		if _, ok := knownLocations[instruction.betweenStart]; !ok {
			bothResolved = false
		}
		if _, ok := knownLocations[instruction.betweenEnd]; !ok {
			bothResolved = false
		}
		if bothResolved {
			start := knownLocations[instruction.betweenStart]
			end := knownLocations[instruction.betweenEnd]
			x := (start.x + end.x) / 2
			y := (start.y + end.y) / 2
			knownLocations[instruction.location] = Point{x: x, y: y}
		}
	}
}

func initKnownLocations(instructions []Instruction) map[string]Point {
	knownLocations := make(map[string]Point)
	for _, instruction := range instructions {
		if instruction.kind == Known {
			knownLocations[instruction.location] = instruction.knownLocation
		}
	}
	return knownLocations
}

func createDependencyGraph(instructions []Instruction) map[string][]string {
	dependencies := make(map[string][]string)
	for _, instruction := range instructions {
		switch instruction.kind {
		case Known:
			dependencies[instruction.location] = []string{}
		case Relative:
			dependencies[instruction.location] = []string{instruction.relativeLocation}
		case Between:
			dependencies[instruction.location] = []string{instruction.betweenStart, instruction.betweenEnd}
		}
	}
	return dependencies
}

func readInstructions() []Instruction {
	lines, err := helpers.ReadLines("../input.txt")
	if err != nil {
		panic(err)
	}

	var locationInstructions []Instruction
	for _, line := range lines {
		instruction := parseInstruction(line)
		locationInstructions = append(locationInstructions, instruction)
	}

	return locationInstructions
}

func parseInstruction(line string) Instruction {
	line = strings.ReplaceAll(line, "+", "") // no need for plus, assumed
	parts := strings.Split(line, " ")
	instruction := Instruction{location: parts[0]}
	switch {
	// A is at 10606,13707
	case strings.Contains(line, "is at"):
		instruction.kind = Known
		coords := strings.Split(parts[3], ",")
		instruction.knownLocation = Point{x: mustReadInt(coords[0]), y: mustReadInt(coords[1])}
	// D is between E and B
	case strings.Contains(line, "is between"):
		instruction.kind = Between
		instruction.betweenStart = parts[3]
		instruction.betweenEnd = parts[5]
	// B is +17,-161 from A
	default:
		instruction.kind = Relative
		instruction.relativeLocation = parts[4]
		coords := strings.Split(parts[2], ",")
		instruction.relativePoint = Point{x: mustReadInt(coords[0]), y: mustReadInt(coords[1])}
	}

	return instruction
}

func mustReadInt(val string) int {
	result, err := strconv.Atoi(val)
	if err != nil {
		panic(err)
	}
	return result
}
