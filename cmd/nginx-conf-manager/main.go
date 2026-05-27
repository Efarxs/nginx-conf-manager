package main

import (
	"embed"
	"io/fs"
	"log"
	"net/http"

	"nginx-conf-manager/internal/conf"
	"nginx-conf-manager/internal/nginx"

	"github.com/gin-gonic/gin"
)

//go:embed templates/*.tmpl
var templateFS embed.FS

//go:embed web/*
var webFS embed.FS

func main() {
	cfg := conf.LoadConfig()
	conf.InitTemplates(templateFS)

	gin.SetMode(gin.ReleaseMode)
	r := gin.Default()

	api := r.Group("/api")
	{
		api.GET("/confs", nginx.ListConfs(cfg.ConfDir))
		api.GET("/confs/:filename", nginx.GetConf(cfg.ConfDir))
		api.POST("/confs", nginx.CreateConf(cfg.ConfDir, cfg.NginxBin))
		api.PUT("/confs/:filename", nginx.UpdateConf(cfg.ConfDir, cfg.NginxBin))
		api.DELETE("/confs/:filename", nginx.DeleteConf(cfg.ConfDir, cfg.NginxBin))
		api.POST("/reload", nginx.ManualReload(cfg.NginxBin))
		api.POST("/nginx/start", nginx.StartHandler(cfg.NginxBin))
		api.POST("/nginx/stop", nginx.StopHandler())
		api.GET("/nginx/status", nginx.StatusHandler())
		api.GET("/nginx/logs", nginx.LogsHandler())
	}

	sub, _ := fs.Sub(webFS, "web")
	r.NoRoute(gin.WrapH(http.FileServer(http.FS(sub))))

	log.Printf("nginx-conf-manager starting on %s", cfg.Listen)
	log.Printf("conf directory: %s", cfg.ConfDir)
	if err := r.Run(cfg.Listen); err != nil {
		log.Fatal(err)
	}
}
