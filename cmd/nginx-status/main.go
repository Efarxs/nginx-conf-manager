package main

import (
	"fmt"

	"nginx-conf-manager/internal/conf"
	"nginx-conf-manager/internal/nginx"
)

func main() {
	conf.LoadConfig() // ensure config.yaml is loaded

	status := nginx.Status()
	fmt.Printf("nginx status: %s\n", status)
}
