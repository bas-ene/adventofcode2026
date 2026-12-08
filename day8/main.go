package main

import (
	"bytes"
	"fmt"
	"log"
	"math"
	"os"
	"strconv"
	"strings"
)

const (
	FILENAME = "input.txt"
)

func partOne(fileBuf []byte) {
	lines := bytes.Split(fileBuf, []byte{'\n'})
	seed := string(bytes.Fields(lines[0])[1])
	start, _ := strconv.Atoi(string(bytes.Fields(lines[1])[2]))
	length, _ := strconv.Atoi(string(bytes.Fields(lines[2])[2]))

	var sb strings.Builder
	sb.WriteString(seed)
	for i := 0; sb.Len() < start+length; i++ {
		s := sb.String()
		for j := 2 * i; j >= i; j-- {
			sb.WriteByte(s[j])
		}
	}
	fmt.Println(sb.String()[start-1 : start-1+length])
}

// obv it does not fit in ram (at least mine, idk if you're Ram Altman)
func partTwo(fileBuf []byte) {
	lines := bytes.Split(fileBuf, []byte{'\n'})
	seed := string(bytes.Fields(lines[0])[1])
	startIdx, _ := strconv.Atoi(string(bytes.Fields(lines[1])[2]))
	startIdx += 100000000000000 - 1
	length, _ := strconv.Atoi(string(bytes.Fields(lines[2])[2]))

	L0 := len(seed)
	var sb strings.Builder
	for i := startIdx; i < startIdx+length; i++ {
		p := i
		for p >= L0 {
			d := p - L0
			// find the step at which we added the d-th char
			n := int(math.Sqrt(float64(2*d)+0.25) + 0.5)
			for (n-1)*n/2 > d {
				n--
			}
			for n*(n+1)/2 <= d {
				n++
			}

			// See which position was the char copied from
			prevLen := L0 + (n-1)*n/2
			offset := p - prevLen
			p = 2*n - 2 - offset
		}
		sb.WriteByte(seed[p])
	}
	fmt.Println(sb.String())
}

func main() {
	fileBuf, err := os.ReadFile(FILENAME)
	if err != nil {
		log.Fatal(err)
	}
	partOne(fileBuf)
	partTwo(fileBuf)
}
