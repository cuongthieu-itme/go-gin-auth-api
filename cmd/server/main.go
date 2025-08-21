package main

import (
	"github.com/yourusername/go-gin-auth-api/config"
	"github.com/yourusername/go-gin-auth-api/delivery"
)

func main() {
	cfg := config.LoadConfig()
	delivery.StartServer(cfg)
}
