package database

import (
	"database/sql"
	"fmt"

	_ "github.com/go-sql-driver/mysql"
)

var connection string

func init() {
	connection = "mysql"
}

func InitDatabase() *sql.DB {
	db, err := sql.Open(connection, "root:Dewi@2004@tcp(localhost:3306)/belajar_golang")
	if err != nil {
		panic(err)
	}

	if err := db.Ping(); err != nil {
		panic(err)
	}

	fmt.Println("Successfully connected!")

	return db
}
