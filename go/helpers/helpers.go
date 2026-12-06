package helpers

import (
	"bufio"
	"os"
)

// ReadLines reads a file and returns its contents as a slice of strings (one per line).
func ReadLines(name string) ([]string, error) {
	file, err := os.Open(name)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var lines []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}

	return lines, scanner.Err()
}

func ReadLine(name string) string {
	lines, err := ReadLines("../input.txt")
	if err != nil {
		panic(err)
	}

	return lines[0]
}
