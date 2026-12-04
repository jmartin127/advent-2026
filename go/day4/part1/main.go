/*
--- Day 4: Perilous Pier ---
The ever-growing train slowly rolls to a stop near an array of shipping containers at the top secret North Pole port. Although these containers surely hold many useful things, the Elves are specifically looking for a shipment of parabolas.

The shipping containers are normally well-organized, but things have fallen into mild disarray due to the recent weather. Even the barcodes on the shipping containers have been too damaged to read clearly!

You'll need to repair the shipping container barcodes before you can track down the parabolas. You go to make a list of all of the existing barcodes, but one of the Elves seems to have anticipated this situation and has already put together the list (your puzzle input) for you.

Each line of text in the list represents a single barcode. Barcodes consist of an ordered list of any of six colors: red (r), orange (o), yellow (y), green (g), blue (b), and violet (v).

However, none of the barcodes are in good condition, and parts of the barcodes can't be read at all; whenever a color can't be determined, a question mark (?) is given instead.

For example:

rgbrgbrgbr
?rv
o??v???y
??bg?v??
??b?????
???
Because of the damage, all of the barcodes need to be reprinted. There is a barcode printer available, but it costs money to use due to a licensing agreement nobody can quite remember.

Strangely, the barcode printer charges money per instruction and not based on the length of the barcode being printed. Each instruction consists of a single color, and once you push "print", it will repeat that list of instructions until it has produced a barcode of the desired length. (Once a barcode is printed, the printer's memory is cleared automatically, so you can't reuse instructions between barcodes.)

So, to produce the barcode rgbrgbrgbr, you could provide the printer with the instructions rgbrgbrgbr, but that would be more expensive than necessary. Instead, you'll need to give it the shortest sequence of instructions possible. If you provide the printer with merely rgb, then it will repeat that sequence until the correct length is reached, producing exactly the desired output of rgbrgbrgbr (the final gb or any future rgbs are cut off automatically). So, the fewest instructions you could give the barcode printer to produce rgbrgbrgbr is 3.

The next barcode, ?rv, contains an illegible color. These colors probably weren't important anyway, so you can have the barcode printer produce any color you like in those positions. So, while instructions like orv would cause the barcode to produce output matching the two known colors in the correct positions, you can be more efficient; the instructions vr would cost only 2 and produce the barcode vrv (cutting off the next rvrvrvr...), matching all of the known colors in the barcode you're trying to replace.

The barcode o??v???y requires a minimum of five instructions to reproduce, such as ovyvo. These instructions would cause the barcode printer to produce ovyvoovy.

The barcode ??bg?v?? requires a minimum of four instructions; one way to do this is with bvbg, producing bvbgbvbg.

The barcode ??b????? requires a minimum of one instruction, b, which produces bbbbbbbb.

The fully-illegible barcode ??? can be replaced by sending the printer any instructions, so the minimum number of required instructions is one (like, for example, r, which would produce rrr).

So, in this example, the total number of instructions required to produce every barcode is 16 (3 + 2 + 5 + 4 + 1 + 1).

Figure out the fewest number of instructions required to reprint each barcode in the list. What is the total number of required instructions?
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

	result := 0
	for _, line := range lines {
		uniqChars := uniqueCharacters(line)
		fmt.Printf("line: %s, count: %d\n", line, uniqChars)
		seq := findShortestSequence(uniqChars, line)
		fmt.Printf("\tLen %d, Seq: %s\n", len(seq), seq)
		result += len(seq)
	}
	fmt.Printf("Final Result %d\n", result)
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
	//fmt.Printf("Found valid seq length of %d for partial barcode %s. Valid seq %s\n", len(validSeq), partialBarcode, validSeq)

	return validSeq
}

func findValidSeq(seqLen int, chars []rune) string {
	//fmt.Printf("\t\t\tCalled findValidSeq with seqLen=%d, chars=%+v\n", seqLen, chars)

	seq := ""
	for frame := 0; frame < seqLen; frame++ {
		charFound := findValidCharForFrame(frame, seqLen, chars)
		//fmt.Printf("\t\t\t\tfind valid char for frame=%d, seqLen=%d, charFound=%c\n", frame, seqLen, charFound)
		if charFound == 0 {
			return ""
		}

		seq += string(charFound)
	}

	//fmt.Printf("\t\t\tReturning %s\n", seq)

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
