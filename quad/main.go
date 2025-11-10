package main

import (
	"bufio"
	"fmt"
	"os"
)

// Define the Quad function type
type Quad func([]string, int, int) bool

// Define a struct to hold quad names and functions
type QuadStruct struct {
	name  string
	check Quad
}

// Add the quad checking functions (you need to implement these)
func checkQuadA(lines []string, width, height int) bool {
	// Implement QuadA checking logic
	// Example pattern: corners with 'o', horizontal with '-', vertical with '|'
	if height < 1 || width < 1 {
		return false
	}

	// Check first line
	if len(lines[0]) != width || lines[0][0] != 'o' || lines[0][width-1] != 'o' {
		return false
	}
	for i := 1; i < width-1; i++ {
		if lines[0][i] != '-' {
			return false
		}
	}

	// Check middle lines
	for j := 1; j < height-1; j++ {
		if len(lines[j]) != width || lines[j][0] != '|' || lines[j][width-1] != '|' {
			return false
		}
		for i := 1; i < width-1; i++ {
			if lines[j][i] != ' ' {
				return false
			}
		}
	}

	// Check last line
	if height > 1 {
		if len(lines[height-1]) != width || lines[height-1][0] != 'o' || lines[height-1][width-1] != 'o' {
			return false
		}
		for i := 1; i < width-1; i++ {
			if lines[height-1][i] != '-' {
				return false
			}
		}
	}

	return true
}

func checkQuadB(lines []string, width, height int) bool {
	// Your existing QuadB function here
	if height < 1 || width < 1 {
		return false
	}

	// Check first line
	if len(lines[0]) != width || lines[0][0] != '/' || lines[0][width-1] != '\\' {
		return false
	}
	for i := 1; i < width-1; i++ {
		if lines[0][i] != '*' {
			return false
		}
	}

	// Check middle lines
	for j := 1; j < height-1; j++ {
		if len(lines[j]) != width || lines[j][0] != '*' || lines[j][width-1] != '*' {
			return false
		}
		for i := 1; i < width-1; i++ {
			if lines[j][i] != ' ' {
				return false
			}
		}
	}

	// Check last line (if height > 1)
	if height > 1 {
		if len(lines[height-1]) != width || lines[height-1][0] != '\\' || lines[height-1][width-1] != '/' {
			return false
		}
		for i := 1; i < width-1; i++ {
			if lines[height-1][i] != '*' {
				return false
			}
		}
	}

	return true
}

// Add placeholder functions for the other quads
func checkQuadC(lines []string, width, height int) bool {
	// Implement QuadC logic
	return false
}

func checkQuadD(lines []string, width, height int) bool {
	// Implement QuadD logic
	return false
}

func checkQuadE(lines []string, width, height int) bool {
	// Implement QuadE logic
	return false
}

func main() {
	// Read input from stdin
	scanner := bufio.NewScanner(os.Stdin)
	var lines []string

	for scanner.Scan() {
		line := scanner.Text()
		lines = append(lines, line)
	}

	if len(lines) == 0 {
		fmt.Println("Not a quad function")
		return
	}

	// Calculate dimensions
	height := len(lines)
	width := len(lines[0])

	// Check if all lines have the same width
	for _, line := range lines {
		if len(line) != width {
			fmt.Println("Not a quad function")
			return
		}
	}

	// Define all quad functions to check
	quads := []QuadStruct{
		{"quadA", checkQuadA},
		{"quadB", checkQuadB},
		{"quadC", checkQuadC},
		{"quadD", checkQuadD},
		{"quadE", checkQuadE},
	}

	// Check which quads match
	var matches []string
	for _, quad := range quads {
		if quad.check(lines, width, height) {
			matches = append(matches, quad.name)
		}
	}

	// Handle results
	if len(matches) == 0 {
		fmt.Println("Not a quad function")
	} else if len(matches) == 1 {
		fmt.Printf("[%s] [%d] [%d]\n", matches[0], width, height)
	} else {
		// Sort alphabetically and join with "||"
		for i := 0; i < len(matches); i++ {
			for j := i + 1; j < len(matches); j++ {
				if matches[i] > matches[j] {
					matches[i], matches[j] = matches[j], matches[i]
				}
			}
		}

		result := ""
		for i, match := range matches {
			if i > 0 {
				result += " || "
			}
			result += fmt.Sprintf("[%s] [%d] [%d]", match, width, height)
		}
		fmt.Println(result)
	}
}
