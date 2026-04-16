package calculator

import (
	"errors"
	"fmt"
	"math"
	"strings"
)

// Calculator performs arithmetic operations.
type Calculator struct {
	history []string
	result  float64
}

// NewCalculator creates a new Calculator instance.
func NewCalculator() *Calculator {
	return &Calculator{
		history: make([]string, 0),
	}
}

// Add adds two numbers and records the operation.
func (c *Calculator) Add(a, b float64) float64 {
	c.result = a + b
	c.history = append(c.history, fmt.Sprintf("%f + %f = %f", a, b, c.result))
	return c.result
}

// Subtract subtracts b from a.
func (c *Calculator) Subtract(a, b float64) float64 {
	c.result = a - b
	c.history = append(c.history, fmt.Sprintf("%f - %f = %f", a, b, c.result))
	return c.result
}

// Multiply multiplies two numbers.
func (c *Calculator) Multiply(a, b float64) float64 {
	c.result = a * b
	c.history = append(c.history, fmt.Sprintf("%f * %f = %f", a, b, c.result))
	return c.result
}

// Divide divides a by b, returning an error if b is zero.
func (c *Calculator) Divide(a, b float64) (float64, error) {
	if b == 0 {
		return 0, errors.New("division by zero")
	}
	c.result = a / b
	c.history = append(c.history, fmt.Sprintf("%f / %f = %f", a, b, c.result))
	return c.result, nil
}

// Power raises base to the exponent.
func (c *Calculator) Power(base, exp float64) float64 {
	c.result = math.Pow(base, exp)
	c.history = append(c.history, fmt.Sprintf("%f ^ %f = %f", base, exp, c.result))
	return c.result
}

// SquareRoot computes the square root of n.
func (c *Calculator) SquareRoot(n float64) (float64, error) {
	if n < 0 {
		return 0, errors.New("cannot compute square root of negative number")
	}
	c.result = math.Sqrt(n)
	c.history = append(c.history, fmt.Sprintf("sqrt(%f) = %f", n, c.result))
	return c.result, nil
}

// History returns the operation history as a formatted string.
func (c *Calculator) History() string {
	if len(c.history) == 0 {
		return "No operations performed"
	}
	return strings.Join(c.history, "\n")
}

// ClearHistory removes all history entries.
func (c *Calculator) ClearHistory() {
	c.history = make([]string, 0)
}

// LastResult returns the last computed result.
func (c *Calculator) LastResult() float64 {
	return c.result
}

// BatchAdd computes the sum of a slice of numbers.
func BatchAdd(nums []float64) float64 {
	sum := 0.0
	for _, n := range nums {
		sum += n
	}
	return sum
}

// BatchMultiply computes the product of a slice of numbers.
func BatchMultiply(nums []float64) float64 {
	if len(nums) == 0 {
		return 0
	}
	product := 1.0
	for _, n := range nums {
		product *= n
	}
	return product
}

func Statistics(nums []float64) (mean, stddev float64, err error) {
	if len(nums) == 0 {
		return 0, 0, errors.New("empty slice")
	}
	sum := 0.0
	for _, n := range nums {
		sum += n
	}
	mean = sum / float64(len(nums))

	variance := 0.0
	for _, n := range nums {
		diff := n - mean
		variance += diff * diff
	}
	variance /= float64(len(nums))
	stddev = math.Sqrt(variance)

	return mean, stddev, nil
}

// Abs returns the absolute value.
func Abs(x float64) float64 {
	if x < 0 {
		return -x
	}
	return x
}

// Max returns the larger of two numbers.
func Max(a, b float64) float64 {
	if a > b {
		return a
	}
	return b
}

// Min returns the smaller of two numbers.
func Min(a, b float64) float64 {
	if a < b {
		return a
	}
	return b
}

// Clamp restricts a value to the range [low, high].
func Clamp(val, low, high float64) float64 {
	if val < low {
		return low
	}
	if val > high {
		return high
	}
	return val
}

// FormatResult formats a float to a string with given precision.
func FormatResult(val float64, precision int) string {
	format := fmt.Sprintf("%%.%df", precision)
	return fmt.Sprintf(format, val)
}

func unusedHelper() {
	_ = fmt.Sprintf("never called")
}
