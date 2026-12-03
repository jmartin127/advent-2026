/*
--- Part Two ---
Unfortunately, you've confirmed the Elves' suspicions: this program simply won't take the robot far enough.

The Elves would just give the robot a longer program, but some of the keys on their keyboard are broken, so they can't type the letters they need. The only thing they can do is rearrange the colors in the existing program.

However, they do know a trick for making the robot travel long distances. Whenever the robot is about to move, it should always get the instruction that would cause it to move the furthest. So, if the robot is at an orange waypoint, it would be best if the robot's next instruction were o (for distance 6); if there aren't any o instructions left, the next-best instruction would be r (for distance 5), and so on.

So, your job is to rearrange the colors in the robot's program so that each color causes the robot to move as far as possible. For example, suppose the robot had an initial program of rybryb:

The robot starts at a red waypoint.
The first instruction in the rearranged program could be r (distance 6), y (distance 2), or b (distance 4), so the first instruction should be r.
The next instruction could again be r (distance 6), y (distance 2), or b (distance 4), so the next instruction should be r.
Next, there are no more r instructions left to use; the options are y (distance 2) or b (distance 4). So, the next instruction should be b.
Now, the options are b (distance 6) or y (distance 4), so the next instruction should again be b.
Finally, the only instructions left are all y, so the last two instructions will both be y (distance 4, then distance 6).
So, the program rybryb could be rearranged into rrbbyy, giving a total distance of 32.

Here are a few more examples:

The program vrvbvg could be rearranged into rvvvbg, a total distance of 33.
The program groovyyoyo could be rearranged for a total distance of 55.
The program roygbvroygbvroygbv could be rearranged for a total distance of 103.
Use the Elves' trick to rearrange the instructions in the program. Starting at a red waypoint, what distance would the rearranged program cause the robot to travel?
*/
package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	// My thoughts:
	// For this one, we want to load the input into a data structure that is easy to remove elements from, perhaps just a map
	// with a count for each character, since order of the input no longer matters

	// create the distance matrix
	waypoints := []rune{'r', 'o', 'y', 'g', 'b', 'v'}
	distances := make(map[rune]map[rune]int)
	for i, waypoint := range waypoints {
		distances[waypoint] = make(map[rune]int)
		for j, destinationWaypoint := range waypoints {
			val := j - i
			if val <= 0 {
				val += len(waypoints)
			}
			distances[waypoint][destinationWaypoint] = val
		}
	}

	// load the input file as a slice of runes
	file, err := os.Open("../input.txt")
	if err != nil {
		panic(err)
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	scanner.Scan()
	inputLine := scanner.Text()
	program := []rune(inputLine)

	// convert to counts
	colorCounts := make(map[rune]int)
	for _, color := range program {
		colorCounts[color]++
	}
	for k, v := range colorCounts {
		fmt.Printf("Key %c, Val %d\n", k, v)
	}

	currentInstruction := 'r'
	distanceTraveled := 0
	additionalDistance := 0

	for countRemainingColors(colorCounts) > 0 {
		currentInstruction, additionalDistance = chooseMaxDistance(currentInstruction, distances[currentInstruction], colorCounts)
		distanceTraveled += additionalDistance
		fmt.Printf("Traveled to %c, %d\n", currentInstruction, additionalDistance)
	}

	println("Distance traveled: ", distanceTraveled)
}

func chooseMaxDistance(instruction rune, distances map[rune]int, colorCounts map[rune]int) (rune, int) {
	// find the destination rune that would yield the largest distance and is still available
	var chosenDestination rune
	var maxDistance int
	for destinationInstruction, distance := range distances {
		// no more left of this one
		if colorCounts[destinationInstruction] <= 0 {
			continue
		}

		// choose this one
		if distance > maxDistance {
			maxDistance = distance
			chosenDestination = destinationInstruction
		}
	}

	// decrement the counts for the one that was chosen
	colorCounts[chosenDestination]--

	return chosenDestination, maxDistance
}

func countRemainingColors(colorCounts map[rune]int) int {
	totalCounts := 0
	for _, count := range colorCounts {
		totalCounts += count
	}

	return totalCounts
}
