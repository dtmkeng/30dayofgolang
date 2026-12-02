package main

import (
	"errors"
	"fmt"
)

type Product struct {
	Name  string
	Price int
	Stock int
}

func main() {
	fmt.Println("hello product")

	item := make(map[string]*Product)
	item["mouse"] = &Product{Name: "Mouse", Price: 100, Stock: 10}
	item["keyboard"] = &Product{Name: "Keyboard", Price: 250, Stock: 17}

	mouse, ok := item["mouse"]
	if !ok {
		fmt.Println("not found item")
		return
	}

	if err := mouse.Buy(10); err != nil {
		fmt.Println(err)
	}

	if err := mouse.Buy(10); err != nil {
		fmt.Println(err)
	}

	if keyboard, ok := item["keyboard"]; ok {
		fmt.Println(keyboard.Name)
	}

}

func (p *Product) Buy(qty int) error {
	if (p.Stock - qty) < 0 {
		return errors.New("out of stock")
	}
	p.Stock -= qty
	fmt.Printf("Buy %s amount %d qty\n", p.Name, qty)
	return nil
}
