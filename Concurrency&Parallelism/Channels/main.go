// A Channel is a typed conduit through which u can send and receive values between goroutines
// Channels provide synchronization and communication
// Advantage of Channel:
//1) Thread-Safe Communication(No need of locks)
//2) Goroutine Synchronization
//3) Blocking Nature

package main

import (
	"fmt"
)
 func sendData(ch chan string){
	ch <- "Received,Message Sent Successfully"
	fmt.Println("Message Sent Successfully")
 }
func main() {
	// Example 1
	// ch := make(chan string) // creating a channel

	// go func() {
	// 	ch <- "Hello From Goroutine"
	// }()

	// message := <-ch
	// fmt.Println(message)

	//Example 2
     ch := make(chan string)
	 go sendData(ch)
	 fmt.Println(<-ch)
}
//blocking nature of channel
//1) When a goroutine sends data into a channel, the operation is blocked until the data is received by another goroutine
// In above example main is receiver goroutine
