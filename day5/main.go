package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type state struct {
	results map[int]bool
	buttons []button
	total int
}

type treenode struct {
	val int
	nodes []*treenode
}

type buttonType int
const (
	APP buttonType = iota
	MLT 
	DIV
	RPL
	OCT
	BSP
)

type button struct {
	val  int
	val2 int
	kind buttonType
}

func appendv(val, input int) int {
	return val * 10 + input
}

func mult(val, input int) int {
	return val * input
}

func divide(val, input int) int {
	return val / input
}

func replace(val, old, new int) int {
	so := strconv.Itoa(old)
	sn := strconv.Itoa(new)
	sv := strconv.Itoa(val)
	
	res := strings.ReplaceAll(sv, so, sn)
	sres, err := strconv.Atoi(res)
	if err != nil {
		fmt.Printf("idfk res: %v, sres: %v", res, sres)
		panic(0)
	}

	return sres
}

func octal(val int) int {
	run := 0
	octal_recurse(val, &run)
	return run
}

func octal_recurse(prev_quot int, running *int) {
	quot := prev_quot / 8
	if quot != 0 {
		octal_recurse(quot, running)
	}
	*running *= 10
	*running += prev_quot % 8
}

func backspace(val int) int {
	return val / 10
}

// Extremely fragile but we know the inputs are good
func initBtn(input string) button {
	b := button{}

	// Assume all are valid
	seq := input[1:len(input)-1]
	if []rune(seq)[0] == '*' {
		b.kind = MLT

		b.val, _ = strconv.Atoi(seq[1:])
		return b
	} 

	if []rune(seq)[0] == '/' {
		b.kind = DIV
		b.val, _ = strconv.Atoi(seq[1:])
		return b
	} 

	if seq == "oct" {
		b.kind = OCT
		return b
	} 

	if seq == "bksp" {
		b.kind = BSP
		return b
	} 

	for i, v := range seq {
		if v == '>' && seq[i-1] == '-' {
			b.kind = RPL
			b.val, _ = strconv.Atoi(seq[:i-1])
			b.val2, _ = strconv.Atoi(seq[i+1:])
			// making a lot of safety assumptions here

			return b
		}
	}

	b.kind = APP
	b.val, _ = strconv.Atoi(seq)
	return b
}

func getData() []string {
	// return []string {"[9]", "[*9]", "[1->9]"}

	f, _ := os.Open("input")
	defer f.Close()

	s := bufio.NewScanner(f)
	s.Split(bufio.ScanWords)
	if err := s.Err(); err != nil {
		panic("omg im freaking out rn")
	}

	res := []string{}
	for s.Scan() {
		res = append(res, s.Text())
	}

	return res
}

func (n *treenode) execute(cmd button) int {
		switch cmd.kind {
		case APP:
			return appendv(n.val, cmd.val)
		case MLT:
			return mult(n.val, cmd.val)
		case DIV:
			return divide(n.val, cmd.val)
		case RPL:
			return replace(n.val, cmd.val, cmd.val2)
		case OCT:
			return octal(n.val)
		case BSP:
			return backspace(n.val)
		}
		return 0
}

func (s *state) search(n *treenode) {
	addedResult := false
	
	for _, btn := range s.buttons {
		result := n.execute(btn) 

		if s.addResult(result) {
			addedResult = true
			newNode := treenode{val: result}
			n.nodes = append(n.nodes, &newNode)
		}
	}
	if !addedResult {
		return
	}

	for _, node := range n.nodes {
		s.search(node)
	}
	return
}

// returns true if value was new and adds to results/total
func (s *state) addResult(val int) bool {
	if val <= 9999 && !s.results[val] {
		s.results[val] = true
		s.total += val
		return true
	}
	return false
}

func main() {
	d := getData()
	btns := []button{}
	for _, t := range d {
		btns = append(btns, initBtn(t))
	}

	root := treenode{}
	m := map[int]bool{}
	s := state{
		buttons: btns,
		results: m,
	}
	s.search(&root) 

	fmt.Printf("Total: %v\n", s.total)
}
