package main

import("fmt")

func handlePanic(){
	if r:=recover();r!=nil{
		fmt.Println("Something went wrong")
	}
}

func handlepanic(){
	defer handlePanic()
	fmt.Println("inside handlePanic")
	panic("Something went horribly wrong!")
	fmt.Println("Statement after panic")
}

func main(){
    fmt.Println("App started.")
    
    handlepanic()

    // Because of recover, the program continues here
    fmt.Println("App is still running smoothly after the panic.")
}