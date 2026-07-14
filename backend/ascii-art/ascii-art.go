package asciiart

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

/*
function for reading given txt and
creating a map where key - symbol, value - arr with
file representation of that symbol
*/

/* IDK why it is with smaller letter
ig it is the same fileread function as mine
*/

func FileRead(filename string) (map[int][]string, error) {
	file, err := os.Open(filename) //trying to open file and checking for the error

	if err != nil {
		return nil, err
	}
	defer file.Close() //1. function returns values if err exists. 2. defer closing file. 3. function fully exits

	scanner := bufio.NewScanner(file) //wrapping the file into scanner - tool for reading file line by line

	n := 32 //first printable symbol in ascii
	m := make(map[int][]string)
	text := ""
	for scanner.Scan() { //reading file line by line
		text = scanner.Text() //assigning the value of the row to the variable text
		if len(text) > 1 {    //just checking for the '\n'
			m[n] = append(m[n], text)
		}

		if len(m[n]) == 8 { //each symbol in file is consisting from 8 rows, and if map of certain symbols is full, we start from the next symbol
			n++
		}
	}
	if err := scanner.Err(); err != nil { //catching an error from the file if exists
		return nil, fmt.Errorf("Error scanning file: %v", err)
	}

	return m, nil
}

/*
Renderer function
*/

func PrintAscii(text string, symbols map[int][]string) string {
	var result string

	parts := strings.Split(text, "\n") //handling multi-line input

	for _, part := range parts {
		if part == "" { //if line is empty just adding newline
			result += "\n"
			continue
		}

		for i := 0; i < 8; i++ { //iterating the whole word and adding a first values of arrays of each symbol stored in array
			for _, char := range part {
				if _, ok := symbols[int(char)]; !ok {
					continue // skip characters not in the font map
				}
				result += symbols[int(char)][i]
			}
			result += "\n"
		}
	}

	return result
}
