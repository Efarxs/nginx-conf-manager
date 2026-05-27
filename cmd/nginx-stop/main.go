package main

import (
	"fmt"
	"log"

	"nginx-conf-manager/internal/conf"
	"nginx-conf-manager/internal/nginx"
)

func main() {
	conf.LoadConfig() // ensure config.yaml is loaded

	msg, err := nginx.Stop()
	if err != nil {
		log.Fatalf("Error: %v", err)
	}
	fmt.Println(msg)
}
