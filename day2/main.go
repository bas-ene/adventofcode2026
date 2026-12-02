package main

import (
	"fmt"
	"log"
	"os"
)

const (
	FILENAME = "input.txt"
)

func partOne(fileBuf []byte) {
	pos_prev := 1
	pos_cur := 1
	distance := 0
	for _, cur := range fileBuf {
		switch cur {
		case 'r':
			pos_cur = 1
		case 'o':
			pos_cur = 2
		case 'y':
			pos_cur = 3
		case 'g':
			pos_cur = 4
		case 'b':
			pos_cur = 5
		case 'v':
			pos_cur = 6
		default:
			continue
		}
		if pos_cur <= pos_prev {
			distance += 6 + pos_cur - pos_prev
		} else {
			distance += pos_cur - pos_prev
		}
		//fmt.Println(distance)
		pos_prev = pos_cur
	}
	fmt.Println(distance)
}

func partTwo(fileBuf []byte) {
	counters := [6]int{}

	for _, cur := range fileBuf {
		switch cur {
		case 'r':
			counters[0]++
		case 'o':
			counters[1]++
		case 'y':
			counters[2]++
		case 'g':
			counters[3]++
		case 'b':
			counters[4]++
		case 'v':
			counters[5]++
		default:
			continue
		}
	}
	distance := 6 * (counters[0])
	for i := 1; i < 6; i++ {
		if counters[i] == 0 {
			distance -= 1
		} else {
			distance += 5 + (counters[i]-1)*6
		}
	}
	fmt.Println(distance)
}
func main() {
	fileBuf, err := os.ReadFile(FILENAME)
	if err != nil {
		log.Fatal(err)
	}

	partOne(fileBuf)
	partTwo(fileBuf)
}
