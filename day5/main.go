package main

import (
	"bytes"
	"fmt"
	"log"
	"os"
	"strconv"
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

func replaceAB(A, B int) func(int) int {
	return func(x int) int {
		if x == 0 {
			if A == 0 {
				return B
			}
			return 0
		}
		res, place := 0, 1
		for x > 0 {
			digit := x % 10
			if digit == A {
				digit = B
			}
			res += digit * place
			x /= 10
			place *= 10
		}
		return res
	}
}

func oct() func(int) int {
	return func(x int) int {
		res, place := 0, 1
		for x > 0 {
			res += (x % 8) * place
			x /= 8
			place *= 10
		}
		return res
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

func partTwo(fileBuf []byte) {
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
	seen[0] = true
	// gotta make a bfs
	currentLevelNumbers := make([]int, 0)

	for _, op := range starting {
		res := op(0)
		if !seen[res] {
			sum += res
			seen[res] = true
			currentLevelNumbers = append(currentLevelNumbers, res)
		}
	}

	nextLevelNumbers := make([]int, 0)
	for len(currentLevelNumbers) > 0 {
		nextLevelNumbers = nextLevelNumbers[:0] // Reset length to 0
		for _, num := range currentLevelNumbers {
			for _, op := range operations {
				res := op(num)
				if !seen[res] && res <= 9999 {
					sum += res
					seen[res] = true
					nextLevelNumbers = append(nextLevelNumbers, res)
				}
			}
		}

		currentLevelNumbers, nextLevelNumbers = nextLevelNumbers, currentLevelNumbers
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
	partTwo(fileBuf)
}
