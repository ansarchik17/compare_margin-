package main

import (
	"fmt"
	"math"
)

func CloseCompare(a, b, margin float64) int {
	if margin >= math.Abs(a-b) {
		return 0
	}
	if a < b {
		return -1
	}
	return 1
}

func main() {
	fmt.Println(CloseCompare(4, 5, 0))
	fmt.Println(CloseCompare(5, 5, 0))
	fmt.Println(CloseCompare(6, 5, 0))
	fmt.Println(CloseCompare(5, 5, 1))
	fmt.Println(CloseCompare(7, 5, 1))
	fmt.Println(CloseCompare(4, 5, 1))
}
