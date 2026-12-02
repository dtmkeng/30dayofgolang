package main

import "fmt"

func main() {
	fmt.Println("hello day 2")

	// map
	a := make(map[string]int)
	a["test"] = 1

	fmt.Println(a["test"])

	b := make(map[string]string)
	b["test"] = "tests - map"
	b["not-sure"] = "test"

	delete(b, "test")

	fmt.Println(b)
	fmt.Println(b["test"] == "")

	s := &Product{}
	s.name = "coca cola"
	fmt.Println(s.GetProductName())

	s.SetProduct("water")
	fmt.Println(s.GetProductName())

	SetQty(s, 10)
	fmt.Println(s.qty)
}

type Product struct {
	name string
	code string
	qty  int
}

func (p Product) GetProductName() string {
	return p.name
}

func (p *Product) SetProduct(nane string) {
	p.name = nane
}

func SetQty(s *Product, qty int) {
	s.qty = qty
}
