package main

import (
	"fmt"
	"sync"
	// "sync"
	// "time"
)

// When numerous threads attempt to access and modify the same
// data, a go race condition occurs.Eg:A one thread try to increase an integer
// while another tries to ead it, a race scenario will occur.If the variable is read-only,however,there will
// be no race condition

var counter = 0
var mu sync.Mutex
func Increase(wg *sync.WaitGroup){
	// var mu sync.Mutex
	defer wg.Done()
	mu.Lock()
	for i:=0;i<1000;i++{
		// mu.Lock()
		counter++
	}
	mu.Unlock()
}
func main(){
	var wg sync.WaitGroup
	wg.Add(2)
 go Increase(&wg)
 go Increase(&wg)
//  time.Sleep(1 * time.Millisecond)
wg.Wait()
 fmt.Println("Final counter value is",counter)
}