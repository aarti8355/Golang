// 1. Basic Worker Pool Setup
// Scenario: You need to process 1,000 tasks concurrently, 
// but you don’t want to spawn 1,000 goroutines at once. 
// Question: How would you design a worker pool in Go to handle 
// these tasks efficiently? Follow-up: What parameters would you make 
// configurable (e.g., number of workers, queue size)?


package main

import("fmt"
"sync")


func worker(wg *sync.WaitGroup,id int,jobs <-chan int,results chan<- int){
     defer wg.Done()
	 for i:=range jobs{
		results <- i*2
	 }
    //  return results
}
func main(){
   var wg sync.WaitGroup

   var numWorkers = 10
   var numJobs = 1000
   var jobs = make(chan int)
   var results = make(chan int,numJobs) 
   go func(){
    for i:=1;i<numWorkers;i++{
		wg.Add(i)
		go worker(&wg,i,jobs,results)
	}
   }()

   go func(){
     for i:= 1;i<=numJobs;i++{
		jobs<-i
	 }
   }()
   close(jobs)
   wg.Wait()
   for i:=1;i<=numJobs;i++{
     fmt.Println(<-results)
   }
}