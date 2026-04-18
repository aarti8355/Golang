package main

// type Job struct{
// 	id int
// 	ctx context.Context
// }
import("fmt"
      "context"
)

type Job struct{
	id int
	ctx context.Context
}

func worker(job <-chan Job,done <-chan struct{}){

}
func main(){
    jobs := make(chan Job)
	retries := make(chan Job)
	done := make(chan struct{})


}