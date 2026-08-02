package main

import (
	"log"
	"pii-gateway/internal/server"
)

func main() {
	if err := server.ServerStart(":8080"); err != nil {
		log.Fatalf("Ошибка при запуске %v", err)
	}
}
