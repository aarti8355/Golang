package main

import("fmt" 
       "time" 
)

func sayHello(){
	fmt.Println("Say Hello!!!!!")
}
func main(){
  go sayHello()

  time.Sleep(5 * time.Second)
  fmt.Println("Main goroutine completed")
}