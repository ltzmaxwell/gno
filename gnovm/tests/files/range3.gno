package main

import (
	"fmt"
	"math/wrap"
)

func main() {
	m := map[wrap.Int]bool{1: true, 3: true, 5: true} // k*2 reaches 0 by wrapping
	for k := range m {
		m[k*2] = true
	}
	fmt.Println("ok")
}

// Output:
// ok
