package main

import (
	"fmt"
	"log"

	"freedom/server/internal/config"
)

const (
	appVersion = "0.0.0"
	appName    = "Freedom Server"
	configPath = "config.json"
)

func printBanner() {
	fmt.Println("================================")
	fmt.Printf("      %s\n", appName)
	fmt.Printf("      Version %s\n", appVersion)
	fmt.Println("================================")
}

func startServer(cfg config.ServerConfig) {
	fmt.Printf("Starting server on port %d ... \n", cfg.Port)
}

func printServerConfig(cfg config.ServerConfig) {
	fmt.Printf("Server Name: %s\n", cfg.Name)
	fmt.Printf("Port: %d\n", cfg.Port)
	fmt.Printf("User limit: %d\n", cfg.MaxUsers)
	fmt.Printf("Accept guests %t\n", cfg.AllowGuests)
}

func main() {
	printBanner()
	cfg, err := config.LoadOrCreate(configPath)
	if err != nil {
		log.Fatalf("Configuration error: %v\n", err)
	}
	err = config.Validate(cfg)
	if err != nil {
		log.Fatalf("Configuration error: %v", err)
	}
	printServerConfig(cfg)
	startServer(cfg)

}
