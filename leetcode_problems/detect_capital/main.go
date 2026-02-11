package main

import (
	"fmt"
)

func detectCapitalUse(word string) bool {
	capital := 0
	for i := 0; i < len(word); i++ {
		if isCapital(word[i]) {
			capital++
		}
	}
	return capital == len(word) || capital == 0 || (capital == 1 && isCapital(word[0]))
}

func isCapital(c byte) bool {
	return c >= 65 && c <= 90
}

func main() {
	var inputs []string = []string{"USA", "FlaG"}
	var outputs []bool = []bool{true, false}
	for idx := range inputs {
		if outputs[idx] == detectCapitalUse(inputs[idx]) {
			fmt.Println("Passed")
		} else {
			fmt.Println("Failed")
			fmt.Println("Input ", inputs[idx])
		}
	}
}
