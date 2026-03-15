package service

import (
	"net/http"
	"time"

	"devil-wheel/config"

	"github.com/gin-gonic/gin"
)

// SendChatMessageRequest 发送聊天消息请求
type SendChatMessageRequest struct {
	PlayerID string `json:"player_id" binding:"required"`
	Message  string `json:"message" binding:"required,max=200"`
}

// SendChatMessage 发送聊天消息
func SendChatMessage(c *gin.Context) {
	roomID := c.Param("roomId")

	var req SendChatMessageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 查找玩家
	config.Store.Mu.RLock()
	player, exists := config.Store.Players[req.PlayerID]
	config.Store.Mu.RUnlock()

	if !exists {
		c.JSON(http.StatusNotFound, gin.H{"error": "玩家不存在"})
		return
	}

	// 创建聊天消息
	chatMsg := config.ChatMessage{
		RoomID:     roomID,
		PlayerID:   req.PlayerID,
		PlayerName: player.Name,
		Message:    req.Message,
		Timestamp:  time.Now().Unix(),
	}

	// 保存消息
	config.ChatMu.Lock()
	config.ChatMessages[roomID] = append(config.ChatMessages[roomID], chatMsg)
	// 最多保留100条
	if len(config.ChatMessages[roomID]) > 100 {
		config.ChatMessages[roomID] = config.ChatMessages[roomID][len(config.ChatMessages[roomID])-100:]
	}
	config.ChatMu.Unlock()

	// 广播消息
	BroadcastToRoom(roomID, WSMessage{
		Type: "chat",
		Data: chatMsg,
	})

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "发送成功",
	})
}

// GetChatHistory 获取聊天历史
func GetChatHistory(c *gin.Context) {
	roomID := c.Param("roomId")

	config.ChatMu.RLock()
	messages := config.ChatMessages[roomID]
	if messages == nil {
		messages = []config.ChatMessage{}
	}
	config.ChatMu.RUnlock()

	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"data": messages,
	})
}
