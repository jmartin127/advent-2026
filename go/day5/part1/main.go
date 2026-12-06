/*
--- Day 5: Rhythmic Factory ---
You exit the mountain pass and turn the corner to arrive at some kind of large manufacturing facility. Although the facility produces a vast assortment of useful components, what you're here for today is multiple large tanks of magic smoke.

The Elves don't need any help loading the magic smoke onto the train, so you spend a few minutes exploring the interesting machines in the facility. In one room, a group of Elves is struggling to operate what appears to be a normal microwave.

As you approach, you discover that the Elves are just trying to figure out how to input the appropriate cook time for their lunch. Once you're close enough to read the button labels, you immediately realize the problem: this isn't actually a normal microwave at all. It's a fancy microwave.

Fancy microwaves are similar to normal microwaves. They have a screen which can display digits, and they have buttons that let you input the cook time. However, one important difference is that fancy microwaves have unusual buttons (for optimized product experience ergonomics, apparently).

The screen initially displays the value 0. The available buttons (your puzzle input) might be any of the following, where A and B are placeholders for numbers:

[A]: When pressed, appends A to the displayed value. (If the displayed value was 0, it is replaced with A instead.) So, if the screen currently shows 0, pushing [3] once would change the value to 3, and pushing it a second time would change the value to 33.
[*A]: When pressed, multiplies the displayed value by A. If the screen currently shows 0, pushing [*11] once would leave the value as 0; if the screen currently shows 123, pushing [*11] would change the value to 1353.
[/A]: When pressed, divides the displayed value by A, rounded down. If the screen currently shows 118, pushing [/7] would change the value to 16; pushing [/7] again would change the value to 2.
[A->B]: When pressed, replaces all instances of A in the displayed value with B. If the screen currently shows 101, pushing [1->8] would change the value to 808. If the screen currently shows 0, pushing [0->8] would change the value to 8.
[oct]: When pressed, replaces the displayed value with the digits of its octal representation. If the screen currently shows 123, pushing [oct] would change the value to 173; pushing [oct] a second time would change the value to 255.
[bksp]: When pressed, removes the rightmost digit of the displayed value. (If the displayed value only had one digit, the value becomes 0 instead.) If the screen currently shows 26, pushing [bksp] would change the value to 2; pushing [bksp] a second time would change the value to 0, and pushing [bksp] again would leave the value as 0.
Rather than call you every time they want to cook something in the microwave, the Elves would like to know every number that they can reach with at most three button presses (starting from the screen displaying 0).

For example, suppose the fancy microwave had these buttons:

[9] [*9] [/2] [1->9] [oct] [bksp]
Starting from 0, you could obtain the following numbers with at most three button presses (where each number is followed by an example method to obtain it):

0: (no buttons pushed)
1: [9][oct][bksp]
2: [9][/2][/2]
4: [9][/2]
5: [9][oct][/2]
8: [9][*9][bksp]
9: [9]
11: [9][oct]
13: [9][oct][oct]
36: [9][/2][*9]
40: [9][*9][/2]
49: [9][9][/2]
81: [9][*9]
89: [9][*9][1->9]
99: [9][9]
119: [9][oct][9]
121: [9][*9][oct]
143: [9][9][oct]
729: [9][*9][*9]
819: [9][*9][9]
891: [9][9][*9]
999: [9][9][9]
The sum of all of these numbers (counting each distinct number only once) is 4268.

Considering just the buttons on the Elves' fancy microwave, what is the sum of every number reachable in at most three button presses?
*/
package main

import (
	"advent-2026/helpers"
	"fmt"
	"strconv"
	"strings"
)

func main() {
	input := helpers.ReadLine("../input.txt")
	rawButtons := strings.Split(input, " ")
	buttons := []string{}
	for _, button := range rawButtons {
		buttons = append(buttons, button[1:len(button)-1])
	}

	// try all combinations
	results := make(map[string]bool)
	for _, button := range buttons {
		// single button
		result := handleButtons([]string{button}, "0")
		results[result] = true

		// two buttons
		for _, buttonTwo := range buttons {
			result := handleButtons([]string{button, buttonTwo}, "0")
			results[result] = true

			// three buttons
			for _, buttonThree := range buttons {
				result := handleButtons([]string{button, buttonTwo, buttonThree}, "0")
				results[result] = true
			}
		}
	}

	// final results
	sum := 0
	for result := range results {
		val, _ := strconv.Atoi(result)
		sum += val
	}
	println(sum)
}

func handleButtons(buttons []string, display string) string {
	currentDisplay := display
	for _, button := range buttons {
		currentDisplay = handleButton(button, currentDisplay)
	}
	return currentDisplay
}

func handleButton(button string, display string) string {
	switch {
	// When pressed, removes the rightmost digit of the displayed value. (If the displayed value only
	// had one digit, the value becomes 0 instead.) If the screen currently shows 26, pushing [bksp]
	// would change the value to 2; pushing [bksp] a second time would change the value to 0, and
	// pushing [bksp] again would leave the value as 0.
	case button == "bksp":
		if len(display) <= 1 {
			return "0"
		}
		return display[0 : len(display)-1]
	// When pressed, replaces the displayed value with the digits of its octal representation. If the
	// screen currently shows 123, pushing [oct] would change the value to 173; pushing [oct] a second
	// time would change the value to 255.
	case button == "oct":
		val, _ := strconv.Atoi(display)
		return fmt.Sprintf("%o", val)
	// [A->B]: When pressed, replaces all instances of A in the displayed value with B. If the screen
	// currently shows 101, pushing [1->8] would change the value to 808. If the screen currently shows
	// 0, pushing [0->8] would change the value to 8.
	case strings.Contains(button, "->"):
		return strings.ReplaceAll(display, string(button[0]), string(button[len(button)-1]))
	// [/A]: When pressed, divides the displayed value by A, rounded down. If the screen currently
	// shows 118, pushing [/7] would change the value to 16; pushing [/7] again would change the
	// value to 2.
	case strings.Contains(button, "/"):
		divisor, _ := strconv.Atoi(string(button[1:]))
		dividend, _ := strconv.Atoi(display)
		result := int(dividend / divisor)
		return strconv.Itoa(result)
	/// [*A]: When pressed, multiplies the displayed value by A. If the screen currently shows 0,
	// pushing [*11] once would leave the value as 0; if the screen currently shows 123, pushing [*11]
	// would change the value to 1353.
	case strings.Contains(button, "*"):
		operandB, _ := strconv.Atoi(string(button[1:]))
		operandA, _ := strconv.Atoi(display)
		result := operandA * operandB
		return strconv.Itoa(result)
	// [A]: When pressed, appends A to the displayed value. (If the displayed value was 0, it is replaced
	// with A instead.) So, if the screen currently shows 0, pushing [3] once would change the value to 3,
	// and pushing it a second time would change the value to 33.
	default:
		if display == "0" {
			return button
		}
		return display + button
	}

}
