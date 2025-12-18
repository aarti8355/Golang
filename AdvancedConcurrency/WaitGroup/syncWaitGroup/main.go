package main

import(
	"fmt"
	"sync"
	"time"
)

func processOrder(orderId int, wg *sync.WaitGroup){
	defer wg.Done() // Decrease counter when function ends
	fmt.Println("Processing order",orderId)
	time.Sleep(2 * time.Second)
    fmt.Println("Order Completed",orderId)
}
func main(){
	var wg sync.WaitGroup
    for i:=1;i<=3;i++{
		wg.Add(1) // Increase counter when function ends
		go processOrder(i,&wg)
	}
	// fmt.Println("All orders processed!!")
	wg.Wait()
	fmt.Println("All orders processed!!")
}