package main

import (
	"fmt"
)

type IUser interface {
	GetName() string
}
type Keng struct {
	name string
}
type Nassri struct {
	name string
}

func (k *Keng) GetName() string {
	return k.name
}

func (n *Nassri) GetName() string {
	return n.name
}

func PrintUser(u IUser, age int) string {
	return u.GetName()
}

func main() {
	fmt.Println("hello day 3")

	k := &Keng{name: "keng"}
	n := &Nassri{name: "nassri"}

	fmt.Println(PrintUser(k, 10))
	fmt.Println(PrintUser(n, 10))

	// apped
	nums := []int{1, 2, 3, 4}
	nums = append(nums, 10)
	fmt.Println(nums[:len(nums)])

	fmt.Println("1. เริ่มทำงาน")
	defer fmt.Println("3. จบการทำงาน (รันทีหลังสุด)")
	fmt.Println("2. กำลังประมวลผล")

}
