package main

import (
	"os"
	"path/filepath"
	"repayment/controller"

	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()

	// 静态文件服务
	staticDir := "static"
	// 获取当前工作目录的绝对路径
	absPath, err := filepath.Abs(staticDir)
	if err != nil {
		panic(err)
	}

	// 检查 static 目录是否存在
	if _, err := os.Stat(absPath); os.IsNotExist(err) {
		panic("static directory does not exist")
	}

	// 访问根路径时返回 index.html
	r.GET("/", func(c *gin.Context) {
		c.File(filepath.Join(absPath, "index.html"))
	})

	// 其他静态文件的访问（如 /style.css, /js/app.js 等）
	r.Static("/static", absPath)

	// API 路由
	r.GET("/api/ping", controller.Ping)
	r.POST("/api/chat", controller.Chat)

	r.Run(":8081")
}
