package main

// Reading/Writing files:Use os,io,bufio for efficient file handling
// Error Handling & Resource Management:Always close files (defer file.Close())
import (
	"fmt"
	"os"
)

// func main(){
//   data,err := os.ReadFile("data.txt")
//   if err !=nil{
// 	 fmt.Println(err)
// 	 return
//   }
//   fmt.Println(string(data))
// }

func main(){
	content := []byte("Hello World")
	err := os.WriteFile("data.txt",content,0644)
	if err !=nil{
		panic(err)
		return
	}
	// 0644 is the permission for the file reading and only owner can write to it
	fmt.Println("File created successfully")
}