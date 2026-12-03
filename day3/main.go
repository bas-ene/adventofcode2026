package main

import (
	"bytes"
	"fmt"
	"log"
	"os"
)

const (
	FILENAME = "input.txt"
)

type pair struct {
	r int
	c int
}

func partOne(fileBuf []byte) {
	numOfSquares := 0

	positions := make([]pair, 0)
	trees := make([]bool, 0)
	numOfRows := 0
	for line := range bytes.Lines(fileBuf) {
		line = bytes.TrimSpace(line)
		if len(line) == 0 {
			continue
		}
		for j, b := range line {
			switch b {
			case '.':
				trees = append(trees, false)
			case '#':
				positions = append(positions, pair{numOfRows, j})
				trees = append(trees, true)
			default:
				continue
			}
		}
		numOfRows++
	}

	for i := 0; i < len(positions); i++ {
		p1 := positions[i]
		for j := i + 1; j < len(positions); j++ {
			p2 := positions[j]
			if p2.r != p1.r {
				break
			}
			bottomRow := p1.r + p2.c - p1.c
			if bottomRow >= numOfRows {
				break
			}
			if trees[numOfRows*bottomRow+p1.c] && trees[numOfRows*bottomRow+p2.c] {
				numOfSquares++
			}
		}
	}

	fmt.Println(numOfSquares)
}

// Part two adds the possibility of rotated squares. We don't need to check rotations >= 90°, as it would return to be a normal square.
func partTwo(fileBuf []byte) {

	numOfSquares := 0

	positions := make([]pair, 0)
	trees := make([]bool, 0)
	numOfRows := 0
	for line := range bytes.Lines(fileBuf) {
		line = bytes.TrimSpace(line)
		if len(line) == 0 {
			continue
		}
		for j, b := range line {
			switch b {
			case '.':
				trees = append(trees, false)
			case '#':
				positions = append(positions, pair{numOfRows, j})
				trees = append(trees, true)
			default:
				continue
			}
		}
		numOfRows++
	}

	for i := 0; i < len(positions); i++ {
		p1 := positions[i]
		for j := i + 1; j < len(positions); j++ {
			p2 := positions[j]

			horizontalMovement := p2.c - p1.c
			verticalMovement := p2.r - p1.r

			// these checks are: second points must be on the right of the first, the bottom-left and bottom-right points must not be outside the grid
			if horizontalMovement <= 0 || p1.c-verticalMovement < 0 || p2.r+horizontalMovement >= numOfRows {
				continue
			}

			p3 := pair{p2.r + horizontalMovement, p2.c - verticalMovement}
			p4 := pair{p1.r + horizontalMovement, p1.c - verticalMovement}

			if trees[numOfRows*p3.r+p3.c] && trees[numOfRows*p4.r+p4.c] {
				numOfSquares++
			}
		}
	}

	fmt.Println(numOfSquares)
}

// The puzzle input seems to always be a square
func main() {

	fileBuf, err := os.ReadFile(FILENAME)
	if err != nil {
		log.Fatal(err)
	}

	partOne(fileBuf)
	partTwo(fileBuf)
}
