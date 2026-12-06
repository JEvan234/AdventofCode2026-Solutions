package main

import (
	"os"
	"path/filepath"
	"strings"
)

func main() {
	var input_string string
	read_input(&input_string)
	println(input_string)
}

func read_input(input *string) {
	path := filepath.Join("/users/zane/Downloads/", "input_day3.txt") // "/user/"" for mac "/home/"" for linux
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
