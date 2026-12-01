package main

import (
	"bytes"
	"fmt"
	"log"
	"math"
	"os"
	"strconv"
)

const (
	FILENAME       = "input.txt"
	MAX_UNIQUE_IDS = 1000
)

func partOne(fileBuf []byte) {

	runningCount := [MAX_UNIQUE_IDS]int{}
	mostCommon := [3]int{}
	mostCommonCount := [3]int{}

	for line := range bytes.Lines(fileBuf) {
		id, err := strconv.Atoi(string(line[:len(line)-1]))
		if err != nil {
			log.Fatal(err)
		}
		runningCount[id]++
		switch id {
		case mostCommon[0]:
			mostCommonCount[0] = runningCount[id]
		case mostCommon[1]:
			mostCommonCount[1] = runningCount[id]
			if mostCommonCount[1] > mostCommonCount[0] {
				mostCommonCount[1], mostCommonCount[0] = mostCommonCount[0], mostCommonCount[1]
				mostCommon[1], mostCommon[0] = mostCommon[0], mostCommon[1]
			}
		default:
			if runningCount[id] > mostCommonCount[2] {
				mostCommonCount[2] = runningCount[id]
				mostCommon[2] = id

				if mostCommonCount[2] > mostCommonCount[1] {
					mostCommonCount[2], mostCommonCount[1] = mostCommonCount[1], mostCommonCount[2]
					mostCommon[2], mostCommon[1] = mostCommon[1], mostCommon[2]
				}
				if mostCommonCount[1] > mostCommonCount[0] {
					mostCommonCount[1], mostCommonCount[0] = mostCommonCount[0], mostCommonCount[1]
					mostCommon[1], mostCommon[0] = mostCommon[0], mostCommon[1]
				}
			}
		}
	}

	// multiply top 3
	fmt.Println(mostCommon[0] * mostCommon[1] * mostCommon[2])
}

func partTwo(fileBuf []byte) {
	runningCount := [MAX_UNIQUE_IDS]int{}

	for line := range bytes.Lines(fileBuf) {
		id, err := strconv.Atoi(string(line[:len(line)-1]))
		if err != nil {
			log.Fatal(err)
		}
		runningCount[id]++
	}

	leastCommon := [3]int{}
	leastCommonCount := [3]int{math.MaxInt, math.MaxInt, math.MaxInt}
	for id, count := range runningCount {
		if count == 0 {
			continue
		}
		if count < leastCommonCount[2] {
			leastCommonCount[2] = count
			leastCommon[2] = id

			if leastCommonCount[2] < leastCommonCount[1] {
				leastCommonCount[2], leastCommonCount[1] = leastCommonCount[1], leastCommonCount[2]
				leastCommon[2], leastCommon[1] = leastCommon[1], leastCommon[2]
			}
			if leastCommonCount[1] < leastCommonCount[0] {
				leastCommonCount[1], leastCommonCount[0] = leastCommonCount[0], leastCommonCount[1]
				leastCommon[1], leastCommon[0] = leastCommon[0], leastCommon[1]
			}
		}
	}
	fmt.Println(leastCommon[0] * leastCommon[1] * leastCommon[2])
}
func main() {
	// read fileBuf into int array
	fileBuf, err := os.ReadFile(FILENAME)
	if err != nil {
		log.Fatal(err)
	}
	partOne(fileBuf)
	partTwo(fileBuf)
}
