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

	// check every position
	for i, row := range matrix {
		for j := range row {
			total += findNumSquaresAtPosition(Point{i: i, j: j}, matrix)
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
		for j := point.j + 1; j < len(matrix); j++ { // ensure we don't duplicate squares (+1)
			second := Point{i: i, j: j}
			if hasSquareStartingAtPoints(point, second, matrix) {
				numFound++
			}
		}
	}

	return numFound
}

// accounts for any type of square (slanted, etc.), by taking two points and inferring the others
func hasSquareStartingAtPoints(first Point, second Point, matrix [][]bool) bool {
	// check that points 1 and 2 have values (trees)
	if !hasValueAtPosition(first, matrix) || !hasValueAtPosition(second, matrix) {
		return false
	}

	// do not process identical points
	if first.i == second.i && first.j == second.j {
		return false
	}

	// compute the run (2nd point's i minus 1st point's i)
	run := second.j - first.j

	// compute the rise (2nd point's j minus 1st point's j)
	rise := second.i - first.i

	// only to the right and down (avoids duplicates)
	if rise < 0 || run < 0 {
		return false
	}

	// compute & check points 3/4
	third := Point{i: second.i + run, j: second.j - rise}
	fourth := Point{i: first.i + run, j: first.j - rise}
	if !hasValueAtPosition(third, matrix) || !hasValueAtPosition(fourth, matrix) {
		return false
	}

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
