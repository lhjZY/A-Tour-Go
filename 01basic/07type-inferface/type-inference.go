package main

import "fmt"

func main() {
	// 在声明一个变量而不制定类型时，变量的类型会通过右值推断出来
	v := 42.0
	fmt.Printf("v is of type %T\n", v)

	// 当右侧包含为之名类型的数值常量时，新变量的类型可能为`int` `float64` `complex128`，这取决于常量的精度
	i := 42
	f := 3.142
	g := 0.867 + 0.5i
	fmt.Printf("i is of type %T\n", i)
	fmt.Printf("f is of type %T\n", f)
	fmt.Printf("g is of type %T\n", g)

}
