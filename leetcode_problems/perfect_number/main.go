package main

import (
	"fmt"
)

func checkPerfectNumber(num int) bool {
	s := 0
	for i := 1; i*i <= num; i += 1 {
		if num%i == 0 {
			a, b := i, num/i
			if a != num {
				s += a
			}
			if b != num && a != b {
				s += b
			}
			if s > num {
				return false
			}
		}
	}
	return s == num
}

func main() {
	var inputs []int = []int{28, 7}
	var outputs []bool = []bool{true, false}
	for i := range inputs {
		if outputs[i] == checkPerfectNumber(inputs[i]) {
			fmt.Println("Passed")
		} else {
			fmt.Println("Failed")
			fmt.Println("Input ", inputs[i])
		}
	}
}
