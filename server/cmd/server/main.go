package main

import (
	"fmt"
	"log"

	"freedom/server/internal/config"
	"freedom/server/internal/network"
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

func startServer(cfg config.ServerConfig) error {
	fmt.Printf("Starting server on port %d ... \n", cfg.Port)
	listener, err := network.ListenTCP(cfg.Port)
	if err != nil {
		return err
	}
	defer listener.Close()
	fmt.Printf("Listening on %s\n", listener.Addr())
	for {
		conn, err := listener.Accept()
		if err != nil {
			return err
		}
		network.HandleConnection(conn)
	}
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
	err = startServer(cfg)
	if err != nil {
		log.Fatal(err)
	}

}
