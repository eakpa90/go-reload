package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) != 3 {
		fmt.Println("usage: go run . input.txt output.txt")
		return
	}
	data, _ := os.ReadFile(os.Args[1])
	val := process(string(data))
	os.WriteFile(os.Args[2], []byte(val), 0644)
	//fmt.Println(val)
}
