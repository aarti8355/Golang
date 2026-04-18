package db

import("database/sql"
	"fmt"
	_ "github.com/go-sql-driver/mysql" // MySQL driver
	"time"
)

var DB *sql.DB
func Connection(){
	fmt.Println("inside db connection")
	sqlString:= "root:Kira@8355@tcp(127.0.0.1)/crud_db"
	var err error
	fmt.Println("sqlString is",sqlString)
	DB,err = sql.Open("mysql",sqlString)
	if err != nil{
		panic(err.Error())
	}
	DB.SetMaxOpenConns(10)
	DB.SetMaxIdleConns(5)
	DB.SetConnMaxLifetime(time.Hour)
	if err = DB.Ping(); err != nil{
		panic(err.Error())
	}
	fmt.Println("Sucessfully connected to Mysql")
}