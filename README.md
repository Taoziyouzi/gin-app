# Gin 全栈小服务示例

一个可直接运行的全栈小服务：Go + Gin 后端提供两个 HTTP 接口，并通过 Go embed 把前端测试页嵌入二进制，访问根路径即可打开网页。后端已开启 CORS，允许跨域访问。

## 目录结构

```
├── backend/
│   ├── go.mod      # Go 模块定义
│   ├── index.html  # 纯 HTML+JS 测试页面（嵌入后端二进制）
│   └── main.go     # Gin 服务入口
└── README.md       # 本说明文档
```

## 启动方法

进入 `backend/` 目录，安装依赖并运行：

```bash
cd backend
go mod tidy
go run .
```

服务启动后会监听 `8080` 端口（日志中可见 `Listening and serving HTTP on :8080`）。

然后浏览器打开 http://127.0.0.1:8080/ 即可看到前端测试页，无需单独启动前端服务器。页面上可填写后端地址（默认 `http://127.0.0.1:8080`）和 `name`，点击按钮即可查看请求地址与返回的 JSON。

## 接口说明

### 前端页面

- **请求**：`GET /`
- **返回**：前端测试页 HTML

### 健康检查

- **请求**：`GET /health`
- **返回**：`{"status":"ok"}`
- **示例**：

```bash
curl http://127.0.0.1:8080/health
# {"status":"ok"}
```

### 问候接口

- **请求**：`GET /api/v1/hello?name=Tao`
- **参数**：`name`（可选，缺省为 `World`）
- **返回**：`{"message":"Hello, Tao!"}`
- **示例**：

```bash
curl "http://127.0.0.1:8080/api/v1/hello?name=Tao"
# {"message":"Hello, Tao!"}

curl "http://127.0.0.1:8080/api/v1/hello"
# {"message":"Hello, World!"}
```

## CORS

后端在 `main.go` 中通过 `corsMiddleware()` 中间件允许任意来源（`Access-Control-Allow-Origin: *`）、常见 HTTP 方法以及 `Content-Type` / `Authorization` 请求头，并对 `OPTIONS` 预检请求直接返回 `204`，从而支持前端跨域调用。
