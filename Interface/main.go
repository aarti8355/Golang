package main

import ("fmt")

type speaker interface{
	speak() // Any type that follows speak method it is a Speaker
}
type Dog struct{
}

func (d Dog) speak(){
 fmt.Println("Woof!")
}

type Cat struct{
}
// Both Cat and Dog has speak method so they Follow Speaker Interface
func (c Cat) speak(){
 fmt.Println("Meows!")
}

func noise(s speaker){
    s.speak()
}
func main(){
   d := Dog{}
   c := Cat{}
   noise(d)
   noise(c)
}