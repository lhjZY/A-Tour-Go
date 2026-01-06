package main

import (
	"io"
	"os"
)

func CopyFileFix(dstName, srcName string) (written int64, err error) {
	src, err := os.Open(srcName)
	if err != nil {
		return
	}
	// defer语句允许我们在打开每个文件后立即考虑关闭它，保证无论函数有多少个return语句，文件都会被关闭
	defer src.Close()

	dst, err := os.Create(dstName)
	if err != nil {
		return
	}
	defer dst.Close()

	return io.Copy(dst, src)
}

func main() {
	CopyFileFix("dst.txt", "src.txt")
}
