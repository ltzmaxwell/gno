package main

func main() {
	x := 64
	y := uint64(1<<x - 1)
	println(y)
}

// The shifted constant takes type uint64, so the result overflows.

// Error:
// runtime error: integer overflow
