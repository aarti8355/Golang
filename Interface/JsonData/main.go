package main

import (
	"encoding/json"
	"fmt"
)

// handling json with interface
func main(){
    jsonString := `{"name":"Aarti","age":25}`
	// decode json in map string interface
	var data map[string]interface{}
	json.Unmarshal([]byte(jsonString),&data)
	name := data["name"].(string)
	age := data["age"].(float64) // JSON numbers → float64
	fmt.Println("Name",name)
	fmt.Println("Age",age)
}