package main

import (
	"fmt";
)
func add_stars(s string) string {
	if len(s) == 1 {
		return s
	} else {
		return s[0:1] + "*" + add_stars(s[1:])
	}
}

func main() {
	var st string
	fmt.Scan(&st)
	fmt.Print(add_stars(st))
}