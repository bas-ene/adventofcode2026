package main

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
)

const (
	FILENAME = "input.txt"
)

type pair struct {
	x, y int
}

func getPoint(point string, knownPoints map[string]pair, unknownPoints map[string]string) pair {
	if _, ok := knownPoints[point]; ok {
		return knownPoints[point]
	}
	direction := unknownPoints[point]
	fields := strings.Fields(direction)
	if strings.Contains(direction, "is between") {
		name1 := fields[3]
		name2 := fields[5]
		p1 := getPoint(name1, knownPoints, unknownPoints)
		p2 := getPoint(name2, knownPoints, unknownPoints)
		knownPoints[point] = pair{(p1.x + p2.x) / 2, (p1.y + p2.y) / 2}
	} else {
		diffX, _ := strconv.Atoi(strings.Split(fields[2], ",")[0])
		diffY, _ := strconv.Atoi(strings.Split(fields[2], ",")[1])
		relativeTo := getPoint(fields[4], knownPoints, unknownPoints)
		knownPoints[point] = pair{relativeTo.x + diffX, relativeTo.y + diffY}
	}
	return knownPoints[point]
}

// good but doesn't handle duplicate LHS and if it the RHS never appears in a LHS it obvs doesn't work
func partOne(fileBuf []byte) {
	knownPoints := make(map[string]pair, 0)
	unknownPoints := make(map[string]string, 0)
	// basically, find what shovel depends on, and calc that and so on
	for line := range strings.Lines(string(fileBuf)) {
		fields := strings.Fields(line)
		point := fields[0]

		if strings.Contains(line, "is at") {
			x, _ := strconv.Atoi(strings.Split(fields[3], ",")[0])
			y, _ := strconv.Atoi(strings.Split(fields[3], ",")[1])
			knownPoints[point] = pair{x, y}
		} else {
			unknownPoints[point] = line
		}
	}

	shovel := getPoint("SHOVEL", knownPoints, unknownPoints)
	fmt.Println(shovel)
}

func main() {
	fileBuf, err := os.ReadFile(FILENAME)
	if err != nil {
		log.Fatal(err)
	}
	partOne(fileBuf)
	// partTwo(fileBuf)
}
