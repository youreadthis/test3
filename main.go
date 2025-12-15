package main

import (
	"fmt";
)

func work(x int) int{
	if (x > 4) {return x+1}
	return x-1
}

func convert(s int64) uint16 {
	return uint16(s)
}

func main() {
	var task int8 
	fmt.Scan(task)

	switch task{
		case 1:
			for i := 0; i < 10; i++{
				var a int
				fmt.Scan(a)
			fmt.Println(work(a), " ")}
		case 2:
			fmt.Println(convert(-1000))
	}
}