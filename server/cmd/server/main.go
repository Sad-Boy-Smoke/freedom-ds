package main

import "fmt"

const (
	appVersion = "0.0.0"
	appName    = "Freedom Server"
)

type ServerConfig struct {
	Name        string
	Port        uint16
	MaxUsers    int
	AllowGuests bool
}

func printBanner() {
	fmt.Println("================================")
	fmt.Printf("      %s\n", appName)
	fmt.Printf("      Version %s\n", appVersion)
	fmt.Println("================================")
}

func startServer(cfg ServerConfig) {
	fmt.Printf("Starting server on port %d ... \n", cfg.Port)
}

func printServerConfig(cfg ServerConfig) {
	fmt.Printf("Server Name: %s\n", cfg.Name)
	fmt.Printf("Port: %d\n", cfg.Port)
	fmt.Printf("User limit: %d\n", cfg.MaxUsers)
	fmt.Printf("Accept guests %t\n", cfg.AllowGuests)
}

func defaultConfig() ServerConfig {
	return ServerConfig{
		Name:        "Freedom Server",
		Port:        8080,
		MaxUsers:    2,
		AllowGuests: true,
	}
}

func main() {
	cfg := defaultConfig()
	printBanner()
	printServerConfig(cfg)
	startServer(cfg)
	fmt.Printf("%+v\n", cfg)
}
