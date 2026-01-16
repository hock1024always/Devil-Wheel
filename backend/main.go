package main

import (
	"log"

	"devil-wheel/config"
	"devil-wheel/router"

	"github.com/gin-gonic/gin"
)

func main() {
	// 初始化配置
	config.InitConfig()

	// 初始化数据库（暂时注释掉，需要MySQL数据库）
	// config.InitDB()

	// 数据库迁移（暂时注释掉）
	// if err := models.AutoMigrate(); err != nil {
	//	log.Fatal("数据库迁移失败:", err)
	// }

	// 初始化道具配置（暂时注释掉）
	// service.InitItemConfig()

	// 创建Gin引擎
	r := gin.Default()

	// 设置静态文件服务
	r.Static("/static", "./static")

	// 设置路由
	router.SetupRouter(r)

	// 启动服务器
	log.Println("服务器启动在 :8080")
	if err := r.Run(":8080"); err != nil {
		log.Fatal("服务器启动失败:", err)
	}
}