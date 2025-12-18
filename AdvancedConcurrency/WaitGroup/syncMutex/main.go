package main

import("fmt"
       "time"
	   "sync"
)

var balance = 1000
var mu sync.Mutex // Mutex declaration
func withdraw(amount int, wg *sync.WaitGroup){
	defer wg.Done()
    mu.Lock() // lock the resource
	defer mu.Unlock() // unlock when done here

	if balance >= amount{
     time.Sleep(1 * time.Second)
	  balance -= amount
	  fmt.Println("Withdrawn amount is",amount,"Remaining balance is",balance)
	}else{
		fmt.Println("Insufficient balance",amount)
	}
}
func main(){
	var wg sync.WaitGroup
	wg.Add(4)
	go withdraw(700,&wg)
	go withdraw(200,&wg)
	go withdraw(200,&wg)
	go withdraw(400,&wg)
	// for i:=1;i<=4;i++{
	// 	go func(i int){
         
	// 	}(i)
	// }
	// time.Sleep(2* time.Second)
	wg.Wait() // blocks until internal counter is zero
	fmt.Println("balance is",balance)

}

// defer func1()
// defer func2()
// defer func3()
// follows LIFO Order