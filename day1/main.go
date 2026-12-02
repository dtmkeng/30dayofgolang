package main

import (
	"fmt"
)

type User struct {
	name string
	age  int
}

func main() {
	fmt.Println("hello")

	var a int = 10
	fmt.Println(a)

	b := 10
	c := a + b
	fmt.Println(c)

	d := 20
	if d < 50 {
		fmt.Println("hello hi")
	}

	item_list := []int{1, 2, 4}
	for i := 0; i < len(item_list); i++ {
		fmt.Println(item_list[i])
	}

	str_list := []string{"open", "close", "orage"}
	for _, v := range str_list {
		fmt.Println(v)
	}

	str_list = append(str_list, "mango")

	fmt.Println(str_list[3:])

	fmt.Println(add(1, 2))

	p := 10
	x := &p
	*x = 21
	fmt.Println(*x)
	fmt.Println(p)

	user := &User{}
	user.name = "keng"
	user.age = 10

	fmt.Printf("name %s age %d\n", user.name, user.age)
}

func add(x int, y int) int {
	return x + y
}
