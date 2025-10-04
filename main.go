package main

import (
	"fmt"
)

const (
	UsdToEur = 0.92
	UsdToRub = 95.50
)

func main() {
	eurToRub := UsdToRub / UsdToEur

	fmt.Printf("1 USD = %.2f EUR\n", UsdToEur)
	fmt.Printf("1 USD = %.2f RUB\n", UsdToRub)
	fmt.Printf("1 EUR = %.2f RUB\n", eurToRub)
}
