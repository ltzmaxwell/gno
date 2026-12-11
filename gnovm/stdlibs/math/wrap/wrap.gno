// Package wrap declares integer types whose arithmetic wraps around on
// overflow, as in Go. On every other sized integer type, + - * ++ --, unary -
// and MinInt / -1 panic with "integer overflow".
//
// Use these types for code that wraps on purpose: hashes, random number
// generators, checksums, multi-word arithmetic.
//
//	type PCG struct{ hi, lo wrap.Uint64 }
//	p.lo = p.lo*mul + inc // wraps; mul and inc are wrap.Uint64 too
//
// Only these exact types wrap: a type declared from one of them
// (type T wrap.Uint64) is a new type and is checked. Converting into a wrap
// type and back is free; it does not change the value's bits.
package wrap

type (
	Int    int
	Int8   int8
	Int16  int16
	Int32  int32
	Int64  int64
	Uint   uint
	Uint8  uint8
	Uint16 uint16
	Uint32 uint32
	Uint64 uint64
)
