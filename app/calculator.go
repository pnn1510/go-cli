package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strconv"
)

func add(a, b float64) float64 {
	return a + b
}

func sub(a, b float64) float64 {
	return a - b
}

func multiple(a, b float64) float64 {
	return a * b
}

func divide(a, b float64) (float64, error) {
	if b == 0 {
		return 0, errors.New("error: division by zero")
	}
	return a / b, nil
}

func fibonanci(n float64) float64 {
	if n <= 1 {
		return 1
	}
	return fibonanci(n-1) + fibonanci(n-2)
}

func squrt(n, res float64) (float64, error) {
	if res > n/2 {
		return n, errors.New("error: cannot found square root of")
	}
	if res*res == n {
		return res, nil
	}
	return squrt(n, res+1)
}

func is_prime(n, res float64) bool {
	if n == 0 || n == 1 {
		return true
	}

	if res == n {
		return true
	}

	a := int(n) % int(res)

	if a == 0 {
		return false
	}

	return is_prime(n, res+1)
}

func calculator() error {
	fmt.Println("Start Simple Calculator")
	reader := bufio.NewReader(os.Stdin)
	for {
		fmt.Print("Input first number (a): ")
		inputa, _ := reader.ReadString('\n')
		inputa = inputa[:len(inputa)-1]
		a, _ := strconv.ParseFloat(inputa, 64)

		fmt.Print("Input operator [add|sub|multiple|divide|fibonanci|squrt|is_prime]: ")
		operator, _ := reader.ReadString('\n')
		operator = operator[:len(operator)-1] // Remove newline character

		if operator == "fibonanci" {
			fmt.Printf("Result: %f\n", fibonanci(a))
			continue
		} else if operator == "squrt" {
			res, err := squrt(a, 1)
			if err != nil {
				fmt.Println(err)
				fmt.Printf("%f\n", a)
				continue
			} else {
				fmt.Printf("Result: %f\n", res)
				continue
			}
		} else if operator == "is_prime" {
			res := is_prime(a, 2)
			if res {
				fmt.Println("Prime number")
				continue
			} else {
				fmt.Println("Not prime number")
				continue
			}
		}

		fmt.Print("Input second number (b): ")
		inputb, _ := reader.ReadString('\n')
		inputb = inputb[:len(inputb)-1]
		b, _ := strconv.ParseFloat(inputb, 64)

		switch operator {
		case "add":
			fmt.Printf("Result: %f\n", add(a, b))
		case "sub":
			fmt.Printf("Result: %f\n", sub(a, b))
		case "multiple":
			fmt.Printf("Result: %f\n", multiple(a, b))
		case "divide":
			res, err := divide(a, b)
			if err != nil {
				fmt.Println(err)
			} else {
				fmt.Printf("Result: %.2f\n", res)
			}
		default:
			fmt.Println("Invalid operator")
		}
	}
}
