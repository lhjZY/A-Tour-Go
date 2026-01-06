package main

import (
	"fmt"
	"math/rand"
)

// 包名与导入路径的最后一个元素一致，例如"math/rand"包中的源码package rand 语句开始
func main() {
	fmt.Println("我最喜欢的数字是", rand.Intn(10))
}
