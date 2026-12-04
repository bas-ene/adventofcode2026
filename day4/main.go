package main

import (
	"bytes"
	"fmt"
	"log"
	"os"
	"strings"
)

const (
	FILENAME = "input.txt"
)

func partOne(fileBuf []byte) {

	// I really wanted to solve this using rexegs, but go std does not support backreferences
	result := 0
	for line := range bytes.Lines(fileBuf) {
		incompleteBarcode := strings.TrimSpace(string(line))
		for subStringLenght := 1; subStringLenght <= len(incompleteBarcode); subStringLenght++ {
			// really hating this repeated allocation, should just allocate once and reset
			substring := make([]rune, subStringLenght)
			matches := true
			for idx, ch := range incompleteBarcode {
				j := idx % subStringLenght
				if ch == '?' {
					continue
				}
				if substring[j] == 0 {
					substring[j] = ch
				} else if substring[j] != ch {
					matches = false
					break
				}
			}
			if matches {
				result += subStringLenght
				break
			}
		}
	}
	fmt.Println(result)
}

func partTwo(fileBuf []byte) {

	// I really wanted to solve this using rexegs, but go std does not support backreferences
	result := 0
	longBarcode := bytes.Join(bytes.Split(fileBuf, []byte{'\n'}), []byte{})
	for subStringLenght := 1; subStringLenght <= len(longBarcode); subStringLenght++ {
		// really hating this repeated allocation, should just allocate once and reset
		substring := make([]rune, subStringLenght)
		matches := true
		for idx, ch := range longBarcode {
			j := idx % subStringLenght
			if ch == '?' {
				continue
			}
			if substring[j] == 0 {
				substring[j] = rune(ch)
			} else if substring[j] != rune(ch) {
				matches = false
				break
			}
		}
		if matches {
			result += subStringLenght
			break
		}
	}
	fmt.Println(result)
}

// the problem basically asks to find the shortest substring of a given string that concatenated enough times and truncated to len(s), matches s; with the addition of ? which are basically jollies
// then, sum the length of the substrings
func main() {
	fileBuf, err := os.ReadFile(FILENAME)
	if err != nil {
		log.Fatal(err)
	}
	partOne(fileBuf)
	partTwo(fileBuf)
}
