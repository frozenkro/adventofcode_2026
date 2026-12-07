package main

import "fmt"

const TEST = "roygbv"
const TEST_ANS = 30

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

func (s *state) next(next rune) {
	var nidx = nums[next]
	if nidx <= nums[s.curr] {
		nidx += NUM_CHARS
	}
	
	fmt.Printf("current: %v, adding: %v\n", s.dist, nidx-nums[s.curr])
	s.dist += nidx - nums[s.curr]
	s.curr = next
}

func main() {
	var state state = state{ curr: 'r', dist: 0 }
	for _, v := range []rune(TEST) {
		state.next(v)
	}

	fmt.Printf("Result: %v\n", state.dist)
}
