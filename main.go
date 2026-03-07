package main

import (
	"log"

	"module1/pkg/db"
	"module1/pkg/server"

	_ "modernc.org/sqlite"
)

func main() {
	// создаём/открываем базу данных
	err := db.Init("scheduler.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.CloseConnect()

	server.Run()
}
