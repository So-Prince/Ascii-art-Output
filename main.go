package main

import (
	"fmt"
	"log"
	"os"
	"strings"
)

func Ascii_Output(input string, fileName string) {
	fontFile := "banner/" + os.Args[3] + ".txt"
	file, err := os.ReadFile(fontFile)

	if err != nil {
		log.Fatal(err)
	}

	result := strings.Split(string(file), "\n")
	for i, line := range result {
		result[i] = strings.TrimRight(line, "\r")
	}
	font := strings.Split(input, "\\n")

	var ascii rune = 1
	var output strings.Builder

	for _, ch := range font {
		if ch == "" {
			output.WriteString("\n")
			continue
		}

		for line := 0; line < 8; line++ {
			for _, char := range ch {
				if char < 32 || char > 126 {
					continue
				}
				index := (char-32)*9 + ascii
				output.WriteString(result[index])
			}
			ascii++
			output.WriteString("\n")
		}
		ascii = 1
	}

	err = os.WriteFile(fileName, []byte(output.String()), 0644)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	fmt.Println("ASCII art written to", fileName)
}

func main() {
	args := os.Args

	if len(args) < 2 {
		fmt.Println("Usage: go run . [OPTION] [STRING] [BANNER]")
		return
	}

	var outputFile string
	var input string

	// Case 1: With --output flag
	if strings.HasPrefix(args[1], "--output=") {
		outputFile = strings.TrimPrefix(args[1], "--output=")

		if outputFile == "" || len(args) < 3 {
			fmt.Println("Usage: go run . [OPTION] [STRING] [BANNER]")
			return
		}

		input = args[2]

	} else if len(args) == 2 {
		// Case 2: Only STRING (no flag)
		input = args[1]
		outputFile = "fileName.txt"

	} else {
		// Invalid format
		fmt.Println("Usage: go run . [OPTION] [STRING] [BANNER]")
		return
	}

	if input == "" {
		fmt.Println()
		return
	}

	if input == "\n" {
		return
	}

	Ascii_Output(input, outputFile)
}
