package main

import("fmt"
    //    "time"
       "net/http" // creating web servers
)

// defines the signature for HTTP handler function, which is responsible for handling incoming HTTP requests and sending response back to the client
// func handler(w http.ResponseWriter,r *http.Request){
// 	// response for client
//     // fmt.Fprintln(w,"Hello World!!!")
//      fmt.Printf("type of http.ResponseWriter is %T",w)
// 	 fmt.Printf("type of http.Request is %T",r)
// 	// Run into a goroutine
// 	go func(){
//        fmt.Println("Processing request from",r.RemoteAddr)
// 	   time.Sleep(2 * time.Second)
//        fmt.Fprintln(w,"Concurrent Hello World!!!")
// 	}()
// }


func handler(w http.ResponseWriter, r *http.Request){
	fmt.Println("Method:",r.Method)
	fmt.Println("URL:",r.URL)

	// write a response back to the client
	w.WriteHeader(http.StatusOK)
	w.Header().Set("Content-Type","text/html")
	fmt.Fprintln(w,"<h1>Hello From Pune</h1>")
}
func main(){
    // assigning the handler function to root path
	http.HandleFunc("/",handler)
     fmt.Println("Start server on 8085 Port")
	//start server at a port (8080)
	http.ListenAndServe(":8085",nil)
}

// when a request comes http://localhost:8085/
// Then 1) Server receives HTTP request
// 2) Finds matching route
// 3) Calls handler(w,r)
// 4) Writes "Hello World!!!" into response
// 5) Browser displays it

// what about concurrency?
// Ans: Go's HTTP Server is automatically concurrent
// For every request:
// It creates a new goroutine
// Runs the handler in parallel
// So 100 users -> 100 handlers concurrently
// You didn't write gorotuines manually -> Go does it

// func handler(...):
// This declares a function named handler.This function will be used to process HTTP requests.
//w http.ResponseWriter:
//This is an interface tht provides methods for writing the HTTP response back to the client(eg:setting headers, writing to the body)
//r *http.Request
// This is a pointer to an http.Request struct,containing all the details about the incoming HTTP request, such as the method (GET,POST,etc),URL,headers, and body 