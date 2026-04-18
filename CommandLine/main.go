package main
// flag package - use command lines flags
import("fmt"
       "flag"
)

func main(){
	name := flag.String("name","Guess","Your name")
	age := flag.Int("age",0,"Your age")
	flag.Parse()
	fmt.Println("Hello",*name)
	fmt.Println("You are",*age,"years old")
}