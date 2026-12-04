/*
--- Part Two ---
You give the Elves the barcode printer instructions, but there seems to have been a miscommunication. That document they gave you wasn't a list of barcodes - it was one barcode. They aren't sure how all the random newlines got in there.

Start by removing all of the newlines in your document; this will leave you with the actual, very long barcode that needs reprinting. For example, suppose you were originally given this document:

rro??
?g
?g???
??r?????
??g?
??
yy?v?o
???v
b?g??
?y??v?or
????r?o
??
?????
?r??v?r
Removing the extra whitespace leaves you with this long barcode:

rro???g?g?????r???????g???yy?v?o???vb?g???y??v?or????r?o????????r??v?r
You still need to find the shortest sequence of instructions which causes the printer to eventually produce the barcode. In this example, this requires a minimum of 16 instructions, such as rrovbrgogryybvro.

What is the fewest number of instructions required to reprint the single giant barcode?
*/
package main

import (
	"advent-2026/helpers"
	"fmt"
	"log"
)

func main() {
	lines, err := helpers.ReadLines("../input.txt")
	if err != nil {
		log.Fatal(err)
	}

	// concat the lines into one long line
	line := ""
	for _, l := range lines {
		line += l
	}

	uniqChars := uniqueCharacters(line)
	fmt.Printf("line: %s, count: %d\n", line, uniqChars)
	seq := findShortestSequence(uniqChars, line)
	fmt.Printf("\tLen %d, Seq: %s\n", len(seq), seq)
	fmt.Printf("Final Result %d\n", len(seq))
}

func findShortestSequence(uniqChars map[rune]int, partialBarcode string) string {
	if len(uniqChars) == 0 {
		return "r"
	}
	if len(uniqChars) == 1 {
		for char := range uniqChars {
			return string(char)
		}
	}

	// convert the partialBarcode to runes
	chars := []rune(partialBarcode)

	var validSeq string
	for seqLen := 2; ; seqLen++ {
		validSeq = findValidSeq(seqLen, chars)
		if validSeq != "" {
			break
		}
	}

	return validSeq
}

func findValidSeq(seqLen int, chars []rune) string {

	seq := ""
	for frame := 0; frame < seqLen; frame++ {
		charFound := findValidCharForFrame(frame, seqLen, chars)
		if charFound == 0 {
			return ""
		}

		seq += string(charFound)
	}

	return seq
}

func findValidCharForFrame(frame int, seqLen int, chars []rune) rune {
	var currentChar rune
	for i := frame; i < len(chars); i += seqLen {
		// initialize
		if currentChar == 0 {
			currentChar = chars[i]
			continue
		}

		// frame is matching the repeating pattern... continue
		if chars[i] == currentChar {
			continue
		}

		// back propogate the '?' if needed
		if currentChar == '?' {
			currentChar = chars[i]
			continue
		}

		// forward propogate into '?' positions
		if chars[i] == '?' {
			continue
		}

		// frame is not matching the repeating pattern... need to increase the seqLen and start over
		return 0
	}

	// for any valid character, just do 'r'
	if currentChar == '?' {
		return 'r'
	}

	return currentChar
}

// Finds the number of unique characters in the string, excluding the '?' symbol
func uniqueCharacters(line string) map[rune]int {
	runes := []rune(line)
	charCounts := make(map[rune]int)
	for _, rune := range runes {
		if rune != '?' {
			charCounts[rune]++
		}
	}

	return charCounts
}
