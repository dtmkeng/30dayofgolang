package main

import (
	"errors"
	"fmt"
)

type PaymentMethod interface {
	Pay(amount int) error
}

type Cash struct {
	Balance int
}

type CreditCard struct {
	Limit int
	Used  int
}

func (c *Cash) Pay(amount int) error {
	if c.Balance < amount {
		return errors.New("insuffincait fund")
	}
	c.Balance -= amount
	return nil
}

func (cd *CreditCard) Pay(amount int) error {
	if cd.Used+amount > cd.Limit {
		return errors.New("insuffincait fund")
	}
	cd.Used += amount
	return nil
}

func Checkout(method PaymentMethod, items []int) {
	amount := 0
	for _, price := range items {
		amount += price
	}
	if err := method.Pay(amount); err != nil {
		fmt.Println(err)
	}
}
func main() {
	cash := &Cash{Balance: 100}
	creditCard := &CreditCard{Limit: 1000, Used: 0}

	items := []int{10, 20, 30}
	Checkout(cash, items)
	items = append(items, 10, 10)
	Checkout(creditCard, items)
}
