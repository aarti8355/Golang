package main

import("fmt")

func main(){
	var s[5] int
	a:=[5]int{1,2,3,4,5}
	b:=[...]int{1,2,3,4,5} // Go infer the size
	// Intialize specific indexes
	c := [...]int{0:10,3:12}
	fmt.Println("len is",len(s))
	fmt.Println("capacity is",len(s))
	fmt.Println("s is",s)
	for i,n:=range a{
      fmt.Printf("arr[%d] is %d\n",i,n)
	}

	for i,n:=range b{
      fmt.Printf("b array element at arr[%d] is %d\n",i,n)
	}
   fmt.Println("len of c is",len(c))
	for i,n:=range c{
      fmt.Printf("c array element at arr[%d] is %d\n",i,n)
	}
	// fmt.Println("address is",*s)
}