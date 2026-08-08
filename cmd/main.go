package main

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(".env"); err != nil {
		log.Printf("warning: no .env file found: %v", err)
	}
	addr := os.Getenv("GRPC_PORT")
	if addr == "" {
		addr = "50051"
	}

	app := &app{
		addr: ":" + addr,
	}

	app.run()
}
