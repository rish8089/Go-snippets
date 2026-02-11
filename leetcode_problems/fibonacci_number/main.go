package main

import (
	"fmt"
)

func fib(n int) int {
	if n <= 1 {
		return n
	}
	a, b, c := 0, 1, 0
	for i := 2; i <= n; i++ {
		c = a + b
		a = b
		b = c
	}
	return c
}

func main() {
	var inputs []int = []int{2, 3, 4}
	var outputs []int = []int{1, 2, 3}
	for idx := range inputs {
		if outputs[idx] == fib(inputs[idx]) {
			fmt.Println("Passed")
		} else {
			fmt.Println("Failed")
			fmt.Println("Input ", inputs[idx])
		}
	}
}
