package main

import (
	"os"
	"path/filepath"
	"strings"
)

func main() {
	var input_string string
	read_input(&input_string)
	//println(input_string)

	// tree test
	var treenum int = 0

	var currentx = 0
	var currenty = 0

	var allXcords []int = make([]int, 0)
	var allYcords []int = make([]int, 0)

	for i := range input_string {
		currentx++
		switch input_string[i] {
		case '\n':
			currenty++
			currentx = 0
			treenum++
		case '#':
			allXcords = append(allXcords, currentx)
			allYcords = append(allYcords, currenty)
		}
	}

	// try to make a tree struct and search through trees that way? should be 300 for my solution
}

func read_input(input *string) {
	path := filepath.Join("/users/zane/Downloads/", "input_day3.txt") // "/users/"" for mac "/home/"" for linux
	dat, err := os.ReadFile(path)
	check(err)
	//fmt.Print(string(dat))

	*input = string(dat)

	*input = strings.TrimSpace(string(dat)) // trim that freaking newline

	/*for i := range input {
		fmt.Printf("%v %T\n", input[i], input[i])
	}*/
}

func check(e error) {
	if e != nil {
		panic(e)
	}
}
