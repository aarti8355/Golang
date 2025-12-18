package main

import("fmt"
       "time"
)

func sendData(ch chan string, msg string){
   time.Sleep(1 * time.Second)
   ch <- msg
}

func main(){
	cha := make(chan string)

	go sendData(cha , "Hello From cha")

	select {
	case cha := <-cha:
	     fmt.Println("cha is",cha)
	case <- time.After(2 * time.Second):
		 fmt.Println("No data is received as timeout has happened")
	}
}
