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
var chars []rune = []rune {'r', 'o', 'y', 'g', 'b', 'v'}

var nums map[rune]int = map[rune]int {}
func initNums() {
	for i, v := range chars {
		if i == 0 {
			nums[v] = 0
		} else {
			nums[v] = nums[chars[i-1]] + 1
		}
	}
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

func (s *state) addGroup(next rune) {
	i, exists := nums[next]
	if !exists {
		return
	}
	count := counts[i]

	if count <= 0 {
		return
	}
	s.next(next)

	if count <= 2 {
		return
	}
	s.dist += (count - 1) * 6

}

func getDataFromFile() ([]byte, error) {
	// return []byte("groovyyoyo"), nil
	d, err := os.ReadFile("data")
	if err != nil {
		return nil, err
	}
	return d, nil
}

func main() {
	initNums()

	data, err := getDataFromFile()
	if err != nil {
		panic("file not found or unreadable")
	}

	var state state = state{ curr: 'r', dist: 0 }
	for _, v := range data {
		// state.next(rune(v))
		i, exists := nums[rune(v)]
		if !exists {
			continue
		}
		counts[i] += 1
	}

	for i := 0; i < len(chars); i++ {
		rev_idx := len(chars) - i
		if i == 0 {
			rev_idx = 0
		}

		state.addGroup(chars[rev_idx])
	}

	fmt.Printf("Result: %v\n", state.dist)
}
