package main

import (
	"log"
	"devil-wheel/router"
	"github.com/gin-gonic/gin"
)

func main() {
	// 设置运行模式
	gin.SetMode(gin.ReleaseMode)

	// 创建Gin引擎
	r := gin.Default()

	// 设置静态文件服务
	r.Static("/static", "./static")

	// 设置路由
	router.SetupRouter(r)

	// 启动服务器
	log.Println("========================================")
	log.Println("  恶魔轮盘 (Devil Wheel) 服务器启动成功!")
	log.Println("  访问地址: http://localhost:8080")
	log.Println("========================================")

	if err := r.Run(":8080"); err != nil {
		log.Fatal("服务器启动失败:", err)
	}
}
