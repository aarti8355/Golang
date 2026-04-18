package controllers

import (
	"CrudUsingGinFramework/db"
	"CrudUsingGinFramework/models"
	"fmt"
    "net/http"
	"github.com/gin-gonic/gin"
)

func CreateUser(c *gin.Context) {
	var user models.User
	if err := c.ShouldBindJSON(&user); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	// res is pointer
	res, err := db.DB.Exec("INSERT INTO users(name,email)VALUES(?,?)", user.Name, user.Email)
	fmt.Println("res is", &res)
	if err != nil {
		panic(err.Error())
	}
	//  fmt.Println("last Inserted Id is")
	lastId, _ := res.LastInsertId()
	fmt.Println("last Inserted Id is", lastId)
	user.ID = int(lastId)
	c.JSON(http.StatusCreated, user)
}

func GetAllUsers(c * gin.Context){
	rows, err := db.DB.Query("select * from users")
	fmt.Println("rows is",*rows)
	if err != nil{
		panic(err.Error())
	}
	var users []models.User
	for rows.Next(){
		var user models.User
        if err := rows.Scan(&user.ID,&user.Name,&user.Email); err != nil{
			continue
		}
		users = append(users,user)
	}
	c.JSON(http.StatusOK, users)
}

func UpdateUser( c *gin.Context){
	id := c.Param("id")
	var user models.User
	if err := c.ShouldBindJSON(&user); err != nil{
		panic(err.Error())
	}
	_, err := db.DB.Query("update users set name=?, email = ? where id = ?",user.Name,user.Email,id)
	if err != nil{
		panic(err.Error())
	}
	c.JSON(http.StatusCreated,"User Updated Successfully")
}

func DeleteUser(c * gin.Context){
	id := c.Param("id")
    _,err := db.DB.Exec("delete from users where id = ?",id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Delete failed"})
		return
	}
	c.JSON(http.StatusCreated,"User deleted Successfully")
}
