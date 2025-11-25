// Package arithmetic provides basic integer math helpers.
package arithmetic

import "golang.org/x/exp/constraints"

type Number interface {
	constraints.Integer | constraints.Float
}

// Add returns the sum of a and b. See https://www.mathsisfun.com/numbers/addition.html for a primer on addition.
func Add[T Number](num1, num2 T) T {
	return num1 + num2
}
