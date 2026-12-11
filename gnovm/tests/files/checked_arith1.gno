package main

import "math/wrap"

type Counter wrap.Uint8 // a new type: checked, not wrapping

func main() {
	var w wrap.Uint8 = 255
	w++
	println(uint8(w))
	var c Counter = 255
	c++
	println(c)
}

// Output:
// 0

// Error:
// runtime error: integer overflow
