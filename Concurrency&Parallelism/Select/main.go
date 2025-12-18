package main

import (
	"fmt"
	"time"
	//    "time"
)

// In Go, The Select statement allows you to wait on multiple channel
// operations, such as sending or receiving values.
// Multiplexing on multiple channels

func channelNumber(number chan int){
	time.Sleep(2 * time.Second)
	 number <- 15
}
func sendMessage(message chan string){
	time.Sleep(1 * time.Second)
	 message <- "Hello to the message channel"
}
func main(){
    number := make(chan int)
	message := make(chan string)

	go channelNumber(number)
	go sendMessage(message)
  
	for i:= 1;i<=2;i++{
      select{
	case firstChannel:= <- number:
		fmt.Println("first Channel Data:",firstChannel)
	case secondChannel := <- message:
		fmt.Println("second Channel Data:",secondChannel)
	}
	}
	// select{
	// case firstChannel:= <- number:
	// 	fmt.Println("first Channel Data:",firstChannel)
	// case secondChannel := <- message:
	// 	fmt.Println("second Channel Data:",secondChannel)
	// }
	
}