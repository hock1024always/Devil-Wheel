package router

import (
	"devil-wheel/service"

	"github.com/gin-gonic/gin"
)

// SetupRouter 设置路由
func SetupRouter(r *gin.Engine) {
	// API版本分组
	api := r.Group("/api")
	{
		// 房间相关路由
		room := api.Group("/room")
		{
			room.POST("/create", service.CreateRoom)       // 创建房间
			room.POST("/join", service.JoinRoom)           // 加入房间
			room.GET("/:id", service.GetRoom)              // 获取房间信息
			room.POST("/:id/leave", service.LeaveRoom)     // 离开房间
			room.POST("/:id/start", service.StartGame)     // 开始游戏
		}

		// 游戏相关路由
		game := api.Group("/game")
		{
			game.POST("/:id/action", service.GameAction)   // 游戏动作
			game.GET("/:id/status", service.GetGameStatus) // 获取游戏状态
		}

		// 道具相关路由
		item := api.Group("/item")
		{
			item.GET("/config", service.GetItemConfig)     // 获取道具配置
		}

		// 健康检查
		api.GET("/health", func(c *gin.Context) {
			c.JSON(200, gin.H{"status": "ok"})
		})
	}

	// WebSocket路由
	r.GET("/ws/:roomId", service.HandleWebSocket)

	// 前端页面路由
	r.GET("/", func(c *gin.Context) {
		c.File("./frontend/index.html")
	})

	r.GET("/game", func(c *gin.Context) {
		c.File("./frontend/game.html")
	})
}