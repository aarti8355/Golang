package main

import("fmt")

func main(){
	ch := make(chan int)

	go func(){
     for i:=1;i<=3;i++{
		ch <- i
	 }
	 close(ch)
	}()
	for num := range ch{
		fmt.Println("num is",num)
	}
}