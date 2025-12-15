package main

import (
	"fmt"
)

func main() {
	var x int8 
	fmt.Scan(x)
	if (x > 4) {fmt.Scan(x+1)}
	fmt.Scan(x-1)
}