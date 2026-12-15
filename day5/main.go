package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type state struct {
	val int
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

func (s *state) append(input int) {
	s.val = s.val * 10 + input
}

func (s *state) mult(input int) {
	s.val *= input
}

func (s *state) divide(input int) {
	s.val /= input
}

func (s *state) replace(old int, new int) {
	so := strconv.Itoa(old)
	sn := strconv.Itoa(new)
	sv := strconv.Itoa(s.val)
	
	res := strings.ReplaceAll(sv, so, sn)
	sres, err := strconv.Atoi(res)
	if err != nil {
		panic(0)
	}

	s.val = sres
}

func (s *state) octal() {
	run := 0
	s.octal_recurse(s.val, &run)
	s.val = run
}

func (s *state) octal_recurse(prev_quot int, running *int) {
	quot := prev_quot / 8
	if quot != 0 {
		s.octal_recurse(quot, running)
	}
	*running *= 10
	*running += prev_quot % 8
}

func (s *state) backspace() {
	s.val /= 10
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
	for i, v := range []rune(seq) {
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

func (s *state) execute(cmds []button) {
	for _, b := range cmds {
		switch b.kind {
		case APP:
			s.append(b.val)
		case MLT:
			s.mult(b.val)
		case DIV:
			s.divide(b.val)
		case RPL:
			s.replace(b.val, b.val2)
		case OCT:
			s.octal()
		case BSP:
			s.backspace()
		}
	}
}

func appendSequences(first button, all []button, seqs *[][]button) {
	*seqs = append(*seqs, []button{first})

	for _, b := range all {
		*seqs = append(*seqs, []button{first, b})

		// O(n^3) hell yeah borther
		for _, b2 := range all {
			*seqs = append(*seqs, []button{first, b, b2})
		}
	}
}

func getAllSequences(buttons []button) [][]button {
	result := [][]button{}
	// can only start with append or replace,
	// others just always keep the initial 0
	for _, b := range buttons {
		if b.kind == APP || b.kind == RPL {
			appendSequences(b, buttons, &result)
		}
	}

	return result
}

func main() {
	d := getData()
	btns := []button{}
	for _, t := range d {
		btns = append(btns, initBtn(t))
	}
	fmt.Printf("data: %v\n", d)

	sqs := getAllSequences(btns)

	results := []int{}
	for _, v := range sqs {
		s := state{}
		s.execute(v)
		
		dupe := false
		for _, r := range results {
			if r == s.val {
				dupe = true
				break
			}
		}
		if !dupe {
			results = append(results, s.val)
		}

	}

	fmt.Printf("Results: %v\n", results)
	total := 0
	for _, r := range results {
		total += r
	}
	fmt.Printf("Sum: %v\n", total)
}
