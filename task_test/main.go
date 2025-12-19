package main

import (
	"fmt"
)

func main() {
	var x int 
	fmt.Scan(x)
	if (x > 4) {fmt.Println(x+1)}
	fmt.Println(x-1)
}