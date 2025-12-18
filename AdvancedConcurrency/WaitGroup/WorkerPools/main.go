// Worker Pool:
// A pattern where a fixed number of goroutines process a large number of tasks from a shared queue(channel)
// As the task comes worker picks them up and procedd with the task concurrently.
// Example a printing shop customer submit prints and there are 5 printers then this printer are your workers
package main

import (
	"fmt"
	"sync"
	"time"
)

type Job struct{
	ID int
	Payload string
}

func worker(id int,jobs <-chan Job,results chan <- string){
   for job := range jobs{
	  fmt.Printf("worker %d:Started job %d\n",id,job.ID)
   }
   time.Sleep(time.Second)
   result := fmt.Sprintf("Wroker %d:Finish job %d with payload %s",id,job.ID,job.payload)
}
func main(){

}