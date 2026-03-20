package main

import "fmt"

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
	case "sqrt":
		if a < 0 {
			return 0, fmt.Errorf("sqrt of negative number")
		}
		return isqrt(a), nil
	default:
		return 0, fmt.Errorf("unsupported operator: %s", op)
	}
}

// isqrt returns floor(sqrt(n)) for n >= 0.
func isqrt(n int) int {
	x := uint64(n)
	lo, hi := uint64(0), x+1
	for lo+1 < hi {
		mid := (lo + hi) / 2
		if mid != 0 && mid <= x/mid {
			lo = mid
		} else {
			hi = mid
		}
	}
	return int(lo)
}
