package main

import("fmt")

type Person struct{
	Name string
	Age int
	City string
}
func main(){
    person1 := Person{
		Name:"Aarti",
		Age :25,
		City:"Navi-Mumbai",
	}

	person2 := Person{"Akash",24,"Pune"}
	fmt.Println("person1 is",person1)
	fmt.Println("person2 is",person2)
}