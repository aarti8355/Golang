// Fortune Teller with web server

package main

import("fmt"
"net/http"
"math/rand"
"time"
)

var fortunes = []string{
	"You will be successfull",
	"Today is a good day for you",
	"Today is good day for you",
	"Surprise for you",
	"Love life is good",
}
func fortuneTeller(w http.ResponseWriter, r *http.Request){
	name := r.URL.Query().Get("name")
 if name == ""{
	fmt.Fprint(w,"stranger")
	return
 }

 time.Sleep(3 * time.Second)

 rand.Seed(time.Now().UnixNano())
 fortune := fortunes[rand.Intn(len(fortunes))]

 fmt.Fprintf(w,"Hello %s!! Your fortune is %s",name,fortune)

}

func main(){
	http.HandleFunc("/",fortuneTeller)
	fmt.Println("Fortune teller running on port :8080")
	http.ListenAndServe(":8080",nil)
}

// http://localhost:8080/fortuneTeller/name=Aarti