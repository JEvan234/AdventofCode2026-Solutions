package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func main() {
	var input_string string
	read_input(&input_string)
	println(input_string)

	var Main_sequence string = "roygbv"

	var jumper int = 0

	var total_travelled int = 0

	for i := range input_string {
		if jumper == 5 {
			jumper = 0
		} else {
			jumper++
		}
		total_travelled++
		for input_string[i] != Main_sequence[jumper] {
			total_travelled++
			if jumper == 5 {
				jumper = 0
			} else {
				jumper++
			}
		}
	}

	fmt.Println("The total distance is: ", total_travelled)

	// now we rearrange the program to sort all the colors, then mathmatically add the final ansß

	var numRs int = 0
	var numOs int = 0
	var numYs int = 0
	var numGs int = 0
	var numBs int = 0
	var numVs int = 0
	for i := range input_string {
		for j := range Main_sequence {
			if Main_sequence[j] == input_string[i] {
				switch j {
				case 0:
					numRs++
				case 1:
					numOs++
				case 2:
					numYs++
				case 3:
					numGs++
				case 4:
					numBs++
				case 5:
					numVs++
				}
			}
		}
	}

	// algorithm to find max distance
	numOs--
	numYs--
	numGs--
	numBs--
	numVs--

	numRs *= 6
	numOs *= 6
	numYs *= 6
	numGs *= 6
	numBs *= 6
	numVs *= 6

	var final_ans int = numRs + numOs + numYs + numGs + numBs + numVs + 25

	println("Max total distance is: ", final_ans)

}

func read_input(input *string) {
	path := filepath.Join("/users/zane/Downloads/", "input_day2.txt") // "/user/"" for mac "/home/"" for linux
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
