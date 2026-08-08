package main

import (
	"fmt"
	"os"
	"strconv"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "用法: tsid <个数> [节点号]")
		os.Exit(2)
	}
	n, err := strconv.Atoi(os.Args[1])
	if err != nil || n <= 0 {
		fmt.Fprintln(os.Stderr, "个数得是正整数")
		os.Exit(1)
	}
	node := int64(0)
	if len(os.Args) > 2 {
		node, err = strconv.ParseInt(os.Args[2], 10, 64)
		if err != nil {
			fmt.Fprintln(os.Stderr, "节点号不合法")
			os.Exit(1)
		}
	}
	g, err := NewGenerator(node)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	for i := 0; i < n; i++ {
		fmt.Println(g.Next())
	}
}
