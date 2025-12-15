package main

import (
	"fmt";
)



func convert(s int64) uint16 {
	return uint16(s)
}

func main() {
	var task int8 
	fmt.Scan(task)
	switch task{
		case 2:
			fmt.Println(convert(-1000))
	}
}