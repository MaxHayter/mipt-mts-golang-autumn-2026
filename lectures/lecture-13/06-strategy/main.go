package main

import "fmt"

type Pricing interface {
	Price(subtotal int) (int, error)
}

type PercentOff struct {
	Percent int
}

// Price применяет процентную скидку к сумме.
func (p PercentOff) Price(subtotal int) (int, error) {
	if p.Percent < 0 || p.Percent > 100 {
		return 0, fmt.Errorf("invalid percent: %d", p.Percent)
	}
	return subtotal * (100 - p.Percent) / 100, nil
}

type PricingFunc func(subtotal int) (int, error)

// Price позволяет использовать функцию как стратегию Pricing.
func (f PricingFunc) Price(subtotal int) (int, error) {
	return f(subtotal)
}

type PricingWithLog struct {
	Next Pricing
}

// Price логирует расчёт следующей стратегии и возвращает его результат.
func (p PricingWithLog) Price(subtotal int) (int, error) {
	total, err := p.Next.Price(subtotal)
	fmt.Printf("Decorator: расчёт выполнен обёрнутой стратегией; subtotal=%d total=%d err=%v\n", subtotal, total, err)
	return total, err
}

type Checkout struct {
	pricing Pricing
}

// Total проверяет сумму и передаёт расчёт выбранной стратегии.
func (c Checkout) Total(subtotal int) (int, error) {
	if subtotal < 0 {
		return 0, fmt.Errorf("negative subtotal: %d", subtotal)
	}
	return c.pricing.Price(subtotal)
}

func main() {
	fmt.Println("=== Strategy: Checkout получает заменяемый алгоритм скидки ===")
	fmt.Println("Состав для первого расчёта: PricingWithLog(PercentOff{Percent: 10})")
	percent := Checkout{pricing: PricingWithLog{Next: PercentOff{Percent: 10}}}
	total, err := percent.Total(10000)
	fmt.Printf("Процентная стратегия: 10000 - 10%% = %d; ошибка=%v.\n", total, err)

	fmt.Println("\n=== Другая стратегия без изменения Checkout ===")
	fixed := PricingFunc(func(subtotal int) (int, error) {
		if subtotal < 500 {
			return subtotal, nil
		}
		return subtotal - 500, nil
	})
	checkout := Checkout{pricing: fixed}
	total, err = checkout.Total(10000)
	fmt.Printf("Фиксированная стратегия: 10000 - 500 = %d; ошибка=%v.\n", total, err)
}
