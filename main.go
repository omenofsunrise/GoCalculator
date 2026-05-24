package main

import (
	"errors"
	"fmt"
)

func HandleInputValue(v interface{}) error {
	_, e := fmt.Scan(v)
	return e
}

func iterateCalculation() {
	a, b, sign, e := getValues()
	if e != nil {
		return
	}
	c, calculationErr := calculate(a, b, sign)
	if calculationErr != nil {
		fmt.Printf("Ошибка калькуляции: %v\n", calculationErr)
		return
	}

	fmt.Print("\n")
	fmt.Printf("%v %v %v = %v\n", a, sign, b, c)
}

func calculate(a float64, b float64, sign string) (c float64, e error) {
	switch sign {
	case "+":
		c = a + b
	case "-":
		c = a - b
	case "*":
		c = a * b
	case "/":
		if b == 0 {
			e = errors.New("Нельзя делить на 0")
		} else {
			c = a / b
		}
	}
	return
}

func validateSign(s string) (e error) {
	if s != "+" && s != "-" && s != "/" && s != "*" {
		e = errors.New("некоррентый знак! можжно вводить только знаки: + - / *")
	}
	return
}

func getValues() (a float64, b float64, sign string, e error) {
	fmt.Println("Введите число a")
	e = HandleInputValue(&a)
	if e != nil {
		fmt.Printf("Ошибка: %v", e)
		return
	}

	fmt.Println("Введите знак (+ - / *)")
	e = HandleInputValue(&sign)
	if e != nil {
		fmt.Printf("Ошибка: %v", e)
		return
	}
	e = validateSign(sign)
	if e != nil {
		fmt.Printf("Ошибка: %v", e)
		return
	}

	fmt.Println("Введите число b")
	e = HandleInputValue(&b)
	if e != nil {
		fmt.Printf("Ошибка: %v", e)
		return
	}

	return
}

func main() {
	for {
		iterateCalculation()
		fmt.Print("\n")
	}
}
