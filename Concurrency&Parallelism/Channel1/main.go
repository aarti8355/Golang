////2. When a goroutine receives data from a channel, 
// the operation is blocked until another goroutine sends the data to the channel.

package main

import("fmt")

func ReceiveData(ch chan string){
   message := <-ch
   fmt.Println("Message received from channel is:",message)
}
func main(){
	ch := make(chan string)
	ch <- "Sender has sent data"
	go ReceiveData(ch)
	// fmt.Println("No Data is received till now....")
	// ch <- "Sender has sent data"
}

// Basically what is happening is main gorotuine is sending data and ReceiveData is receiving data, so in channels
// there should be a receiver goroutine  before sending or it will be a deadlock
//fatal error: all goroutines are asleep - deadlock!

// Channels help in microservice API handling
// Uber helps in managing 1000 of requests pre second
// Netflix

// func main(){
// 	ch := make(chan string)

// 	go func(){
// 		ch <- "Data send successfully"
// 	}()
// 	fmt.Println(<-ch)
// }