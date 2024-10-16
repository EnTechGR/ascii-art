package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	input := os.Args[1]

	font := "standard.txt"

	if len(os.Args) > 2 {
		font = os.Args[2]
	}

	lines := LocateLines(input)

	err := PrintLinesFromArray(font, lines)
	if err != nil {
		fmt.Print(err)
	}
}

// LocateLines locates the lines to start printing each word seperately.
// Returns a two-dimensional slice of integers where each index represents a word and
// its inner indexes represent the lines of each letter of the word
// For example: "Hello\nworld" will become -> [[362 623 686 686 713] [785 713 740 686 614]]
// Note that we seperate words only when we encounter "\n" and not " "
func LocateLines(input string) [][]int {
	// Replace "\r\n" to handle thinkertoy.txt Windows format
	input = strings.Replace(input, "\r\n", "\n", -1)
	// Split into different words when encountering "\n"
	array := strings.Split(input, "\\n")

	// Initialize an empty slice of slices to store the lines we need to start from
	lines := make([][]int, len(array))

	for i, word := range array {
		// Initialize a new slice for the current word
		lines[i] = []int{}
		for _, letter := range word {
			// Convert the letter to its integer representation (Unicode code point)
			line := int(letter)

			// Apply the mathematical formula to find the line number
			lineFromText := (line-32)*9 + 2

			// Append the result to the slice for the current word
			lines[i] = append(lines[i], lineFromText)
		}
	}
	return lines
}

// PrintLinesFromArray reads the specified lines from a text file and prints them
// Before continuing to the next index of the two-dimensional slice, it will print the next 8 lines of each index in the inner array
func PrintLinesFromArray(filename string, lineNumbers [][]int) error {
	// Read the entire file into memory
	content, err := os.ReadFile(filename)
	if err != nil {
		return err
	}

	// Split the content into lines
	lines := strings.Split(string(content), "\n")

	// // Iterate over each array of line numbers
	for i, lineArray := range lineNumbers {
		for i := 0; i < 8; i++ {
			// if we find an empty array, we break the loop without printing anything
			if len(lineArray) == 0 {
				break
			}
			// Print the next 8 lines of each index in the array
			for j := 0; j < len(lineArray); j++ {
				fmt.Print(lines[lineArray[j]-1])
				lineArray[j]++
			}
			fmt.Println()
		}
		if i != len(lineNumbers)-1 {
			// Print a newline after finishing each inner array except the last one
			fmt.Println()
		}

	}

	return nil
}
