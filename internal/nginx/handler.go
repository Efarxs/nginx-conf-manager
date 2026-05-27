package nginx

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"nginx-conf-manager/internal/conf"

	"github.com/gin-gonic/gin"
)

var validName = regexp.MustCompile(`^[a-zA-Z0-9_-]+$`)

func respondOK(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, conf.APIResponse{Code: 0, Message: "ok", Data: data})
}

func respondErr(c *gin.Context, status int, msg string) {
	c.JSON(status, conf.APIResponse{Code: 1, Message: msg})
}

func ListConfs(confDir string) gin.HandlerFunc {
	return func(c *gin.Context) {
		confs, err := conf.ListConfFiles(confDir)
		if err != nil {
			respondErr(c, 500, "failed to list conf files: "+err.Error())
			return
		}
		for _, cf := range confs {
			cf.Raw = ""
		}
		respondOK(c, confs)
	}
}

func GetConf(confDir string) gin.HandlerFunc {
	return func(c *gin.Context) {
		filename := c.Param("filename")
		if !strings.HasSuffix(filename, ".conf") {
			filename += ".conf"
		}
		path := filepath.Join(confDir, filename)
		cf, err := conf.ParseConfFile(path)
		if err != nil {
			respondErr(c, 404, "conf file not found")
			return
		}
		respondOK(c, cf)
	}
}

func validateEntry(entry *conf.NginxEntry, idx int) string {
	prefix := fmt.Sprintf("entry[%d]: ", idx)
	if entry.Protocol != "grpc" && entry.Protocol != "http" {
		return prefix + "protocol must be 'grpc' or 'http'"
	}
	if entry.Upstream == "" {
		return prefix + "upstream name is required"
	}
	if !strings.Contains(entry.Server, ":") {
		return prefix + "server must be in host:port format"
	}
	if entry.Listen < 1 || entry.Listen > 65535 {
		return prefix + "listen port must be between 1 and 65535"
	}
	return ""
}

func checkPortConflict(entries []conf.NginxEntry, confDir string, excludeFilename string) error {
	seen := make(map[int]bool)
	for _, e := range entries {
		if seen[e.Listen] {
			return fmt.Errorf("duplicate listen port %d within the same conf", e.Listen)
		}
		seen[e.Listen] = true
	}

	allConfs, err := conf.ListConfFiles(confDir)
	if err != nil {
		return nil
	}
	existingPorts := conf.GetAllPorts(allConfs, excludeFilename)
	for _, e := range entries {
		if owner, ok := existingPorts[e.Listen]; ok {
			return fmt.Errorf("port %d is already used by %s", e.Listen, owner)
		}
	}
	return nil
}

func CreateConf(confDir, nginxBin string) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req conf.CreateConfRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			respondErr(c, 400, "invalid request body")
			return
		}

		if !validName.MatchString(req.Name) {
			respondErr(c, 400, "name must only contain letters, digits, hyphens and underscores")
			return
		}
		if len(req.Entries) == 0 {
			respondErr(c, 400, "at least one entry is required")
			return
		}
		for i, e := range req.Entries {
			if msg := validateEntry(&e, i); msg != "" {
				respondErr(c, 400, msg)
				return
			}
		}

		filename := req.Name + ".conf"
		path := filepath.Join(confDir, filename)
		if _, err := os.Stat(path); err == nil {
			respondErr(c, 409, "conf file already exists")
			return
		}

		if err := checkPortConflict(req.Entries, confDir, ""); err != nil {
			respondErr(c, 409, err.Error())
			return
		}

		cf := &conf.NginxConf{
			Filename: filename,
			Entries:  req.Entries,
		}
		for i := range cf.Entries {
			if cf.Entries[i].Headers == nil {
				cf.Entries[i].Headers = make(map[string]string)
			}
		}

		data, err := conf.Generate(cf)
		if err != nil {
			respondErr(c, 500, "failed to generate conf: "+err.Error())
			return
		}

		os.MkdirAll(confDir, 0755)
		if err := os.WriteFile(path, data, 0644); err != nil {
			respondErr(c, 500, "failed to write conf file: "+err.Error())
			return
		}

		info("conf created: " + filename + ", reloading in background...")
		ReloadAsync(nginxBin)
		respondOK(c, cf)
	}
}

func UpdateConf(confDir, nginxBin string) gin.HandlerFunc {
	return func(c *gin.Context) {
		filename := c.Param("filename")
		if !strings.HasSuffix(filename, ".conf") {
			filename += ".conf"
		}
		path := filepath.Join(confDir, filename)

		if _, err := os.Stat(path); os.IsNotExist(err) {
			respondErr(c, 404, "conf file not found")
			return
		}

		var req conf.CreateConfRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			respondErr(c, 400, "invalid request body")
			return
		}
		if len(req.Entries) == 0 {
			respondErr(c, 400, "at least one entry is required")
			return
		}
		for i, e := range req.Entries {
			if msg := validateEntry(&e, i); msg != "" {
				respondErr(c, 400, msg)
				return
			}
		}
		if err := checkPortConflict(req.Entries, confDir, filename); err != nil {
			respondErr(c, 409, err.Error())
			return
		}

		cf := &conf.NginxConf{
			Filename: filename,
			Entries:  req.Entries,
		}
		for i := range cf.Entries {
			if cf.Entries[i].Headers == nil {
				cf.Entries[i].Headers = make(map[string]string)
			}
		}

		data, err := conf.Generate(cf)
		if err != nil {
			respondErr(c, 500, "failed to generate conf: "+err.Error())
			return
		}
		if err := os.WriteFile(path, data, 0644); err != nil {
			respondErr(c, 500, "failed to write conf file: "+err.Error())
			return
		}

		info("conf updated: " + filename + ", reloading in background...")
		ReloadAsync(nginxBin)
		respondOK(c, cf)
	}
}

func DeleteConf(confDir, nginxBin string) gin.HandlerFunc {
	return func(c *gin.Context) {
		filename := c.Param("filename")
		if !strings.HasSuffix(filename, ".conf") {
			filename += ".conf"
		}
		path := filepath.Join(confDir, filename)

		if _, err := os.Stat(path); os.IsNotExist(err) {
			respondErr(c, 404, "conf file not found")
			return
		}

		if err := os.Remove(path); err != nil {
			respondErr(c, 500, "failed to delete conf file: "+err.Error())
			return
		}

		info("conf deleted: " + filename + ", reloading in background...")
		ReloadAsync(nginxBin)
		respondOK(c, gin.H{"deleted": filename})
	}
}

func StatusHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		respondOK(c, gin.H{"status": Status()})
	}
}

func LogsHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		respondOK(c, LogBuffer.GetAll())
	}
}

func ManualReload(nginxBin string) gin.HandlerFunc {
	return func(c *gin.Context) {
		ReloadAsync(nginxBin)
		respondOK(c, gin.H{"message": "nginx reload started in background"})
	}
}

func StartHandler(nginxBin string) gin.HandlerFunc {
	return func(c *gin.Context) {
		go func() { Start(nginxBin) }()
		respondOK(c, gin.H{"message": "nginx start triggered"})
	}
}

func StopHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		go func() { Stop() }()
		respondOK(c, gin.H{"message": "nginx stop triggered"})
	}
}
