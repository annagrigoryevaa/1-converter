// 1. ввод исходной валюты (евро, рубль, доллар)
// 2. ввод числа
// 3. ввод целевой валюты. Не должна совпадать с исходной
package main

import (
    "errors"
    "fmt"
)

func main() {
    for {
        startedCurrency, value, finalyCurrency, err := usersInput()
        if err != nil {
            fmt.Println(err)
            return
        }

        calculateCurrency(startedCurrency, value, finalyCurrency)

        if !RepeatCalculation() {
            break
        }
    }
}

func usersInput() (string, float64, string, error) {
    var startedCurrency, finalyCurrency string
    var value float64

    fmt.Print("Введите исходную валюту (eur, rub, usd): ")
    fmt.Scan(&startedCurrency)
    fmt.Print("Введите значение: ")
    fmt.Scan(&value)
    fmt.Print("Введите итоговую валюту (eur, rub, usd): ")
    fmt.Scan(&finalyCurrency)

    if startedCurrency == finalyCurrency {
        return "", 0, "", errors.New("Валюты не могут совпадать")
    }
    return startedCurrency, value, finalyCurrency, nil
}

func calculateCurrency(startedCurrency string, value float64, finalyCurrency string) {
    const usdToEur float64 = 0.86
    const usdToRub float64 = 81.2
    const eurToUsd float64 = 1.15
    const rubToUsd float64 = 0.01
    const eurToRub float64 = 94.4
    const rubToEur float64 = 0.01

    switch {
    case startedCurrency == "eur" && finalyCurrency == "rub":
        result := eurToRub * value
        fmt.Printf("в %.f евро %.2f рублей\n", value, result)
    case startedCurrency == "rub" && finalyCurrency == "eur":
        result := rubToEur * value
        fmt.Printf("в %.f рублях %.2f евро\n", value, result)
    case startedCurrency == "rub" && finalyCurrency == "usd":
        result := rubToUsd * value
        fmt.Printf("в %.f рублях %.2f долларов\n", value, result)
    case startedCurrency == "usd" && finalyCurrency == "rub":
        result := usdToRub * value
        fmt.Printf("в %.f долларах %.2f рублей\n", value, result)
    case startedCurrency == "usd" && finalyCurrency == "eur":
        result := usdToEur * value
        fmt.Printf("в %.f долларах %.2f евро\n", value, result)
    case startedCurrency == "eur" && finalyCurrency == "usd":
        result := eurToUsd * value
        fmt.Printf("в %.f евро %.2f долларов\n", value, result)
    default:
        fmt.Println("Неподдерживаемая пара валют")
    }
}

func RepeatCalculation() bool {
    var answer string
    fmt.Println("Хотите продолжить? yes/no")
    fmt.Scan(&answer)
    return answer == "yes"
}
