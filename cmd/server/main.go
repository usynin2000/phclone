package main

import (
	"log"
	"fmt"
	"phclone/internal/database"
)

func main() {
	db, err := database.New("./app.db")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Databse is initialized")
	defer db.Close()
}