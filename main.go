package main

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Error")
		return
	}

	mode := "decode"   // default mode
	fromFile := false  // read input from file
	multiLine := false // multiline disabled by default
	input := ""

	// Parse command-line arguments
	for _, arg := range os.Args[1:] {
		switch arg {
		case "-e":
			mode = "encode"
		case "-f":
			fromFile = true
		case "-m":
			multiLine = true
		default:
			input = arg
		}
	}

	if input == "" {
		fmt.Println("Error")
		return
	}

	var data string

	// Read input
	if fromFile {
		bytes, err := os.ReadFile(input)
		if err != nil {
			fmt.Println("Error")
			return
		}
		data = string(bytes)
	} else {
		data = input
	}

	// Enforce single-line behavior unless -m is provided
	if !multiLine {
		data = strings.SplitN(data, "\n", 2)[0]
	}

	var output string
	var err error

	// Encode or decode
	if mode == "encode" {
		output = encode(data)
	} else {
		output, err = decode(data)
		if err != nil {
			fmt.Println("Error")
			return
		}
	}

	fmt.Print(output)
}

// decode expands patterns like [5 #]
func decode(input string) (string, error) {
	var result strings.Builder

	for i := 0; i < len(input); {
		if input[i] != '[' {
			result.WriteByte(input[i])
			i++
			continue
		}

		end := strings.IndexByte(input[i:], ']')
		if end == -1 {
			return "", errors.New("unbalanced brackets")
		}

		chunk := input[i+1 : i+end]
		space := strings.IndexByte(chunk, ' ')
		if space == -1 {
			return "", errors.New("missing space")
		}

		countStr := chunk[:space]
		text := chunk[space+1:]
		if text == "" {
			return "", errors.New("empty text")
		}

		count, err := strconv.Atoi(countStr)
		if err != nil {
			return "", err
		}

		for j := 0; j < count; j++ {
			result.WriteString(text)
		}

		i += end + 1
	}

	return result.String(), nil
}

// encode compresses repeated characters into [n x]
func encode(input string) string {
	if input == "" {
		return ""
	}

	var result strings.Builder
	count := 1

	for i := 1; i <= len(input); i++ {
		if i < len(input) && input[i] == input[i-1] {
			count++
		} else {
			if count > 3 {
				result.WriteString(fmt.Sprintf("[%d %c]", count, input[i-1]))
			} else {
				result.WriteString(strings.Repeat(string(input[i-1]), count))
			}
			count = 1
		}
	}

	return result.String()
}
