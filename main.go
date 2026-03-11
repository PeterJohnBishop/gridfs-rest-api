package main

import (
	"fmt"
	"gridfs-rest-api/server"
	"log"

	"github.com/joho/godotenv"
)

func main() {
	fmt.Println("hella world")
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}
	server.ServeGin()
}
