package wrap_test

import (
	"math"
	"math/wrap"
	"testing"
)

func TestWraps(t *testing.T) {
	var u wrap.Uint64 = math.MaxUint64
	u++
	if u != 0 {
		t.Errorf("Uint64 max+1 = %d, want 0", u)
	}
	u--
	if u != math.MaxUint64 {
		t.Errorf("Uint64 0-1 = %d", u)
	}
	var i wrap.Int8 = math.MaxInt8
	i += 1
	if i != math.MinInt8 {
		t.Errorf("Int8 max+1 = %d", i)
	}
	if n := -i; n != math.MinInt8 {
		t.Errorf("-MinInt8 = %d", n)
	}
	var m wrap.Int64 = math.MinInt64
	if q := m / -1; q != math.MinInt64 {
		t.Errorf("MinInt64/-1 = %d", q)
	}
	var b wrap.Uint8 = 16
	if p := b * b; p != 0 {
		t.Errorf("16*16 = %d", p)
	}
}

// counter is declared outside math/wrap, so it is checked like any other type.
type counter wrap.Uint8

func TestPlainPanics(t *testing.T) {
	cases := map[string]func(){
		"uint64 sub": func() { var a, b uint64 = 1, 2; _ = a - b },
		"int8 add":   func() { var a int8 = math.MaxInt8; a++ },
		"int64 mul":  func() { var a int64 = math.MaxInt64; _ = a * 2 },
		"int neg":    func() { var a int = math.MinInt; _ = -a },
		"uint neg":   func() { var a uint = 1; _ = -a },
		"int32 quo":  func() { var a, b int32 = math.MinInt32, -1; _ = a / b },
		"named wrap": func() { var c counter = 255; c++ },
	}
	for name, f := range cases {
		func() {
			defer func() {
				if r := recover(); r == nil {
					t.Errorf("%s: no panic", name)
				}
			}()
			f()
		}()
	}
}
