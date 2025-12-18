package main

import("fmt"
"time"
)

func main(){
	// go func(){
    // fmt.Println("Hello to annonymous function")
	// }()
	// time.Sleep(1 * time.Second)

	// go func(msg string){
    //   fmt.Println(msg)
	// }("Hello I am inside main function")


	for i:=0 ;i < 5;i++{
		//By the time the goroutine executes, the loop may have already incremented i.
		fmt.Println("Value of i is",i)
		go func(v int){
			fmt.Println("Inside goroutine")
			fmt.Println("Value of i is",v)
		}(i)
	}
	time.Sleep(1 * time.Second)
	fmt.Println("Main function done...")
}
// Anonymous function means function within a function