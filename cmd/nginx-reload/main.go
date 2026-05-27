package main

import (
	"fmt"
	"log"

	"nginx-conf-manager/internal/conf"
	"nginx-conf-manager/internal/nginx"
)

func main() {
	cfg := conf.LoadConfig()
	fmt.Printf("nginx binary: %s\n", cfg.NginxBin)

	msg, err := nginx.Reload(cfg.NginxBin)
	if err != nil {
		log.Fatalf("Error: %v", err)
	}
	fmt.Println(msg)
}
