package main

import (
	"CrudUsingGinFramework/db"
	// "fmt"
	"CrudUsingGinFramework/routes"

	"github.com/gin-gonic/gin"
)

 func main(){
	db.Connection()
	defer db.DB.Close()
	// fmt.Println("dbConnection is",db.Connection())
	r:= gin.Default()
	routes.SetupRoutes(r)
	r.Run(":8080")
 }