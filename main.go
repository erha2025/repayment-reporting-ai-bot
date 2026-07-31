package main

import (
	"flag"
	"fmt"
	"log"
	"repayment/controller"
	"repayment/etc"
)

func main() {
	// 定义配置文件路径 flag
	configPath := flag.String("config", "conf/config.yaml", "配置文件路径")
	flag.Parse()

	// 加载配置
	var err error
	etc.GlobalConfig, err = etc.LoadConfig(*configPath)
	if err != nil {
		log.Fatalf("加载配置失败: %v", err)
	}

	fmt.Printf("使用配置文件: %s\n", *configPath)
	fmt.Printf("服务器地址: %s\n", etc.GlobalConfig.GetListenAddress())

	// 配置路由
	r := controller.SetupRouter()

	// 使用配置中的端口启动服务
	if err := r.Run(etc.GlobalConfig.GetListenAddress()); err != nil {
		log.Fatalf("启动服务失败: %v", err)
	}
}
