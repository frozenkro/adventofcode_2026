package main

import (
	"fmt"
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
	val int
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

func main() {
}
