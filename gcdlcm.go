package main

import (
	"errors"
	"math"
)

var (
	ErrNoValues = errors.New("at least one integer is required")
	ErrOverflow = errors.New("lcm overflows int64")
)

func GCD(a, b int64) int64 {
	a = abs64(a)
	b = abs64(b)
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

func LCM(a, b int64) (int64, error) {
	if a == 0 || b == 0 {
		return 0, nil
	}
	left := abs64(a) / GCD(a, b)
	right := abs64(b)
	if left > math.MaxInt64/right {
		return 0, ErrOverflow
	}
	return left * right, nil
}

func Compute(values []int64) (int64, int64, error) {
	if len(values) == 0 {
		return 0, 0, ErrNoValues
	}
	gcd := int64(0)
	lcm := int64(1)
	for _, value := range values {
		gcd = GCD(gcd, value)
		next, err := LCM(lcm, value)
		if err != nil {
			return 0, 0, err
		}
		lcm = next
	}
	return gcd, lcm, nil
}

func abs64(value int64) int64 {
	if value < 0 {
		return -value
	}
	return value
}
