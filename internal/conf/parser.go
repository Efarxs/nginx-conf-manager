package conf

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var (
	reUpstreamBlock = regexp.MustCompile(`upstream\s+(\w+)\s*\{([^}]+)\}`)
	reServerInUp    = regexp.MustCompile(`server\s+([\d.:a-zA-Z-]+)`)
	reServerBlock   = regexp.MustCompile(`server\s*\{([^}]+(?:\{[^}]*\}[^}]*)*)\}`)
	reListen        = regexp.MustCompile(`listen\s+(\d+)`)
	reGrpcPass      = regexp.MustCompile(`grpc_pass\s+grpc://(\w+)`)
	reProxyPass     = regexp.MustCompile(`proxy_pass\s+http://(\w+)`)
	reGrpcHeader    = regexp.MustCompile(`grpc_set_header\s+(\S+)\s+([^;]+)`)
	reProxyHeader   = regexp.MustCompile(`proxy_set_header\s+(\S+)\s+([^;]+)`)
)

var standardHeaders = map[string]bool{
	"Host":         true,
	"X-Real-IP":    true,
	"X-Request-ID": true,
}

func ParseConfFile(path string) (*NginxConf, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	content := string(data)
	filename := filepath.Base(path)

	conf := &NginxConf{
		Filename: filename,
		Raw:      content,
	}

	// Parse all upstream blocks
	upstreamMap := make(map[string]string)
	for _, m := range reUpstreamBlock.FindAllStringSubmatch(content, -1) {
		name := m[1]
		body := m[2]
		if sm := reServerInUp.FindStringSubmatch(body); len(sm) > 1 {
			upstreamMap[name] = sm[1]
		}
	}

	// Parse all server blocks
	for _, m := range reServerBlock.FindAllStringSubmatch(content, -1) {
		body := m[1]
		entry := NginxEntry{
			Headers: make(map[string]string),
		}

		if gm := reGrpcPass.FindStringSubmatch(body); len(gm) > 1 {
			entry.Protocol = "grpc"
			entry.Upstream = gm[1]
		} else if pm := reProxyPass.FindStringSubmatch(body); len(pm) > 1 {
			entry.Protocol = "http"
			entry.Upstream = pm[1]
		} else {
			continue
		}

		entry.Server = upstreamMap[entry.Upstream]

		if lm := reListen.FindStringSubmatch(body); len(lm) > 1 {
			fmt.Sscanf(lm[1], "%d", &entry.Listen)
		}

		var headerRe *regexp.Regexp
		if entry.Protocol == "grpc" {
			headerRe = reGrpcHeader
		} else {
			headerRe = reProxyHeader
		}
		for _, hm := range headerRe.FindAllStringSubmatch(body, -1) {
			if len(hm) > 2 && !standardHeaders[hm[1]] {
				entry.Headers[hm[1]] = strings.TrimSpace(hm[2])
			}
		}

		conf.Entries = append(conf.Entries, entry)
	}

	return conf, nil
}

func ListConfFiles(confDir string) ([]*NginxConf, error) {
	matches, err := filepath.Glob(filepath.Join(confDir, "*.conf"))
	if err != nil {
		return nil, err
	}

	var confs []*NginxConf
	for _, path := range matches {
		conf, err := ParseConfFile(path)
		if err != nil {
			continue
		}
		confs = append(confs, conf)
	}
	return confs, nil
}

func GetAllPorts(confs []*NginxConf, excludeFilename string) map[int]string {
	ports := make(map[int]string)
	for _, conf := range confs {
		if conf.Filename == excludeFilename {
			continue
		}
		for _, entry := range conf.Entries {
			if entry.Listen > 0 {
				ports[entry.Listen] = conf.Filename
			}
		}
	}
	return ports
}
