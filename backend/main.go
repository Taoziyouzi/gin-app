// 一个简单的 Gin 后端服务示例。
// 监听 8080 端口，提供健康检查接口和问候接口，并开启 CORS 允许前端跨域调用。
package main

import (
	_ "embed"
	"log"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

// indexHTML 通过 go:embed 嵌入前端页面，随二进制一起分发，运行时不依赖文件路径。
// 源文件保留在 frontend/index.html，此处 backend/index.html 需与其保持一致。
//
//go:embed index.html
var indexHTML []byte

// corsMiddleware 是一个简易的 CORS 中间件。
// 它在响应头中写入允许跨域的来源、方法和请求头，
// 并对浏览器的 OPTIONS 预检请求直接返回 204，放行后续的真实请求。
func corsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 允许任意来源访问（本地前端页面、file:// 或http://localhost 都能调用）
		c.Header("Access-Control-Allow-Origin", "*")
		// 允许前端携带的请求方法
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		// 允许前端携带的请求头
		c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization")

		// 浏览器在真正请求前会先发 OPTIONS 预检请求，这里直接返回并终止后续处理
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		// 放行，交给后面的业务处理器
		c.Next()
	}
}

func main() {
	// 创建默认的 Gin 路由引擎（自带 Logger 和 Recovery 中间件）
	r := gin.Default()

	// 注册 CORS 中间件，使前端能够跨域调用本服务
	r.Use(corsMiddleware())

	// 前端页面：GET / 返回嵌入的前端测试页
	r.GET("/", func(c *gin.Context) {
		c.Data(http.StatusOK, "text/html; charset=utf-8", indexHTML)
	})

	// 健康检查接口：GET /health -> {"status":"ok"}
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	// 问候接口：GET /api/v1/hello?name=Tao -> {"message":"Hello, Tao!"}
	// 如果请求没有提供 name 参数或值为空/纯空白，则默认使用 "World"。
	r.GET("/api/v1/hello", func(c *gin.Context) {
		// 读取并修剪查询参数 name，空值时使用缺省值 "World"
		name := strings.TrimSpace(c.Query("name"))
		if name == "" {
			name = "World"
		}

		// 返回拼接好的 JSON 响应
		c.JSON(http.StatusOK, gin.H{"message": "Hello, " + name + "!"})
	})

	// 启动服务并监听 0.0.0.0:8080
	if err := r.Run(":8080"); err != nil {
		log.Fatal(err)
	}
}
