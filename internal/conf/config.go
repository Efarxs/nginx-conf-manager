package conf

import (
	"os"

	"gopkg.in/yaml.v3"
)

func LoadConfig() *AppConfig {
	cfg := &AppConfig{
		ConfDir:  "./conf.d",
		Listen:   ":8080",
		NginxBin: "nginx",
	}

	if data, err := os.ReadFile("config.yaml"); err == nil {
		yaml.Unmarshal(data, cfg)
	}

	if v := os.Getenv("NGINX_CONF_DIR"); v != "" {
		cfg.ConfDir = v
	}
	if v := os.Getenv("LISTEN_ADDR"); v != "" {
		cfg.Listen = v
	}
	if v := os.Getenv("NGINX_BIN"); v != "" {
		cfg.NginxBin = v
	}

	return cfg
}
