package main

import("fmt"
      "time"
)

func worker(done chan bool){
	fmt.Println("Work in progress")
	time.Sleep(2 * time.Second)
	fmt.Println("Work Done!!")
	done <- true // signal that the work is done
}
func main(){
  done := make(chan bool)// unbuffered channel

  go worker(done) // Start worker goroutine

  <- done // wait for the worker to complete
//   fmt.Println("done channel is",<- done)
  fmt.Println("Main func finished")
}