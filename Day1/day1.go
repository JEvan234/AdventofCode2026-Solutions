package main

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

func main() {
	var day1_input []int = make([]int, 0) // create input array to iterate through
	read_input(&day1_input)               // pull all the data from the text file and get an array to play with

	// now sort the data, find the 3 most common, and multiply to return the answer
	bubble_sort(day1_input) // sort the data

	// now count through the data
	var common1 top3
	var common2 top3
	var common3 top3

	var current_count int = 0
	var current_num int

	for i := range len(day1_input) - 1 {
		current_num = day1_input[i]
		if current_num == day1_input[i+1] {
			current_count++
		} else {
			if current_count > common1.count {
				common3 = common2
				common2 = common1
				common1.number = current_num
				common1.count = current_count
			} else if current_count > common2.count {
				common3 = common2
				common2.number = current_num
				common2.count = current_count
			} else if current_count > common3.count {
				common3.number = current_num
				common3.count = current_count
			}
			current_count = 0
		}

	}

	var answer int = common1.number * common2.number * common3.number
	print("Most: ")
	println(answer)

	for i := range len(day1_input) - 1 {
		current_num = day1_input[i]
		if current_num == day1_input[i+1] {
			current_count++
		} else {
			if current_count < common1.count {
				common3 = common2
				common2 = common1
				common1.number = current_num
				common1.count = current_count
			} else if current_count < common2.count {
				common3 = common2
				common2.number = current_num
				common2.count = current_count
			} else if current_count < common3.count {
				common3.number = current_num
				common3.count = current_count
			}
			current_count = 0
		}

	}

	answer = common1.number * common2.number * common3.number
	print("Least: ")
	println(answer)
}

func read_input(input *[]int) {
	path := filepath.Join("/home/zane/Downloads/", "input_day1.txt")
	dat, err := os.ReadFile(path)
	check(err)
	//fmt.Print(string(dat))

	for _, value := range strings.Split(string(dat), "\n") {
		if value == "" {
			break
		}

		dat_int, err := strconv.Atoi(value)
		check(err)

		*input = append(*input, dat_int)

	}

	/*for i := range input {
		fmt.Printf("%v %T\n", input[i], input[i])
	}*/
}

func check(e error) {
	if e != nil {
		panic(e)
	}
}

func bubble_sort(a []int) {
	var buffer int
	i := 0
	// bubble sort algorithms
	for i < len(a)-1 {
		if a[i] > a[i+1] {
			buffer = a[i]
			a[i] = a[i+1]
			a[i+1] = buffer
			i = 0
		} else {
			i++
		}
	}

	// print the values

	/*
		for idx, value := range a {
			_ = idx
			println(value)
		}

	*/
}

type top3 struct {
	number int
	count  int
}
