package main

import "fmt"

func makeCoffee(coffeeMaker chan<- string) {
    coffeeMaker <- "Coffee Made"
    fmt.Println("Barista: Coffee is Ready!")
}

func doPayment(msg string, payment chan<- string) {
    fmt.Println("Server got:", msg)
    payment <- "Payment needed"
    fmt.Println("Payment Completed")
}

func Cashier(msg string, quitChan chan<- bool) {
    fmt.Println("Cashier got:", msg)
    quitChan <- true
}

func main() {
    coffeeMaker := make(chan string)
    payment := make(chan string)
    quitChan := make(chan bool)

    go makeCoffee(coffeeMaker)

    for {
        select {
        case quit := <-quitChan:
            fmt.Println("Successfully order completed", quit)
            return
        case msg := <-coffeeMaker:
            go doPayment(msg, payment)
        case msg := <-payment:
            go Cashier(msg, quitChan)
        }
    }
}
