# nginx-conf-manager

一个基于 Go 的 Nginx 反向代理配置文件管理工具，提供 REST API 和 Web UI，支持对 `.conf` 配置文件的增删改查，以及 Nginx 进程的启动、停止、重载和状态查看。

## 功能特性

- **配置管理**：创建、读取、更新、删除 Nginx 反向代理配置文件
- **协议支持**：同时支持 gRPC 和 HTTP 反向代理配置
- **Nginx 进程管理**：启动、停止、重载 Nginx，实时查看运行状态
- **Web UI**：内嵌浏览器管理界面，开箱即用
- **跨平台**：支持 Windows、macOS、Linux 进程管理
- **自动重载**：配置变更后自动重载 Nginx

## 项目结构

```
.
├── cmd/
│   ├── nginx-conf-manager/     # 主程序（Web 服务器）
│   │   ├── main.go
│   │   ├── templates/          # Nginx 配置模板
│   │   └── web/                # 内嵌 Web UI
│   ├── nginx-start/            # CLI：启动 Nginx
│   ├── nginx-stop/             # CLI：停止 Nginx
│   ├── nginx-reload/           # CLI：重载 Nginx
│   └── nginx-status/           # CLI：查看 Nginx 状态
├── internal/
│   ├── conf/                   # 配置解析与生成
│   │   ├── model.go            # 数据模型
│   │   ├── config.go           # 配置加载
│   │   ├── parser.go           # 配置文件解析
│   │   └── generator.go        # 配置文件生成
│   └── nginx/                  # Nginx 进程管理
│       ├── proc.go             # 进程管理接口
│       ├── proc_windows.go     # Windows 实现
│       ├── proc_darwin.go      # macOS 实现
│       ├── proc_linux.go       # Linux 实现
│       ├── nginx.go            # 核心逻辑
│       └── handler.go          # HTTP 接口处理
├── config.yaml                 # 运行时配置
├── go.mod
└── go.sum
```

## 快速开始

### 环境要求

- Go 1.21+
- Nginx

### 配置

编辑 `config.yaml`：

```yaml
conf_dir: /etc/nginx/conf.d    # Nginx 配置文件目录
listen: ":8080"                 # Web 服务监听地址
nginx_bin: /usr/sbin/nginx      # Nginx 可执行文件路径
```

也可以通过环境变量覆盖：

| 配置项 | 环境变量 | 默认值 |
|--------|----------|--------|
| `conf_dir` | `NGINX_CONF_DIR` | `./conf.d` |
| `listen` | `LISTEN_ADDR` | `:8080` |
| `nginx_bin` | `NGINX_BIN` | `nginx` |

### 构建

```bash
# 构建主程序
go build -o nginx-conf-manager ./cmd/nginx-conf-manager

# 构建 CLI 工具
go build -o bin/nginx-start  ./cmd/nginx-start
go build -o bin/nginx-stop   ./cmd/nginx-stop
go build -o bin/nginx-reload ./cmd/nginx-reload
go build -o bin/nginx-status ./cmd/nginx-status
```

### 运行

```bash
./nginx-conf-manager
```

启动后访问 http://localhost:8080 即可使用 Web 管理界面。

## API 接口

所有接口统一返回格式：

```json
{"code": 0, "message": "ok", "data": ...}
```

### 配置管理

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/api/confs` | 获取所有配置文件列表 |
| GET | `/api/confs/:filename` | 获取单个配置文件详情 |
| POST | `/api/confs` | 创建新配置文件 |
| PUT | `/api/confs/:filename` | 更新配置文件 |
| DELETE | `/api/confs/:filename` | 删除配置文件 |

### Nginx 进程管理

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | `/api/nginx/start` | 启动 Nginx |
| POST | `/api/nginx/stop` | 停止 Nginx |
| POST | `/api/reload` | 重载 Nginx（测试配置 → 停止 → 启动） |
| GET | `/api/nginx/status` | 获取运行状态 |
| GET | `/api/nginx/logs` | 获取操作日志（最近 100 条） |

## Web UI

- **配置管理页** (`/`)：查看、创建、编辑、删除 Nginx 配置文件，支持 gRPC/HTTP 协议切换
- **状态监控页** (`/status.html`)：查看 Nginx 运行状态，执行启动/重载/停止操作，实时查看操作日志

## 依赖

- [Gin](https://github.com/gin-gonic/gin) — HTTP Web 框架
- [yaml.v3](https://pkg.go.dev/gopkg.in/yaml.v3) — YAML 配置解析

## License

MIT
