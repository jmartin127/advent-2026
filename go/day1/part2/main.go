/*
--- Part Two ---
That worked perfectly! The Elves quickly locate all the contraptions, apparatuses, and gizmos they need.

While they're loaded onto the train, you go to help the Elves looking for the remaining three types of things they need: thingamabobs, thingamajigs, and screws. One of the Elves vaguely recalls her grandfather complaining about how he had to walk all the way across the shed every time he needed a thingamajig, thingamabob, or a screw, since there were always so few containers of each.

This time, you'll need to identify the three least common IDs in the list. In the example list above, the three least common IDs are 45, 78, and 55; these multiply together to produce 193050.

Analyze your list of IDs again. What do you get if you multiply together the three IDs which appear least often?
*/

package main

import (
	"bufio"
	"os"
	"cmp"
	"maps"
	"slices"
	"strconv"
)

func main() {
	file, err := os.Open("../input.txt")
	if err != nil {
		panic(err)
	}
	defer file.Close()

	containerIdsByCount := make(map[int]int)
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		containerId, err := strconv.Atoi(line)
		if err != nil {
			panic(err)
		}
		containerIdsByCount[containerId]++
	}
	println("Number of unique container IDs: ", len(containerIdsByCount))

	sortedContainerIds := slices.SortedFunc(maps.Keys(containerIdsByCount), func(a, b int) int {
		return cmp.Compare(containerIdsByCount[a], containerIdsByCount[b])
	})

	result := sortedContainerIds[0] * sortedContainerIds[1] * sortedContainerIds[2]
	println("Result: ", result)
}
