package main

import (
	"os"
	"path/filepath"
)

func main() {
	var input_string string
	read_input(&input_string)
	println(input_string)

	Main_sequence := [6]string{"r", "o", "y", "g", "b", "v"}

	var jumper int = 0

	for i := range input_string {
		if input_string[i] != Main_sequence[jumper] {

		}
	}
}

func read_input(input *string) {
	path := filepath.Join("/home/zane/Downloads/", "input_day2.txt")
	dat, err := os.ReadFile(path)
	check(err)
	//fmt.Print(string(dat))

	*input = string(dat)

	/*for i := range input {
		fmt.Printf("%v %T\n", input[i], input[i])
	}*/
}

func check(e error) {
	if e != nil {
		panic(e)
	}
}
