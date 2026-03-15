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
		// 用户相关路由
		user := api.Group("/user")
		{
			user.POST("/register", service.Register)           // 用户注册
			user.POST("/login", service.Login)                 // 用户登录
			user.GET("/:id/profile", service.GetUserProfile)   // 获取用户信息
			user.POST("/profile/update", service.UpdateProfile) // 更新用户信息
			user.POST("/:id/logout", service.Logout)           // 用户登出
			user.GET("/:id/stats", service.GetUserStats)       // 获取用户统计
		}

		// 排行榜
		api.GET("/leaderboard", service.GetLeaderboard)

		// 好友相关路由
		friend := api.Group("/friend")
		{
			friend.GET("/search", service.SearchUser)                    // 搜索用户
			friend.POST("/add", service.AddFriend)                       // 添加好友
			friend.GET("/:userId/requests", service.GetFriendRequests)   // 获取好友请求
			friend.POST("/respond", service.RespondFriendRequest)        // 响应好友请求
			friend.GET("/:userId/list", service.GetFriendList)           // 获取好友列表
			friend.GET("/:userId/online", service.GetOnlineFriends)      // 获取在线好友
			friend.POST("/:userId/remove/:friendId", service.RemoveFriend) // 删除好友
		}

		// 房间相关路由
		room := api.Group("/room")
		{
			room.POST("/create", service.CreateRoom)       // 创建房间
			room.POST("/join", service.JoinRoom)           // 加入房间
			room.GET("/:id", service.GetRoom)              // 获取房间信息
			room.POST("/:id/leave", service.LeaveRoom)     // 离开房间
			room.POST("/:id/start", service.StartGame)     // 开始游戏
			room.GET("/list", service.GetRoomList)         // 获取房间列表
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

		// 聊天相关路由
		chat := api.Group("/chat")
		{
			chat.POST("/:roomId/send", service.SendChatMessage) // 发送聊天消息
			chat.GET("/:roomId/history", service.GetChatHistory) // 获取聊天历史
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
		c.File("./static/index.html")
	})

	r.GET("/game", func(c *gin.Context) {
		c.File("./static/game.html")
	})
}
