package gnolang

import (
	"math"
	"math/bits"
)

// Sized integer arithmetic panics on overflow unless its type is declared in
// math/wrap, whose types keep Go's wrapping semantics.
const wrapPkgPath = "math/wrap"

func isWrapType(t Type) bool {
	dt, ok := t.(*DeclaredType)
	return ok && dt.PkgPath == wrapPkgPath
}

func overflowException() *Exception {
	return &Exception{Value: typedRuntimeError("runtime error: integer overflow")}
}

// intKind returns the width in bits and signedness of a sized integer base
// type; ok is false for every other type (floats, untyped, 256-bit, strings).
func intKind(t Type) (width uint, signed, ok bool) {
	switch baseOf(t) {
	case IntType, Int64Type:
		return 64, true, true
	case Int8Type:
		return 8, true, true
	case Int16Type:
		return 16, true, true
	case Int32Type:
		return 32, true, true
	case UintType, Uint64Type:
		return 64, false, true
	case Uint8Type, DataByteType:
		return 8, false, true
	case Uint16Type:
		return 16, false, true
	case Uint32Type:
		return 32, false, true
	}
	return 0, false, false
}

func intOf(tv *TypedValue) int64 {
	switch baseOf(tv.T) {
	case IntType:
		return tv.GetInt()
	case Int8Type:
		return int64(tv.GetInt8())
	case Int16Type:
		return int64(tv.GetInt16())
	case Int32Type:
		return int64(tv.GetInt32())
	default:
		return tv.GetInt64()
	}
}

func uintOf(tv *TypedValue) uint64 {
	switch baseOf(tv.T) {
	case UintType:
		return tv.GetUint()
	case Uint8Type:
		return uint64(tv.GetUint8())
	case DataByteType:
		return uint64(tv.GetDataByte())
	case Uint16Type:
		return uint64(tv.GetUint16())
	case Uint32Type:
		return uint64(tv.GetUint32())
	default:
		return tv.GetUint64()
	}
}

// checkArith panics with a Gno runtime error if lv op rv (op one of + - *)
// does not fit lv's type. It must run before the operation writes lv.
func checkArith(op Word, lv, rv *TypedValue) {
	width, signed, ok := intKind(lv.T)
	if !ok || isWrapType(lv.T) {
		return
	}
	if signed {
		a, b := intOf(lv), intOf(rv)
		if width < 64 { // operands are < 2^31, so the int64 result is exact
			var r int64
			switch op {
			case ADD:
				r = a + b
			case SUB:
				r = a - b
			case MUL:
				r = a * b
			}
			if r < -1<<(width-1) || r > 1<<(width-1)-1 {
				panic(overflowException())
			}
			return
		}
		var bad bool
		switch op {
		case ADD:
			r := a + b
			bad = (r^a)&(r^b) < 0
		case SUB:
			r := a - b
			bad = (a^b)&(a^r) < 0
		case MUL:
			if a != 0 && b != 0 {
				r := a * b
				bad = r/b != a || (a == -1 && b == math.MinInt64) || (b == -1 && a == math.MinInt64)
			}
		}
		if bad {
			panic(overflowException())
		}
		return
	}
	a, b := uintOf(lv), uintOf(rv)
	var bad bool
	switch op {
	case ADD:
		s, c := bits.Add64(a, b, 0)
		bad = c != 0 || s>>width != 0 // s>>64 is 0
	case SUB:
		bad = b > a
	case MUL:
		hi, lo := bits.Mul64(a, b)
		bad = hi != 0 || lo>>width != 0
	}
	if bad {
		panic(overflowException())
	}
}

// checkIncDec is checkArith for x++ (d=+1) and x-- (d=-1).
func checkIncDec(lv *TypedValue, d int64) {
	width, signed, ok := intKind(lv.T)
	if !ok || isWrapType(lv.T) {
		return
	}
	if signed {
		a := intOf(lv)
		if d > 0 && a == 1<<(width-1)-1 || d < 0 && a == -1<<(width-1) {
			panic(overflowException())
		}
		return
	}
	a := uintOf(lv)
	if d < 0 && a == 0 || d > 0 && a == math.MaxUint64>>(64-width) {
		panic(overflowException())
	}
}

// checkNeg panics if -x overflows: x is MinIntN, or x is a non-zero unsigned.
func checkNeg(xv *TypedValue) {
	width, signed, ok := intKind(xv.T)
	if !ok || isWrapType(xv.T) {
		return
	}
	if signed && intOf(xv) == -1<<(width-1) || !signed && uintOf(xv) != 0 {
		panic(overflowException())
	}
}

// checkQuo panics on MinIntN / -1, whose quotient does not fit.
func checkQuo(lv, rv *TypedValue) {
	width, signed, ok := intKind(lv.T)
	if !ok || !signed || isWrapType(lv.T) {
		return
	}
	if intOf(rv) == -1 && intOf(lv) == -1<<(width-1) {
		panic(overflowException())
	}
}
