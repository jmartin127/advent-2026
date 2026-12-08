/*
--- Part Two ---
Based on your analysis, the Elves start to untangle the giant grid of lights and wires. Directly connected lights are all the same distance apart, and the wires neatly form squares with lights at the corners. However, they quickly realize a new problem: they don't know the correct orientation for the grid!

Fortunately, the lighting system also comes with a method that can be used to set up the grid in exactly the correct orientation by putting the lights with IDs 1, 2, and 3 at specific coordinates:

The light with ID 1 goes at coordinates 47,30.
The light with ID 2 goes at coordinates 29,59.
The light with ID 3 goes at coordinates 56,35.
After flipping and rotating the grid appropriately to line up those lights at the necessary positions, the lighting system is correctly oriented.

In the above example, if you were to instead place the light with ID 1 at 11,20, place the light with ID 2 at 10,22, and place the light with ID 3 at 12,20, then the light with ID 7 would end up at coordinates 12,22. (This example uses much smaller coordinates for light IDs 1, 2, and 3 because it unfolds into a much smaller shape than your actual input. Your actual input should use the three coordinates in the list above.)

Once the lighting system is correctly positioned, what are the coordinates of the light with ID 2026?
*/
package main

import (
	"advent-2026/helpers"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
)

type Node struct {
	node     int
	distance int
}

type Point struct {
	x int
	y int
}

/*
Going to apply Wavefront Trilateration, a form of Constraint Propagation. I had not heard of that before, but apparently
it is the way to solve for all points in the grid using a distance matrix and 3 anchor points (like the problem provides)
*/
func main() {
	adjacencies := loadAdjacencyMatrix()
	distances := make(map[int]map[int]int)
	nodes := slices.Collect(maps.Keys(adjacencies))

	for _, origin := range nodes {
		bfs(origin, adjacencies, distances)
	}

	// find the node with the smallest eccentricity
	eccentricities, minEccentricity := computeEccentricities(distances)
	for node, eccentricity := range eccentricities {
		if eccentricity == minEccentricity {
			fmt.Printf("Node %d has min ecccentricity of %d\n", node, minEccentricity)
		}
	}

	// initialize known points to anchors provided
	knownPoints := map[int]Point{
		1: {x: 47, y: 30},
		2: {x: 29, y: 59},
		3: {x: 56, y: 35},
	}
	solveCoordinates(nodes, knownPoints, distances)
	fmt.Printf("Node with ID 2026 is at %+v\n", knownPoints[2026])
}

// Used Pseudocode for the Wavefront Trilateration algorithm to write this algorithm's logic
func solveCoordinates(allIds []int, knownPoints map[int]Point, distances map[int]map[int]int) {
	// Step 1: Pick any starting anchor from 'known' and generate initial candidates for all unknown IDs
	startId := slices.Collect(maps.Keys(knownPoints))[0]
	candidates := make(map[int][]Point)
	for _, id := range allIds {
		if _, found := knownPoints[id]; !found {
			d := distances[startId][id]
			candidates[id] = diamondPoints(knownPoints[startId], d)
		}
	}

	// Step 2: Keep filtering candidates until a full pass solves no new points
	changed := true
	for changed {
		changed = false

		for id, candidateList := range candidates {
			var validCandidates []Point

			// Keep only candidates whose distance matches EVERY already-known point
			for _, candidate := range candidateList {
				matchesAll := true
				for knownId, knownPoint := range knownPoints {
					if manhattanDistance(candidate, knownPoint) != distances[knownId][id] {
						matchesAll = false
						break
					}
				}
				if matchesAll {
					validCandidates = append(validCandidates, candidate)
				}
			}
			candidates[id] = validCandidates

			// If only 1 candidate survived, we found the exact coordinate!
			if len(validCandidates) == 1 {
				knownPoints[id] = validCandidates[0]
				delete(candidates, id)
				changed = true
			}
		}
	}
}

func diamondPoints(center Point, d int) []Point {
	var points []Point
	for dx := d * -1; dx <= d; dx++ {
		dy := d - absolute(dx)
		points = append(points, Point{x: center.x + dx, y: center.y + dy})
		if dy != 0 {
			points = append(points, Point{x: center.x + dx, y: center.y - dy})
		}
	}
	return points
}

func manhattanDistance(p1 Point, p2 Point) int {
	return absolute(p1.x-p2.x) + absolute(p1.y-p2.y)
}

func absolute(val int) int {
	if val < 0 {
		return val * -1
	}
	return val
}

func bfs(start int, adjacencies map[int]map[int]bool, distances map[int]map[int]int) {
	// init the queue with the start
	var q []Node
	q = append(q, Node{node: start, distance: 0})

	// visited should also include the start
	visited := make(map[int]bool)
	visited[start] = true

	for len(q) > 0 {
		// dequeue
		current := q[0]
		q = q[1:]

		// record the distance
		recordDistance(start, current.node, current.distance, distances)

		// process each neighbor
		neighbors := adjacencies[current.node]
		for neighbor := range neighbors {
			if !visited[neighbor] {
				visited[neighbor] = true
				q = append(q, Node{node: neighbor, distance: current.distance + 1})
			}
		}
	}
}

func computeEccentricities(distances map[int]map[int]int) (map[int]int, int) {
	eccentricities := make(map[int]int)
	minEccentricity := 1000000
	for node, distances := range distances {
		maxDistance := 0
		for _, distance := range distances {
			if distance > maxDistance {
				maxDistance = distance
			}
		}
		eccentricities[node] = maxDistance
		if maxDistance < minEccentricity {
			minEccentricity = maxDistance
		}
	}
	return eccentricities, minEccentricity
}

// Creates a sparse graph to represent adjacency matrix
func loadAdjacencyMatrix() map[int]map[int]bool {
	adjacencies := make(map[int]map[int]bool)

	instructions, err := helpers.ReadLines("../input.txt")
	if err != nil {
		panic(err)
	}

	for _, instruction := range instructions {
		origin, destinations := parseInstruction(instruction)
		for _, destination := range destinations {
			recordAdjacency(origin, destination, adjacencies)
		}
	}

	return adjacencies
}

// Records distance in both directions
func recordDistance(origin, destination, distance int, distances map[int]map[int]int) {
	// init as needed
	if distances[origin] == nil {
		distances[origin] = make(map[int]int)
	}
	if distances[destination] == nil {
		distances[destination] = make(map[int]int)
	}

	// populate in both directions
	distances[origin][destination] = distance
	distances[destination][origin] = distance
}

// Records adjacency in both directions
func recordAdjacency(origin, destination int, adjacencies map[int]map[int]bool) {
	// init as needed
	if adjacencies[origin] == nil {
		adjacencies[origin] = make(map[int]bool)
	}
	if adjacencies[destination] == nil {
		adjacencies[destination] = make(map[int]bool)
	}

	// populate in both directions
	adjacencies[origin][destination] = true
	adjacencies[destination][origin] = true
}

// e.g., 5-7,6,2
func parseInstruction(input string) (int, []int) {
	groups := strings.Split(input, "-")
	origin, err := strconv.Atoi(groups[0])
	if err != nil {
		panic(err)
	}
	destinationsStr := groups[1]
	destinationValues := strings.Split(destinationsStr, ",")
	var destinations []int
	for _, destinationValue := range destinationValues {
		destination, err := strconv.Atoi(destinationValue)
		if err != nil {
			panic(err)
		}
		destinations = append(destinations, destination)
	}

	return origin, destinations
}
