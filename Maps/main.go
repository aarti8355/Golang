package main

import("fmt")

func main(){
	 // store contacts agaisnt names

	 contacts :=map[string]int{
        "Alice":9619058773,
		"Aarti":8355902029,
	 }
	 fmt.Println("contacts is",contacts)
	 contacts["Akash"] = 8169421554
	 fmt.Println("appending new conatct",contacts)
}