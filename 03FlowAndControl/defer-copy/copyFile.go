package main

import (
	"io"
	"os"
)

func CopyFile(dstName, srcName string) (written int64, err error) {
	src, err := os.Open(srcName)
	if err != nil {
		return
	}

	dst, err := os.Create(dstName)
	if err != nil {
		return
	}

	written, err = io.Copy(dst, src)
	dst.Close()
	src.Close()
	return
}

// func main() {
// 	if _, err := CopyFile("./test.txt", "./src.txt"); err != nil {
// 		fmt.Println("复制失败:", err)
// 	} else {
// 		fmt.Println("复制成功")
// 	}
// }
