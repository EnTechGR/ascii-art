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
	input = strings.Replace(input, "\r\n", "\n", -1)
	array := strings.Split(input, "\\n")
	fmt.Println("Array: ", array)
	fmt.Println(len(array))

	lines := LocateLines(array)
	fmt.Println(lines)
	err := PrintLinesFromArray(font, lines)
	if err != nil {
		fmt.Print(err)
	}
}

func LocateLines(array []string) [][]int {
	// Initialize an empty slice of slices!
	lines := make([][]int, len(array))

	// Loop through the array of words
	for i, word := range array {
		// Initialize a new slice for the current word
		lines[i] = []int{}
		// Loop through each letter in the word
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
			if len(lineArray) == 0 {
				break
			}
			for j := 0; j < len(lineArray); j++ {
				fmt.Print(lines[lineArray[j]-1])
				lineArray[j]++
			}
			fmt.Println()
		}
		if i != len(lineNumbers)-1 {
			// Print a newline after finishing each inner array
			fmt.Println()
		}

	}

	return nil
}
