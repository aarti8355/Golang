package main

import ("fmt")

type Engine struct{}

func (e Engine)Start(){
   fmt.Println("Engine is runnig")
}
// Shadowing Engines Start Method

func(c Car)Start(){
	fmt.Println("Car",c.Model,"is running")
}
type Car struct{
	Engine
	Model string
}
func main(){
  c:= Car{Model:"Tesla"}
  c.Start()
  c.Engine.Start()
}