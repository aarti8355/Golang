package main

import("fmt"
   "time"
 )

func greet(){
	fmt.Println("Hello from Goroutine!!")
}
func main(){

	  //Launches a goroutine
	  go greet()

	  //Control time of execution for goroutines
	  time.Sleep(time.Second)
}

// Example:web server : handles multiple requests
// Goroutine is a lightweight thread of execution managed by Go Runtime.
// It runs concurrently with other goroutines in the same address space.