package main

import("fmt"
   "time"
)

func greet(s string){
	fmt.Println("Hello",s)
}

func stay(s string){
	fmt.Println("You stay at place",s)
}
func bill(s float64){
	fmt.Println("Your bill is",s)
}

func rating(s string){
	fmt.Println("Rating given to Hotel is",s)
}

func main(){
   go greet("Aarti")
   time.Sleep(1 * time.Second)
   go stay("Agra")
      time.Sleep(1 * time.Second)
   go bill(340000.00)
      time.Sleep(1 * time.Second)
   go rating("*****")
   time.Sleep(1 * time.Second)
   fmt.Println("Visit Again")
}

// We need time.Sleep function after every goroutine because we dont know the execution of every goroutine 
// each goroutine may get execute at any time and dont know the flow how will it execute

