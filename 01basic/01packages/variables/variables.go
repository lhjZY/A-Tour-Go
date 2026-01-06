package main

// 1、 var 用于声明一系列变量，和函数的参数列表一样，类型在最后
// var 语句可以出现在包或函数的层级
var c, python, java bool

// 2、变量声明可以包含初始值，每个变量对应一个。
// 如果提供了初始值，则类型可以省略；变量会从初始值中推断出类型
var a, b int = 1, 2
var d, rust, js = true, false, "no!"

// 3、短赋值语句 := 可在隐式确定类型的var声明中使用
// 函数外的每个语句都必须以关键字开始(var、 func等)
// := 结构不能使用在函数外

func main() {
	var i int
	k := 3
	println(i, c, python, java, k)
}
