package conf

// NginxEntry represents one server block (upstream + server pair)
type NginxEntry struct {
	Protocol string            `json:"protocol"` // "grpc" or "http"
	Upstream string            `json:"upstream"` // e.g. "dict_rpc"
	Server   string            `json:"server"`   // e.g. "39.108.91.142:2505"
	Listen   int               `json:"listen"`   // e.g. 12505
	Headers  map[string]string `json:"headers"`  // custom metadata
}

// NginxConf represents one .conf file containing multiple entries
type NginxConf struct {
	Filename string       `json:"filename"` // e.g. "go-service-rpc.conf"
	Entries  []NginxEntry `json:"entries"`
	Raw      string       `json:"raw,omitempty"`
}

// CreateConfRequest is the JSON body for creating/updating a conf
type CreateConfRequest struct {
	Name    string       `json:"name"`    // filename prefix: {name}.conf
	Entries []NginxEntry `json:"entries"` // all server blocks
}

// AppConfig holds the application configuration
type AppConfig struct {
	ConfDir  string `yaml:"conf_dir"`
	Listen   string `yaml:"listen"`
	NginxBin string `yaml:"nginx_bin"`
}

type APIResponse struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}
