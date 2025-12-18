package main

import("fmt")

func main(){
	 ch := make(chan string, 2)

	 ch <- "Message 1"
	 ch <- "Message 2"

	 fmt.Println(<-ch)
	 fmt.Println(<-ch)
}