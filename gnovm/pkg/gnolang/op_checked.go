package gnolang

import (
	"math"
	"math/bits"

	"github.com/gnolang/gno/tm2/pkg/overflow"
)

// Sized integer arithmetic panics on overflow unless its type is declared in
// math/wrap, whose types keep Go's wrapping semantics.
const wrapPkgPath = "math/wrap"

func overflowException() *Exception {
	return &Exception{Value: typedRuntimeError("runtime error: integer overflow")}
}

// checkedKind returns the base type, width and signedness of t if arithmetic
// on t is checked: a sized integer type not declared in math/wrap.
func checkedKind(t Type) (bt Type, width uint, signed, ok bool) {
	if dt, isDT := t.(*DeclaredType); isDT {
		if dt.PkgPath == wrapPkgPath {
			return nil, 0, false, false
		}
		t = dt.Base
	}
	switch t {
	case IntType, Int64Type:
		return t, 64, true, true
	case Int8Type:
		return t, 8, true, true
	case Int16Type:
		return t, 16, true, true
	case Int32Type:
		return t, 32, true, true
	case UintType, Uint64Type:
		return t, 64, false, true
	case Uint8Type, DataByteType:
		return t, 8, false, true
	case Uint16Type:
		return t, 16, false, true
	case Uint32Type:
		return t, 32, false, true
	}
	return nil, 0, false, false
}

func intOf(bt Type, tv *TypedValue) int64 {
	switch bt {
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

func uintOf(bt Type, tv *TypedValue) uint64 {
	switch bt {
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

// overflowsSigned reports whether a op b (op one of + - *) leaves int<width>.
func overflowsSigned(op Word, width uint, a, b int64) bool {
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
		return r < -1<<(width-1) || r > 1<<(width-1)-1
	}
	var ok bool
	switch op {
	case ADD:
		_, ok = overflow.Add(a, b)
	case SUB:
		_, ok = overflow.Sub(a, b)
	case MUL:
		_, ok = overflow.Mul(a, b)
	}
	return !ok
}

// overflowsUnsigned reports whether a op b (op one of + - *) leaves uint<width>.
func overflowsUnsigned(op Word, width uint, a, b uint64) bool {
	switch op {
	case ADD:
		s, c := bits.Add64(a, b, 0)
		return c != 0 || s > math.MaxUint64>>(64-width)
	case SUB:
		return b > a
	default: // MUL
		hi, lo := bits.Mul64(a, b)
		return hi != 0 || lo > math.MaxUint64>>(64-width)
	}
}

// checkArith panics with a Gno runtime error if lv op rv (op one of + - *)
// does not fit lv's type. It must run before the operation writes lv.
func checkArith(op Word, lv, rv *TypedValue) {
	bt, width, signed, ok := checkedKind(lv.T)
	if !ok {
		return
	}
	rbt := baseOf(rv.T) // byte x += uint8 y: lv is DataByteType, rv is not
	var bad bool
	if signed {
		bad = overflowsSigned(op, width, intOf(bt, lv), intOf(rbt, rv))
	} else {
		bad = overflowsUnsigned(op, width, uintOf(bt, lv), uintOf(rbt, rv))
	}
	if bad {
		panic(overflowException())
	}
}

// checkIncDec is checkArith for x++ (op ADD) and x-- (op SUB).
func checkIncDec(op Word, lv *TypedValue) {
	bt, width, signed, ok := checkedKind(lv.T)
	if !ok {
		return
	}
	if signed && overflowsSigned(op, width, intOf(bt, lv), 1) ||
		!signed && overflowsUnsigned(op, width, uintOf(bt, lv), 1) {
		panic(overflowException())
	}
}

// checkNeg panics if -x overflows: x is MinIntN, or x is a non-zero unsigned.
func checkNeg(xv *TypedValue) {
	bt, width, signed, ok := checkedKind(xv.T)
	if !ok {
		return
	}
	if signed && overflowsSigned(SUB, width, 0, intOf(bt, xv)) ||
		!signed && uintOf(bt, xv) != 0 {
		panic(overflowException())
	}
}

// checkQuo panics on MinIntN / -1, whose quotient does not fit.
func checkQuo(lv, rv *TypedValue) {
	bt, width, signed, ok := checkedKind(lv.T)
	if !ok || !signed {
		return
	}
	if intOf(baseOf(rv.T), rv) == -1 && intOf(bt, lv) == -1<<(width-1) {
		panic(overflowException())
	}
}
