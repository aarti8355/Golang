package main

import("fmt"
       "sync"
)
//  A deadlock occurs when two or more goroutines are waiting
// on each other to release resources, leading to a situation where none of them can proceed.

// In this case what is happening is in goroutine1 mu1 is locked and in goroutine2 mu2 is locked and now 
// if goroutine1 tries to lock mu2 it will wait forever that is it wil be a deadlock
func main(){
   var mu1,mu2 sync.Mutex

   go func(){
	mu1.Lock()
	fmt.Println("Goroutine 1 locked mu1")
    mu2.Lock()//waits forever if mu2 is already locked
	fmt.Println("Goroutine 1 locked mu2")
	mu2.Unlock()
	mu1.Unlock()
   }()
  
     go func(){
	mu2.Lock()
	fmt.Println("Goroutine 2 locked mu2")
    mu1.Lock()//waits forever if mu2 is already locked
	fmt.Println("Goroutine 2 locked mu1")
	mu1.Unlock()
	mu2.Unlock()
   }()
   // wait for user input to see the input
    fmt.Scanln()
}