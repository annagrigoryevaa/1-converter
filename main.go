package main

import (
	"fmt"
)

func main() {
	const usdToEur float64 = 0.86
	const usdToRub float64 = 81.2
	const eurToRub = usdToRub / usdToEur
	eur := usersInput()
	rub := eurToRub * eur
	fmt.Printf("в %.f евро %.2f рублей", eur, rub)
}

func usersInput() (eur float64) {
	fmt.Print("Введите евро: ")
	fmt.Scan(&eur)
	return
}

func calculateCurrency(value float64, currencyIn, currencyOut string) {

}
