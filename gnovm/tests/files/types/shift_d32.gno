package main

import "fmt"

func main() {
	x := 11
	y := uint64(-(1.0 << x)) // 1.0 is implicitly converted to uint64
	println(y)
	fmt.Printf("%T\n", y)
}

// The shifted constant takes type uint64, so the result overflows.

// Error:
// runtime error: integer overflow
