/*
--- Day 7: Lava Flows ---
The Elves bring the train to a stop at the base of a large volcano. An entire barrel of quantum uncertainty has been buried here under the ash and volcanic rock for security reasons.

For additional security reasons (and definitely not just because the Elf responsible for bringing the shovel forgot to bring the shovel), the Elves didn't bring the shovel.

Fortunately, there is an emergency backup shovel nearby, which can be found by following the very convenient emergency backup shovel location instructions (your puzzle input) that one of the Elves keeps taped to the inside of his hat at all times.

The location instructions describe a set of 2D locations, each named by a unique sequence of capital letters. The locations are described in the following ways:

X is at 123,456 means that location X is at coordinates 123,456.
Y is -2,+8 from X means that location Y's coordinates can be found by starting at location X and then going -2,+8 from there. (So, if X were at 123,456, then Y would be at 121,464.)
Z is between X and Y means that location Z is exactly halfway between locations X and Y. (So, if X were at 123,456 and Y were at 121,464, then Z would be at 122,460.)
For example:

A is at 10606,13707
B is +17,-161 from A
C is -91,+60 from D
E is at 10379,13888
G is +0,-0 from H
SHOVEL is between F and C
F is at 9960,13817
D is between E and B
You can find the SHOVEL by following the instructions as necessary:

SHOVEL is between F and C. F is at 9960,13817, but C is unknown.
C is -91,+60 from D, but the location of D is unknown.
D is between E (at 10379,13888) and B (unknown).
B is +17,-161 from A (which is at 10606,13707). So, B must be at 10623,13546.
Now that B and E are known, D must be exactly halfway between them at 10501,13717.
That means C must be at 10410,13777 (-91,+60 from D).
Since SHOVEL is exactly halfway between F (9960,13817) and C, SHOVEL must be at 10185,13797.
So, in this example, the SHOVEL is at 10185,13797.

As he hands you the document from the inside of his hat, the Elf warns you to be careful; there are a lot of extra unrelated instructions in there for non-shovel things. What are the coordinates of the SHOVEL?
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
	locationInstructions := readInstructions()
	dependencies := createDependencyGraph(locationInstructions)
	knownLocations := initKnownLocations(locationInstructions)

	for true {
		numResolvedStart := len(knownLocations)
		for _, instruction := range locationInstructions {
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
	fmt.Printf("\nThe shovel is at %+v\n", knownLocations["SHOVEL"])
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

func initKnownLocations(locationInstructions map[string]Instruction) map[string]Point {
	knownLocations := make(map[string]Point)
	for location, instruction := range locationInstructions {
		if instruction.kind == Known {
			knownLocations[location] = instruction.knownLocation
		}
	}
	return knownLocations
}

func createDependencyGraph(locationInstructions map[string]Instruction) map[string][]string {
	dependencies := make(map[string][]string)
	for location, instruction := range locationInstructions {
		if instruction.kind == Known {
			dependencies[location] = []string{}
		} else if instruction.kind == Relative {
			dependencies[location] = []string{instruction.relativeLocation}
		} else if instruction.kind == Between {
			dependencies[location] = []string{instruction.betweenStart, instruction.betweenEnd}
		}
	}
	return dependencies
}

func readInstructions() map[string]Instruction {
	lines, err := helpers.ReadLines("../input.txt")
	if err != nil {
		panic(err)
	}

	locationInstructions := make(map[string]Instruction)
	for _, line := range lines {
		instruction := parseInstruction(line)
		locationInstructions[instruction.location] = instruction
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
