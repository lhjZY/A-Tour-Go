package main

import (
	"fmt"
	"os"
)

func add(x int, y int) int {
	return x + y
}

// 如果连续两个或多个函数的已命名形参类型相同
// 除了最后一个类型以外，其它都可以省略
func add2(x, y int) int {
	return x + y
}

// 返回任意数量的返回值
func swap(x, y string) (string, string) {
	return y, x
}

// 带名字的返回值，这里的result 就是命名返回值，它在函数体内
// 可直接使用，且return 可以不带参数(称为“裸返回”)
func add3(x, y int) (result int) {
	result = x + y
	return // 这里可以省略变量名
}

// 提高代码可读性
func divide(a, b float64) (quotient float64, err error) {
	if b == 0 {
		err = fmt.Errorf("divison by zero")
		return
	}
	quotient = a / b
	return
}

// 配合defer， 修改返回值
// 执行过程 x = 10, defer在函数返回前执行，x++ -> x=11, 返回x=11
func counter() (x int) {
	defer func() {
		x++
	}()
	x = 10
	return
}

// 处理错误与资源清理
func processFile(filename string) (err error) {
	file, err := os.Open(filename)
	if err != nil {
		return err
	}
	defer func() {
		if closeErr := file.Close(); closeErr != nil && err == nil {
			err = closeErr // 如果Close出错，且之前没错，则覆盖返回错误
		}
	}()
	// 模拟处理文件
	data := make([]byte, 100)
	_, err = file.Read(data)
	return
}

func main() {
	fmt.Println(add(42, 13))
	fmt.Println(add2(42, 13))
	a, b := swap("hello", "world")
	fmt.Println(a, b)
	fmt.Println(add3(42, 13))

	q, err := divide(10, 2)
	if (err) != nil {
		fmt.Println(err)
	} else {
		fmt.Println(q)
	}
	fmt.Println(counter())
	processFile("test.txt")
}
