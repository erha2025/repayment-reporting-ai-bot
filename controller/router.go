package controller

import (
	"os"
	"path/filepath"

	"github.com/gin-gonic/gin"
)

// SetupRouter 配置路由
func SetupRouter() *gin.Engine {
	r := gin.Default()

	// 静态文件服务
	staticDir := "static"
	absPath, err := filepath.Abs(staticDir)
	if err != nil {
		panic(err)
	}

	if _, err := os.Stat(absPath); os.IsNotExist(err) {
		panic("static directory does not exist")
	}

	// 访问根路径时返回 index.html
	r.GET("/", func(c *gin.Context) {
		c.File(filepath.Join(absPath, "index.html"))
	})

	// 其他静态文件的访问
	r.Static("/static", absPath)

	// API 路由
	r.GET("/api/ping", Ping)
	r.POST("/api/chat", Chat)

	r.POST("/test/chat_agent", TestChatAgent)

	return r
}
