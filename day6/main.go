package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type node struct {
	id     int
	conns  []int
	mapped bool
}

type state struct {
	nodes map[int]*node
	grid  [][]*node
	x, y  int
}

func getData() []string {
	// return []string{
	// 	"7-8",
	// 	"6-9,8",
	// 	"1-4,6",
	// 	"5-7,6,2",
	// 	"9-2,4",
	// 	"3-1",
	// 	"8-3",
	// }

	f, err := os.Open("input")
	if err != nil {
		panic("file read err")
	}
	defer f.Close()
	
	s := bufio.NewScanner(f)
	err = s.Err()
	if err != nil {
		panic(err.Error())
	}

	res := []string{}
	for s.Scan() {
		res = append(res, s.Text())
	}

	return res
}

func (n *node) addConn(id int) {
	for _, v := range n.conns {
		if id == v {
			return
		}
	}
	n.conns = append(n.conns, id)
}

func (s *state) addConnPair(n1, n2 int) {
	if s.nodes[n1] == nil {
		s.nodes[n1] = &node{id: n1}
	}
	if s.nodes[n2] == nil {
		s.nodes[n2] = &node{id: n2}
	}

	s.nodes[n1].addConn(n2)
	s.nodes[n2].addConn(n1)
}

func (s *state) buildMap(inputs []string) {
	for _, input := range inputs {
		spl := strings.Split(input, "-")
		id, err := strconv.Atoi(spl[0])
		if err != nil {
			panic("bad str to int cast\n")
		}
		conns := strings.Split(spl[1], ",")

		for _, conn := range conns {
			cint, err := strconv.Atoi(conn)
			if err != nil {
				panic("bad str to int cast 2\n")
			}
			s.addConnPair(id, cint)
		}
	}
}

func (s *state) findCorner() (int, error) {
	for key, val := range s.nodes {
		if len(val.conns) == 2 {
			return key, nil
		}
	}
	return 0, fmt.Errorf("Corner not found")
}

// returns true if next node is a corner
func (s *state) mapNextEdge(vertical bool) (bool, error) {
	current := s.grid[s.y][s.x]
	for _, conn := range current.conns {
		cNode := s.nodes[conn]
		if !cNode.mapped && len(cNode.conns) <= 3 {
			if vertical {
				s.grid = append(s.grid, []*node{cNode})
				s.y++
				s.x = 0
				cNode.mapped = true
			} else {
				s.grid[s.y] = append(s.grid[s.y], cNode)
				s.x++
				cNode.mapped = true
			}
			return len(cNode.conns) == 2, nil
		}
	}
	return false, fmt.Errorf("No next edge or corner found\n")
}

func (s *state) mapNextInner(isAtEnd bool) error {
	current := s.grid[s.y][s.x]
	for _, c1 := range current.conns {
		cNode := s.nodes[c1]
		if cNode.mapped {
			continue
		}

		if isAtEnd {
			if len(cNode.conns) == 2 {
				s.grid[s.y] = append(s.grid[s.y], cNode)
				s.x++
				cNode.mapped = true
				return nil
			} else {
				continue
			}
		}

		// will fail if isAtEnd
		diagnode := s.grid[s.y-1][s.x+1]
		for _, c2 := range diagnode.conns {
			if c1 == c2 && !s.nodes[c2].mapped {
				s.grid[s.y] = append(s.grid[s.y], cNode)
				cNode.mapped = true
				s.x++
				return nil
			}
		}
	}
	return fmt.Errorf("No next node found\n")
}

func main() {
	d := getData()

	s := state{
		nodes: map[int]*node{},
		grid:  [][]*node{},
		x:     0,
		y:     0,
	}
	// build the grid nodes in a map of id to node
	s.buildMap(d)

	// find a corner (2 conns)
	corner, err := s.findCorner()
	if err != nil {
		panic(err.Error())
	}

	// add to [][]int at 0,0
	s.grid = append(s.grid, []*node{s.nodes[corner]})

	// find an edge from there (3 conns), add as 0,1
	// next edge and so on until corner
	for {
		end, err := s.mapNextEdge(false)
		if err != nil {
			panic(err.Error())
		}
		if end {
			break
		}
	}

	// record middle x coord
	midx := s.x/2 // don't add 1 here
	s.x = 0

	// then find other edge until corner
	for {
		end, err := s.mapNextEdge(true)
		if err != nil {
			panic(err.Error())
		}
		if end {
			break
		}
	}

	// record middle y coord
	midy := s.y/2
	s.y = 1 // set to 1 to start recording row 1 next

	width := len(s.grid[0])
	for iy := 0; iy < midy-1; iy++ {

		// fill out each row, using prev mapped diagonal nodes to find common links as you cross the row
		s.x = 0
		for ix := 1; ix < width-1; ix++ {

			err = s.mapNextInner(false)
			if err != nil {
				panic(err.Error())
			}
		}
		err = s.mapNextInner(true)
		if err != nil {
			panic(err.Error())
		}
	}
	for ix := 0; ix < midx; ix++ {
		err = s.mapNextInner(false)
		if err != nil {
			panic(err.Error())
		}
	}

	// once you hit the middle coordinate, you have the result
	fmt.Printf("Result: %v\n", s.grid[s.y][s.x])
}
