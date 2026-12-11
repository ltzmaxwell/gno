package main

func main() {
	x := 11
	var y uint64
	y = -(1 + 1<<x)
	println(y)
}

// The shifted constant takes type uint64, so the result overflows.

// Error:
// runtime error: integer overflow
