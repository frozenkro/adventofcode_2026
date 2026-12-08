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
	xmax  int
	ymax  int
	total int
}

// part 1 solution
// func (s *state) addSquare(width int) {
// 	if s.data[s.y][s.x] == '#' && s.data[s.y+width][s.x] == '#' && s.data[s.y][s.x+width] == '#' && s.data[s.y+width][s.x+width] == '#' {
// 		s.total++
// 	}
// }

func (s *state) isValidCoord(x, y int) bool {
	return x <= s.xmax && x >= 0 && y <= s.ymax && y >= 0 && s.data[y][x] == '#'
}

// xd: the x distance from origin to next clockwise corner
// yd: the y distance from origin to next clockwise corner
// these are both positive, what we are doing is identifying the top-left positive slope of our square
func (s *state) addRotatedSquare(xd int, yd int) {
	// just gonna flatten all the potential coords here so its easier to think through
	x1 := s.x
	y1 := s.y
	x2 := x1 + xd
	y2 := y1 - yd
	x3 := x2 + yd
	y3 := y2 + xd
	x4 := x3 - xd
	y4 := y3 + yd

	if s.isValidCoord(x1, y1) && s.isValidCoord(x2, y2) && s.isValidCoord(x3, y3) && s.isValidCoord(x4, y4) {
		s.total++
	}
}

// for part 2, width is now xd, just the x axis distance between origin corner and next clockwise corner
func (s *state) addRotatedSquares(xd int) {
	// for all y distances horizontal (0) and up, 
	// until we hit the top of the grid
	for yd := 0; yd <= s.y; yd++ {
		s.addRotatedSquare(xd, yd)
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
		// s.addSquare(w) // part 1
		s.addRotatedSquares(w)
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
	// return TEST, nil

	f, err := os.Open("data")
	if err != nil {
		return nil, err
	}
	defer f.Close()

	mtx := [][]byte{}
	s := bufio.NewScanner(f)
	err = s.Err()
	if err != nil {
		return nil, err
	}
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
	state.ymax = len(state.data) - 1
	state.xmax = len(state.data[0]) - 1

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
