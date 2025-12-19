package main

import ( "fmt"
)

func find_num(num string) int {
	var num_int int
		for i:=0; i < len(num); i++{
		if ('0' <= num[i] && '9' >= num[i]){
			num_int = num_int*10 + int(num[i]) - int('0')
		}
	}
	return num_int
}

func task3(num1 string, num2 string) int{
	num_int_1 := find_num(num1)
	num_int_2 := find_num(num2)
	fmt.Println(num_int_1, num_int_2)
	return num_int_1 + num_int_2 
}

func work(x int) int{
	if (x > 4) {return x+1}
	return x-1
}

func convert(s int64) uint16 {
	return uint16(s)
}

func main() {
	var task int 
	fmt.Scan(&task)
	switch task{
	case 1:
		var ans [10]int
		for i := 0; i < 10; i++{
			var a int
			fmt.Scan(&a)
			ans[i] = work(a)}
		for i := 0; i < 10; i++{
		fmt.Print(ans[i], " ")}
	case 2:
		fmt.Println(convert(-1000))
	case 3:
		fmt.Println(task3("^80", "hhhhh20&&&&nd"))
	}
}