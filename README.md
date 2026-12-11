# Gin 全栈小服务示例

一个可直接运行的全栈小服务：Go + Gin 后端提供两个 HTTP 接口，纯 HTML+JS 前端页面用于测试调用。后端已开启 CORS，允许前端跨域访问。

## 目录结构

```

├── backend/
│   ├── go.mod      # Go 模块定义
│   └── main.go     # Gin 服务入口
├── frontend/
│   └── index.html  # 纯 HTML+JS 测试页面
└── README.md       # 本说明文档
```

## 启动方法

### 1. 启动后端

进入 `backend/` 目录，安装依赖并运行：

```bash
cd backend
go mod tidy
go run .
```

服务启动后会监听 `8080` 端口（日志中可见 `Listening and serving HTTP on :8080`）。

### 2. 打开前端测试页

有两种方式：

- **方式一（推荐）**：直接用浏览器打开 `frontend/index.html` 文件。
- **方式二**：在前端目录启动一个静态文件服务器，再访问 `http://127.0.0.1:8000`：

```bash
cd frontend
python3 -m http.server 8000
```

页面上可填写后端地址（默认 `http://127.0.0.1:8080`）和 `name`，点击按钮即可查看请求地址与返回的 JSON。

> 说明：因为后端开启了 CORS，所以无论是以 `file://` 直接打开、还是通过静态服务器访问前端页面，都能正常跨域调用后端接口。

## 接口说明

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
