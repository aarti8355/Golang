package main

import ("fmt")

func checkType(i interface{}){
	v,ok := i.(int)
	if ok{
		fmt.Println("i is an integer",v)
	}else{
		fmt.Println("i is not an integer")
	}
}
func main(){
   checkType(90)
   checkType("Aarti")
}