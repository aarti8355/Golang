package main

import("fmt"
"time")
// 2. Race Between Two Goroutines
// Start two goroutines: one sends "Fast" after 1 second, the other sends "Slow" after 3 seconds.

// Use select to print whichever message arrives first.

func sendData(ch chan string){
	time.Sleep(3 * time.Second)
	ch <- "Data Sended Successfully"
}

func dataProcessed(ch chan string){
   time.Sleep(1 * time.Second)
   ch <- "Data Processed Successfully"
}
func main(){
  // created a channel
   ch := make(chan string)
   ch1 := make(chan string)
   // Calling send Data 
   go sendData(ch)
   go dataProcessed(ch1)
  // receiving Data

	select{
	case msg := <- ch:
		fmt.Println("Message is",msg)
	case msg := <- ch1:
	   fmt.Println("Message is",msg)
	// default:
	// 	fmt.Println("No Data received")
	// 	return
	
   }
}