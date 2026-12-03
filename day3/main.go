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

	positions := make(map[pair]bool, 0)
	gridSideLength := 0
	for line := range bytes.Lines(fileBuf) {
		line = bytes.TrimSpace(line)
		if len(line) == 0 {
			continue
		}
		for j, b := range line {
			switch b {
			case '.':
			case '#':
				// treeMap[i][j] = true
				positions[pair{gridSideLength, j}] = true
			default:
				continue
			}
		}
		gridSideLength++
	}

	for point := range positions {
		for sideLength := 1; sideLength < gridSideLength-point.r && sideLength < gridSideLength-point.c; sideLength++ {
			// there needs to be a tree at the right, under, and bottom right to be a square
			if positions[pair{point.r + sideLength, point.c}] && positions[pair{point.r, point.c + sideLength}] && positions[pair{point.r + sideLength, point.c + sideLength}] {
				numOfSquares++
			}
		}
	}
	fmt.Println(numOfSquares)
}

// Part two adds the possibility of rotated squares. We don't need to check rotations >= 90°, as it would return to be a normal square.
func partTwo(fileBuf []byte) {
	numOfSquares := 0

	positions := make(map[pair]bool, 0)
	gridSideLength := 0
	for line := range bytes.Lines(fileBuf) {
		line = bytes.TrimSpace(line)
		if len(line) == 0 {
			continue
		}
		for j, b := range line {
			switch b {
			case '.':
			case '#':
				positions[pair{gridSideLength, j}] = true
			default:
				continue
			}
		}
		gridSideLength++
	}

	for point := range positions {
		// we need to check, for any potential square that is rotated
		// the number of check i believe can be reduced by a lot
		for sideLength := 1; sideLength < gridSideLength; sideLength++ {
			for rotation := 0; rotation < sideLength; rotation++ {
				horizontalDistance := sideLength - rotation
				verticalDistance := rotation
				p2 := pair{point.r + verticalDistance, point.c + horizontalDistance}
				p3 := pair{p2.r + horizontalDistance, p2.c - verticalDistance}
				p4 := pair{point.r + horizontalDistance, point.c - verticalDistance}
				if positions[p2] && positions[p3] && positions[p4] {
					numOfSquares++
				}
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
