/*
--- Part Two ---
Sometimes, when their code is compiling, the Elves have time for more than three button presses. They'd like to know every number they can make using the buttons on the fancy microwave.

Of course, even fancy microwaves have limits, regardless of what the fancy salespeople want you to believe. In this case, the fancy microwave's screen can only display at most four digits. As a safety feature, if a button would cause the value displayed by the screen to exceed four digits, that button instead does nothing.

So, if the displayed value were 4096, pushing [*2] would change the value to 8192. However, pushing [*2] while the screen shows 8192 would have no effect, leaving the displayed value as 8192.

Consider the above example again. Starting from 0, you could obtain many different numbers with any number of button presses. The sum of every distinct number you could obtain is 35332647.

What is the sum of every number reachable in any number of button presses?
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

	// run the combos
	results := make(map[string]bool)
	seen := make(map[string]map[string]bool)
	for _, path := range buttons {
		initialDisplay := handleButton(path, "0")
		results[initialDisplay] = true
		followAllPaths(buttons, []string{initialDisplay}, results, seen)
	}

	// final summation
	finalTotal := sumResults(results)
	fmt.Printf("Final total %d. Length: %d\n", finalTotal, len(results))
}

/*
Input: Current paths + result for each possible path.
Recursive base case: Already seen the display + button combination (value is deterministic)
Logic: Take each current path, and add every button to it. Compute the new result.
*/
func followAllPaths(buttons []string, displays []string, results map[string]bool, seen map[string]map[string]bool) {
	for _, display := range displays {
		for _, button := range buttons {
			// base case
			if inner, ok := seen[display]; ok {
				if _, exists := inner[button]; exists {
					return
				}
			}

			// mark as seen
			if seen[display] == nil {
				seen[display] = make(map[string]bool)
			}
			seen[display][button] = true

			newVal := handleButton(button, display)
			// the fancy microwave's screen can only display at most four digits. As a safety feature,
			// if a button would cause the value displayed by the screen to exceed four digits, that
			// button instead does nothing.
			result := display
			if len(newVal) <= 4 {
				result = newVal
			}

			// add to the result set
			results[result] = true

			// add to the set of paths and recurse further
			followAllPaths(buttons, []string{result}, results, seen)
		}
	}
}

func sumResults(results map[string]bool) int {
	// final results
	sum := 0
	for result := range results {
		val, _ := strconv.Atoi(result)
		sum += val
	}
	return sum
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
