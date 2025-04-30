package asciiart

import (
	"os"
	"strings"
)

func DrawStr(s string, o string) string {
	// Split ASCII art definitions
	arr := []string{}
	if len(os.Args) == 3 && os.Args[2] == "thinkertoy" {
		arr = strings.Split(o, "\r\n\r\n")
	} else if len(os.Args) == 4 && os.Args[3] == "thinkertoy" {
		arr = strings.Split(o, "\r\n\r\n")
	} else {
		arr = strings.Split(o, "\n\n")
	}

	// Convert literal \n to real newlines
	s = strings.ReplaceAll(s, `\n`, "\n")

	// Split the string into lines
	lines := strings.Split(s, "\n")

	// Final result string
	result := ""

	// Loop through each line
	temp := 0
	for _, word := range lines {
		if word == "" {
			if len(lines) == 1 {
				break
			}
			// Stop processing if input has exactly two empty lines to avoid extra newlines
			temp++
			if len(lines) == 2 && temp == 2 {
				break
			}
			// Add a blank line for each empty line
			result += "\n"
			continue
		}

		letters := []string{}
		for _, char := range word {
			if char < 32 || char > 126 {
				continue
			}
			letters = append(letters, arr[char-32])
		}

		// Build each line of the ASCII art row by row
		for i := 0; i < 8; i++ {
			for _, letter := range letters {
				line := []string{}
				if len(os.Args) == 3 && os.Args[2] == "thinkertoy" {
					line = strings.Split(letter, "\r\n")
				} else if len(os.Args) == 4 && os.Args[3] == "thinkertoy" {
					line = strings.Split(letter, "\r\n")
				} else {
					line = strings.Split(letter, "\n")
				}
				result += line[i]
			}
			result += "\n"
		}
	}

	return result
}
