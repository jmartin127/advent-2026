/*
--- Day 6: Obscured Airfield ---
Visibility from the storms is so bad that you don't even notice the towering control tower until you're almost right next to it. Although there haven't been any planes in or out recently, an entire delivery of pixie dust is still here from one of the last planes that made it in. Since it's not a very safe substance to handle, the Elves shoo you away while they transfer it to the train.

Because no planes are flying, the airfield staff are taking this opportunity to install a completely new airfield lighting system. The lighting system is a large, square grid of lights; each light is connected to the orthogonally (not diagonally) adjacent lights by wires.

There's just one problem: the lighting system is currently all tangled up, and the Elves are having trouble untangling it. Fortunately, it comes with an instruction manual (your puzzle input) which describes which lights are connected to which other lights.

For example, suppose you had the following instruction manual:

7-8
6-9,8
1-4,6
5-7,6,2
9-2,4
3-1
8-3
Each line of text contains the ID of a light, a dash, and then a comma-separated list of other light IDs that the first light is connected to. So, the line 7-8 means "light 7 is connected to light 8", while the line 5-7,6,2 means "light 5 is connected to light 7, light 6, and light 2" (but says nothing about whether lights 7, 6, or 2 are connected with each other). Connections aren't directional; 1-2 means the same thing as 2-1.

Visually, the above example unfolds into the following shape:

4--9--2
|  |  |
1--6--5
|  |  |
3--8--7
To begin, the Elves would like to know the ID of the light which is exactly in the middle of the grid. In the above example, the ID of the light in the middle of the grid is 6.

Analyze the wire connections described in the instruction manual. What is the ID of the light which is exactly in the middle of the grid?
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

/*
Plan:
 1. Create the adjancency matrix
 2. Create a separate distance matrix, initialized from the adjacency matrix (still a sparse graph)
 3. Breadth First Search starting from each node, to every other node, recording the distances along the way for each starting node
    map[starting_node][ending_node]distance
 4. Compute the eccentricity of every node (largest distance for each node)
 5. The node with the smallest eccentricity is the right one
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
