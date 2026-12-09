package main

import (
	"bufio"
	"fmt"
	"os"
)

// const TEST = "??b?????"
const TEST = "o??v???y"


// returns true if repeating from barcode[0] to barcode[i] 
// honors the pattern for the rest of the string
func checkPat(barcode string, i int) bool {
	
	// go substring appears to be an exclusive upper bound 
	// that also supports counting "one too high" to grab the whole string
	pat := []rune(barcode[0:i]) // [0:1] will get you the first digit
	bcChrs := []rune(barcode)

	patPtr := 0
	bcPtr := i
	for {
		if len(barcode) == bcPtr {
			break
		}

		if pat[patPtr] == '?' {
			pat[patPtr] = bcChrs[bcPtr]
		} else if pat[patPtr] != bcChrs[bcPtr] && bcChrs[bcPtr] != '?' {
			return false
		}

		bcPtr++
		patPtr = (patPtr + 1) % i
	}

	return true
}

func findShortestPat(barcode string) (int, error) {
	for i := 1; i <= len(barcode); i++ {
		if checkPat(barcode, i) {
			return i, nil
		}
	}

	return 0, fmt.Errorf("Pattern not found for string %v", barcode)
}

func getInput() ([]string, error) {
	f, err := os.Open("input")
	if err != nil {
		return nil, err
	}
	defer f.Close()

	sc := bufio.NewScanner(f)
	err = sc.Err()
	if err != nil {
		return nil, err
	}

	mtx := []string{}
	for sc.Scan() {
		mtx = append(mtx, sc.Text())
	}
	return mtx, nil
}

func flatten(data []string) string {
	res := ""
	for _, v := range data {
		res = res + v
	}
	return res
}

func main() {

	data, err := getInput()
	if err != nil {
		panic(fmt.Sprintf("Error reading file: %v", err.Error()) )
	}

	total := 0

	// part 2
	if len(os.Args) > 1 && os.Args[1] == "2" {
		flat := flatten(data)
		res, err := findShortestPat(flat)
		if err != nil {
			panic(fmt.Sprintf("Parsing error: %v", err.Error()) )
		}
		total += res
	} else {
		for _, v := range data {
			res, err := findShortestPat(v)
			if err != nil {
				panic(fmt.Sprintf("Parsing error: %v", err.Error()) )
			}
			total += res
		}
	}

	fmt.Printf("Result: %v\n", total)
}

