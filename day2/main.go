package main

import (
	"fmt"
	"os"
)

type state struct {
	dist int
	curr rune
}

const NUM_CHARS = 6
var nums map[rune]int = map[rune]int {
	'r': 0,
	'o': 1,
	'y': 2,
	'g': 3,
	'b': 4,
	'v': 5,
}

var counts [6]int

func (s *state) next(next rune) {
	var nidx, ex = nums[next]
	if !ex {
		// skip invalid inputs for now, ex newline from read file
		return
	}

	if nidx <= nums[s.curr] {
		nidx += NUM_CHARS
	}
	
	s.dist += nidx - nums[s.curr]
	s.curr = next
}

func getDataFromFile() ([]byte, error) {
	d, err := os.ReadFile("data")
	if err != nil {
		return nil, err
	}
	return d, nil
}

func main() {

	data, err := getDataFromFile()
	if err != nil {
		panic("file not found or unreadable")
	}

	var state state = state{ curr: 'r', dist: 0 }
	for _, v := range data {
		state.next(rune(v))
	}

	fmt.Printf("Result: %v\n", state.dist)
}
