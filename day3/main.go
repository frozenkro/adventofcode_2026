package main

import (
	"bufio"
	"fmt"
	"os"
)

var TEST [][]byte = [][]byte{
	[]byte("#.#.#"),
	[]byte("....."),
	[]byte("#.#.#"),
	[]byte("....."),
	[]byte("#.#.#"),
}

type state struct {
	data  [][]byte
	x     int
	y     int
	total int
}

func (s *state) addSquare(width int) {
	if s.data[s.y][s.x] == '#' && s.data[s.y+width][s.x] == '#' && s.data[s.y][s.x+width] == '#' && s.data[s.y+width][s.x+width] == '#' {
		s.total++
	}
}

func (s *state) addSquares() {
	// get the maximum width of a possible square from current x,y
	maxdist := len(s.data) - 1 - s.y
	xd := len(s.data[s.y]) - 1 - s.x
	if maxdist > xd {
		maxdist = xd
	}

	// Min width of square is 1
	for w := 1; w <= maxdist; w++ {
		s.addSquare(w)
	}
}

// returns true if at end of data that could be a top-right square
func (s *state) next() bool {
	// check if we are at the second to last col (x) in the row (y)
	if s.x == len(s.data[s.y])-2 {
		// if this is also the second to last row,
		// it is the end of the data that could be a top-right square
		if s.y == len(s.data)-2 {
			return true
		} else {
			s.x = 0
			s.y++
		}
	} else {
		// next column, same row
		s.x++
	}
	return false
}

func getData() ([][]byte, error) {
	// return TEST

	f, err := os.Open("data")
	defer f.Close()
	if err != nil {
		return nil, err
	}

	mtx := [][]byte{}
	s := bufio.NewScanner(f)
	for s.Scan() {
		mtx = append(mtx, []byte(s.Text()))
	}

	return mtx, nil
}

func main() {
	var err error
	state := state{}

	state.data, err = getData()
	if err != nil {
		panic("Failed to open file")
	}

	// loop through data and find all squares
	// always use "current" x and y as the top-left square,
	// should never see duplicates this way.
	for {
		state.addSquares()
		if state.next() {
			break
		}
	}

	fmt.Printf("Total squares: %v\n", state.total)
}
