package main

import (
	"bytes"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
)

const (
	FILENAME = "input.txt"
)

func insertA(A int) func(int) int {
	return func(x int) int {
		return x*10 + A
	}
}

func timesA(A int) func(int) int {
	return func(x int) int {
		return x * A
	}
}

func overA(A int) func(int) int {
	return func(x int) int {
		return x / A
	}
}

func replaceAB(A int, B int) func(int) int {
	return func(x int) int {
		s := strconv.FormatInt(int64(x), 10)
		s = strings.Replace(s, strconv.FormatInt(int64(A), 10), strconv.FormatInt(int64(B), 10), -1)
		res, _ := strconv.ParseInt(s, 10, 64)
		return int(res)
	}
}

func oct() func(int) int {
	return func(x int) int {
		oct := fmt.Sprintf("%o", x)
		newVal, _ := strconv.ParseInt(oct, 10, 64)
		return int(newVal)
	}
}

func bksp() func(int) int {
	return overA(10)
}

func partOne(fileBuf []byte) {
	// get buttons
	buttons := bytes.Split(bytes.TrimSpace(fileBuf), []byte{' '})
	operations := []func(int) int{}
	starting := []func(int) int{}
	for _, button := range buttons {
		switch button[1:2][0] {
		// [*A]
		case '*':
			A, _ := strconv.ParseInt(string(button[2:3]), 10, 64)
			operations = append(operations, timesA(int(A)))

		// [/A]
		case '/':
			A, _ := strconv.ParseInt(string(button[2:3]), 10, 64)
			operations = append(operations, overA(int(A)))

		// [oct]
		case 'o':
			operations = append(operations, oct())

		// [bksp]
		case 'b':
			operations = append(operations, bksp())

		default:
			// [A]
			A, _ := strconv.ParseInt(string(button[1:2]), 10, 64)
			if len(button) == 3 {
				operations = append(operations, insertA(int(A)))
				starting = append(starting, insertA(int(A)))
			} else {
				// [A->B]
				B, _ := strconv.ParseInt(string(button[4:5]), 10, 64)
				operations = append(operations, replaceAB(int(A), int(B)))
				if A == 0 {
					starting = append(starting, replaceAB(int(A), int(B)))
				}

			}
		}
	}

	sum := 0
	seen := make(map[int]bool, 0)
	interResults := make([]int, 0)
	for _, startingOperation := range starting {
		clear(interResults)
		number := startingOperation(0)
		if !seen[number] {
			sum += number
			seen[number] = true
		}

		// we also compute bksp, think about that later
		for _, operation := range operations {
			interResult := operation(number)
			interResults = append(interResults, interResult)
			// prob se l'abbiamo già visto manco dobbiamo inserirlo
			if !seen[interResult] {
				sum += interResult
				seen[interResult] = true
			}
		}

		for _, iR := range interResults {
			for _, operation := range operations {
				result := operation(iR)
				// prob se l'abbiamo già visto manco dobbiamo inserirlo
				if !seen[result] {
					sum += result
					seen[result] = true
				}
			}
		}
	}
	fmt.Println(sum)
}

// we only have one line of input, each possibile button is separated by a space and inside square brackets.
// we can identify two types of instructions: ones that modify the starting state, and ones that do not.
// we also see that bksp has to be at least the third operation, as there are no operations that make it such that after the first button the result is greater than 10
// it's almost as visiting a graph starting from different points, one for each "starting" button, for a depth of 1, 2, and 3
// we keep track of what numbers we achieved with a map.
// we also assume that each 'A' and 'B' is only one digit long
func main() {
	fileBuf, err := os.ReadFile(FILENAME)
	if err != nil {
		log.Fatal(err)
	}
	partOne(fileBuf)
	//partTwo(fileBuf)
}
