package main

func try(name string, f func()) {
	defer func() { println(name, recover()) }()
	f()
}

func main() {
	try("int8 add", func() { var a int8 = 127; a = a + 1 })
	try("int8 sub", func() { var a int8 = -128; a -= 1 })
	try("int16 mul", func() { var a int16 = 256; a *= 128 })
	try("int32 inc", func() { var a int32 = 2147483647; a++ })
	try("int64 dec", func() { var a int64 = -9223372036854775808; a-- })
	try("int mul", func() { var a int = 3037000500; _ = a * a })
	try("int mul ok", func() { var a int = -3037000499; _ = a * a })
	try("int neg", func() { var a int = -9223372036854775808; _ = -a })
	try("int quo", func() { var a, b int = -9223372036854775808, -1; _ = a / b })
	try("int rem", func() { var a, b int = -9223372036854775808, -1; _ = a % b })
	try("uint8 add", func() { var a uint8 = 200; a += 56 })
	try("uint8 add ok", func() { var a uint8 = 200; a += 55 })
	try("uint32 mul", func() { var a uint32 = 65536; _ = a * a })
	try("uint64 sub", func() { var a uint64 = 0; _ = a - 1 })
	try("uint64 mul", func() { var a uint64 = 4294967296; _ = a * a })
	try("uint neg", func() { var a uint = 1; _ = -a })
	try("uint neg zero", func() { var a uint = 0; _ = -a })
	try("byte inc", func() { b := []byte{255}; b[0]++ })
	try("shift", func() { var a uint8 = 255; _ = a << 1 })
}

// Output:
// int8 add runtime error: integer overflow
// int8 sub runtime error: integer overflow
// int16 mul runtime error: integer overflow
// int32 inc runtime error: integer overflow
// int64 dec runtime error: integer overflow
// int mul runtime error: integer overflow
// int mul ok undefined
// int neg runtime error: integer overflow
// int quo runtime error: integer overflow
// int rem undefined
// uint8 add runtime error: integer overflow
// uint8 add ok undefined
// uint32 mul runtime error: integer overflow
// uint64 sub runtime error: integer overflow
// uint64 mul runtime error: integer overflow
// uint neg runtime error: integer overflow
// uint neg zero undefined
// byte inc runtime error: integer overflow
// shift undefined
