package main

func main() {
	var balance uint64 = 5
	balance -= 10
	println(balance)
}

// Error:
// runtime error: integer overflow
