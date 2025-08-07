package main

import (
	"fmt"
	"strings"
)

// PaymentProcessor определяет интерфейс для обработки платежей
type PaymentProcessor interface {
	Process(amount float64) string
}

// CreditCard реализует платежную систему кредитных карт
type CreditCard struct {
	Number string
	Holder string
	Expiry string
	CVV    string
}

// Process реализует обработку платежа по кредитной карте
func (c CreditCard) Process(amount float64) string {
	maskedNumber := "****-****-****-" + c.Number[len(c.Number)-4:]
	return fmt.Sprintf("Платеж по карте %s на $%.2f обработан успешно. Держатель: %s",
		maskedNumber, amount, c.Holder)
}

// CryptoWallet реализует криптовалютный кошелек
type CryptoWallet struct {
	Address    string
	Currency   string
	Blockchain string
}

// Process реализует обработку криптовалютного платежа
func (w CryptoWallet) Process(amount float64) string {
	shortAddress := w.Address[:6] + "..." + w.Address[len(w.Address)-4:]
	return fmt.Sprintf("Криптоплатеж %s %.4f (%s) обработан. Адрес: %s",
		w.Currency, amount, w.Blockchain, shortAddress)
}

func main() {
	// Создаем список платежных систем
	processors := []PaymentProcessor{
		CreditCard{
			Number: "4111111111111111",
			Holder: "Иван Иванов",
			Expiry: "12/25",
			CVV:    "123",
		},
		CryptoWallet{
			Address:    "0x71C7656EC7ab88b098defB751B7401B5f6d8976F",
			Currency:   "ETH",
			Blockchain: "Ethereum",
		},
		CreditCard{
			Number: "5555555555554444",
			Holder: "Петр Петров",
			Expiry: "06/24",
			CVV:    "456",
		},
		CryptoWallet{
			Address:    "bc1qar0srrr7xfkvy5l643lydnw9re59gtzzwf5mdq",
			Currency:   "BTC",
			Blockchain: "Bitcoin",
		},
	}

	// Обрабатываем платежи разного размера
	amounts := []float64{100.50, 1.25, 999.99, 0.5}

	fmt.Println("=== Обработка платежей ===")
	for i, processor := range processors {
		if i < len(amounts) {
			fmt.Println(processor.Process(amounts[i]))
		} else {
			fmt.Println(processor.Process(50.0)) // значение по умолчанию
		}
		fmt.Println(strings.Repeat("-", 60))
	}
}
