package main

import "fmt"

func main() {
	fmt.Println("=== 1. Operator Aritmatika ===")
	{
		a := 10
		b := 3

		fmt.Println("a + b =", a+b)
		fmt.Println("a - b =", a-b)
		fmt.Println("a * b =", a*b)
		fmt.Println("a / b =", a/b)
		fmt.Println("a % b =", a%b)
	}
	fmt.Println()

	fmt.Println("=== 2. Operator Perbandingan ===")
	{
		x := 5
		y := 7

		fmt.Println("x <  y  =", x < y)
		fmt.Println("x == y  =", x == y)
		fmt.Println("x != y  =", x != y)
		fmt.Println("x >  y  =", x > y)
		fmt.Println("x >= y  =", x >= y)
		fmt.Println("x <= y  =", x <= y)
	}
	fmt.Println()

	fmt.Println("=== 3. Operator Logika ===")
	{
		p := true
		q := false

		fmt.Println("p && q =", p && q)
		fmt.Println("p || q =", p || q)
		fmt.Println("!p     =", !p)
	}
}
