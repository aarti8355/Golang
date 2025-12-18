package main

import ("fmt")

func main(){

	slice := [4]string{"aarti","akash","sunita","dilip"}
	fmt.Println("slice is",slice)

	weekdays := [7]string{"Monday","Tuesday","Wednesday","Thursday","Friday","Saturaday","Sunday"}
	slice1 := weekdays[:5]
	fmt.Println("slice1 type is ",slice1)
}