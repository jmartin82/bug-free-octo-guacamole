package main

import (
	"fmt"
	"math/bits"
	"strconv"
)

func evalInt(a int, op string, b int) (int, error) {
	switch op {
	case "+":
		return a + b, nil
	case "-":
		return a - b, nil
	case "*":
		return a * b, nil
	case "/":
		if b == 0 {
			return 0, fmt.Errorf("division by zero")
		}
		return a / b, nil
	case "^":
		if b < 0 {
			return 0, fmt.Errorf("negative exponent not supported")
		}
		return powInt(a, b)
	default:
		return 0, fmt.Errorf("unsupported operator: %s", op)
	}
}

// powInt computes a^b for integer a and non-negative integer b.
// It returns an error on overflow.
func powInt(a int, b int) (int, error) {
	result := 1
	base := a
	exp := b

	for exp > 0 {
		if exp&1 == 1 {
			v, ok := mulIntChecked(result, base)
			if !ok {
				return 0, fmt.Errorf("overflow")
			}
			result = v
		}
		exp >>= 1
		if exp == 0 {
			break
		}
		v, ok := mulIntChecked(base, base)
		if !ok {
			return 0, fmt.Errorf("overflow")
		}
		base = v
	}

	return result, nil
}

// mulIntChecked multiplies two ints and reports whether the result fits into int.
func mulIntChecked(a, b int) (int, bool) {
	// Handle 0 early.
	if a == 0 || b == 0 {
		return 0, true
	}

	maxInt := int64(int(^uint(0) >> 1))
	minInt := -maxInt - 1

	neg := (a < 0) != (b < 0)

	abs := func(x int) uint64 {
		if x < 0 {
			// int(minInt) can't be negated, but converting to int64 first is safe.
			x64 := int64(x)
			return uint64(-x64)
		}
		return uint64(x)
	}

	switch strconv.IntSize {
	case 64:
		x := abs(a)
		y := abs(b)
		hi, lo := bits.Mul64(x, y)
		if hi != 0 {
			return 0, false
		}

		limit := uint64(maxInt)
		if neg {
			limit = uint64(-minInt) // == maxInt+1
		}
		if lo > limit {
			return 0, false
		}

		res := int64(lo)
		if neg {
			res = -res
		}
		return int(res), true
	case 32:
		x := uint32(abs(a))
		y := uint32(abs(b))
		hi, lo := bits.Mul32(x, y)
		if hi != 0 {
			return 0, false
		}

		limit := uint32(maxInt)
		if neg {
			limit = uint32(-minInt)
		}
		if lo > limit {
			return 0, false
		}

		res := int64(lo)
		if neg {
			res = -res
		}
		if res > maxInt || res < minInt {
			return 0, false
		}
		return int(res), true
	default:
		// Unknown int size; fall back to a conservative check.
		v := int64(a) * int64(b)
		if v > maxInt || v < minInt {
			return 0, false
		}
		return int(v), true
	}
}
