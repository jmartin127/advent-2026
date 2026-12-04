/*
--- Part Two ---
As you're finishing your analysis, one of the Elves points out that the local afforestation protocols don't actually require that the trees be planted in a grid-aligned way. The resulting squares might be rotated!

Your job is once again to count squares, but now, you'll need to include squares at any rotation. For example, these maps each contain one square:

#...#
.....
.....
.....
#...#
.#...
....#
.....
#....
...#.
..#..
.....
#...#
.....
..#..
....#..
.......
#......
.......
......#
.......
..#....
These maps each contain 6 squares (four small squares, a medium square, and a large square):

#..#..#
.......
.......
#..#..#
.......
.......
#..#..#
..#....
....#..
.#....#
...#...
#....#.
..#....
....#..
This map contains 5 squares:

#.###
.##.#
##.##
.#.#.
.##.#
This map contains 196 squares:

#######
#######
#######
#######
#######
#######
#######
*/
package main

import (
	"bufio"
	"os"
)

type Point struct {
	i int
	j int
}

func main() {
	matrix := loadMatrix("../input.txt")
	total := 0
	for i, row := range matrix {
		for j := range row {
			point := Point{
				i: i,
				j: j,
			}
			result := findNumSquaresAtPosition(point, matrix)
			total += result
		}
	}
	println(total)
}

func findNumSquaresAtPosition(point Point, matrix [][]bool) int {
	// see if this position is worth interrogating further
	if !matrix[point.i][point.j] {
		return 0
	}

	// now check all permutations of "squares", by passing in the points:
	// first:  never changes
	// second: to the right and down (never up or to the left)
	numFound := 0
	for i := point.i; i < len(matrix); i++ {
		for j := point.j + 1; j < len(matrix); j++ { // TODO see if this is right (plus 1)
			second := Point{
				i: i,
				j: j,
			}
			if hasSquareStartingAtPoints(point, second, matrix) {
				numFound++
			}
		}
	}

	return numFound
}

// Accounts for any type of square (slanted, etc.)
func hasSquareStartingAtPoints(first Point, second Point, matrix [][]bool) bool {
	// fmt.Printf("Checking first (%d,%d) vs second (%d,%d)\n", first.i, first.j, second.i, second.j)
	if !hasValueAtPosition(first, matrix) || !hasValueAtPosition(second, matrix) {
		return false
	}

	// check for same position
	if first.i == second.i && first.j == second.j {
		return false
	}

	// run (2nd point's j minus 1st point's j)
	rise := second.i - first.i
	if rise < 0 {
		return false
	}

	// rise (2nd point's i minus 1st point's i)
	run := second.j - first.j
	if run < 0 {
		return false
	}

	//fmt.Printf("Setting third i=%d. Second i = %d, run = %d\n", second.i+run, second.i, run)
	third := Point{
		i: second.i + run,
		j: second.j - rise,
	}
	fourth := Point{
		i: first.i + run,
		j: first.j - rise,
	}
	// fmt.Printf("\tchecking third (%d,%d) vs fourth (%d,%d), run=%d, rise=%d\n", third.i, third.j, fourth.i, fourth.j, rise, run)
	if !hasValueAtPosition(third, matrix) || !hasValueAtPosition(fourth, matrix) {
		return false
	}

	//fmt.Printf("Found square at point i=%d, j=%d, run=%d, rise=%d\n", first.i, first.j, rise, run)
	//fmt.Printf("\t\tOne (%d,%d), Two (%d,%d), Three (%d,%d), Four (%d,%d)\n", first.i, first.j, second.i, second.j, third.i, third.j, fourth.i, fourth.j)

	return true
}

func hasValueAtPosition(point Point, matrix [][]bool) bool {
	if point.i < 0 || point.j < 0 {
		return false
	}

	if point.i >= len(matrix) || point.j >= len(matrix) {
		return false
	}

	return matrix[point.i][point.j]
}

// Note: matrix[i][j] is for the jth column of the ith row
// e.g., .................................#..................#........................#......#.#...#.#.......................................#........
func loadMatrix(filePath string) [][]bool {
	file, err := os.Open(filePath)
	if err != nil {
		panic(err)
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)

	matrix := [][]bool{}
	for scanner.Scan() {
		chars := []rune(scanner.Text())
		row := []bool{}
		for _, char := range chars {
			row = append(row, char == '#')
		}
		matrix = append(matrix, row)
	}
	if scanner.Err() != nil {
		panic(scanner.Err())
	}

	return matrix
}
