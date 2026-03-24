# Antigravity2API

> 🚀 将 Antigravity 模型转换为 OpenAI / Gemini / Claude 兼容 API，支持多凭据轮询与自动重试

## ✨ 特性

- **多协议兼容** — 同时提供 OpenAI Chat Completions、Claude Messages、Gemini 格式的 API 端点
- **多凭据管理** — 支持 Antigravity OAuth、Gemini API Key、Claude API Key、Codex API Key、OpenAI 兼容提供商
- **智能路由** — Round-robin / Fill-first 凭据轮询策略，自动重试与配额冷却
- **多种存储后端** — 本地文件、PostgreSQL、Git 仓库、S3 兼容对象存储
- **管理面板** — 内置 Web 管理界面，支持配置热更新、凭据管理、用量统计
- **云部署模式** — `DEPLOY=cloud` 模式，配置下发前自动待命
- **流式传输** — SSE 流式响应，支持 keep-alive 心跳
- **安全特性** — TLS/HTTPS、API Key 认证、bcrypt 管理密钥、非 root 容器运行

## 📋 快速开始

### 方式一：Docker Compose（推荐）

```bash
# 1. 复制示例配置
cp config.example.yaml config.yaml

# 2. 编辑配置 (修改 port、api-keys 等)
vim config.yaml

# 3. 启动服务
docker compose up -d

# 4. 查看日志
docker compose logs -f
```

### 方式二：Docker 单独运行

```bash
# 构建镜像
docker build -t antigravity2api .

# 运行容器
docker run -d \
  --name antigravity2api \
  -p 8080:8080 \
  -v $(pwd)/config.yaml:/app/config.yaml:ro \
  -v $(pwd)/auths:/app/auths \
  antigravity2api
```

### 方式三：从源码编译

```bash
# 编译后端
go build -o antigravity2api ./cmd/server

# 编译前端 (可选，用于管理面板)
cd frontend && npm ci && npm run build && cd ..
cp -r frontend/dist static

# 运行
cp config.example.yaml config.yaml
./antigravity2api
```

## ⚙️ 配置

### 配置文件 (`config.yaml`)

详细示例参见 [`config.example.yaml`](config.example.yaml)。核心配置项：

| 配置项 | 类型 | 默认值 | 说明 |
|-------|------|-------|------|
| `port` | int | — | 服务端口 |
| `host` | string | `""` | 绑定地址，留空绑定所有接口 |
| `auth-dir` | string | `"auths"` | OAuth 凭据文件目录 |
| `api-keys` | string[] | — | 客户端认证密钥 |
| `proxy-url` | string | — | 全局出站代理 |
| `debug` | bool | `false` | 调试模式 |
| `request-retry` | int | `0` | 请求失败重试次数 |
| `request-log` | bool | `false` | 请求日志 |

### 环境变量

| 变量 | 说明 |
|------|------|
| `DEPLOY=cloud` | 云部署模式，无配置文件时自动待命 |
| `MANAGEMENT_PASSWORD` | 管理 API 密钥（覆盖配置文件） |
| `WRITABLE_PATH` | 可写数据目录 |
| `PGSTORE_DSN` | PostgreSQL 连接串 |
| `PGSTORE_SCHEMA` | PostgreSQL schema 名 |
| `GITSTORE_GIT_URL` | Git 仓库 URL |
| `GITSTORE_GIT_USERNAME` | Git 用户名 |
| `GITSTORE_GIT_TOKEN` | Git 访问令牌 |
| `OBJECTSTORE_ENDPOINT` | S3 兼容对象存储端点 |
| `OBJECTSTORE_ACCESS_KEY` | S3 Access Key |
| `OBJECTSTORE_SECRET_KEY` | S3 Secret Key |
| `OBJECTSTORE_BUCKET` | S3 Bucket 名称 |

## 🔌 API 端点

### OpenAI 兼容

```
GET  /v1/models              # 模型列表
POST /v1/chat/completions     # 聊天补全
POST /v1/completions          # 文本补全
```

### Claude 兼容

```
POST /v1/messages             # Claude Messages API
```

### 管理 API

> 需配置 `remote-management.secret-key` 或设置 `MANAGEMENT_PASSWORD` 环境变量

```
GET/PUT /v0/management/config           # 配置管理
GET     /v0/management/usage            # 用量统计
GET     /v0/management/auth-files       # 凭据文件管理
GET     /v0/management/logs             # 日志查询
...
```

### 认证方式

在请求头中携带 API Key：

```bash
curl http://localhost:8080/v1/chat/completions \
  -H "Authorization: Bearer your-api-key" \
  -H "Content-Type: application/json" \
  -d '{
    "model": "gemini-2.5-pro",
    "messages": [{"role": "user", "content": "Hello!"}],
    "stream": true
  }'
```

## 🗄️ 存储后端

| 后端 | 触发条件 | 适用场景 |
|------|---------|---------|
| **本地文件** | 默认 | 单机部署 |
| **PostgreSQL** | `PGSTORE_DSN` | 多实例共享凭据 |
| **Git 仓库** | `GITSTORE_GIT_URL` | 版本化凭据管理 |
| **S3 对象存储** | `OBJECTSTORE_ENDPOINT` | 云端共享存储 |

优先级：PostgreSQL > S3 > Git > 本地文件

## 🐳 Docker 部署详情

### 构建参数

```bash
docker build \
  --build-arg VERSION=1.0.0 \
  --build-arg COMMIT=$(git rev-parse --short HEAD) \
  --build-arg BUILD_DATE=$(date -u +%Y-%m-%dT%H:%M:%SZ) \
  -t antigravity2api .
```

### 数据持久化

| 容器路径 | 说明 | 推荐挂载 |
|---------|------|---------|
| `/app/config.yaml` | 配置文件 | 只读挂载 |
| `/app/auths/` | OAuth 凭据 | 读写挂载 |
| `/app/logs/` | 日志文件 | 读写挂载 |

### 安全特性

- 非 root 用户运行 (`app:app`)
- 关闭 CGO，静态链接二进制
- 内置健康检查端点
- 仅暴露必要端口

## 📝 开发

```bash
# 运行测试
go test ./...

# 本地开发 (热重载前端)
cd frontend && npm run dev

# 格式化
cd frontend && npm run format
```

## 📄 许可证

本项目基于 MIT 许可证开源。
