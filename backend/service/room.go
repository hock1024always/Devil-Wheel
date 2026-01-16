package service

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"net/http"
	"time"

	"devil-wheel/config"
	"devil-wheel/models"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// CreateRoomRequest 创建房间请求
type CreateRoomRequest struct {
	Name       string `json:"name" binding:"required"`
	MaxPlayers int    `json:"max_players" binding:"required,min=2,max=4"`
}

// JoinRoomRequest 加入房间请求
type JoinRoomRequest struct {
	RoomID string `json:"room_id" binding:"required"`
	Name   string `json:"name" binding:"required"`
}

// CreateRoom 创建房间
func CreateRoom(c *gin.Context) {
	var req CreateRoomRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 生成房间ID
	roomID := uuid.New().String()

	room := models.Room{
		ID:         roomID,
		Name:       req.Name,
		MaxPlayers: req.MaxPlayers,
		Status:     models.RoomStatusWaiting,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}

	// 保存到数据库
	if err := config.DB.Create(&room).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "创建房间失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"data": room,
		"message": "房间创建成功",
	})
}

// JoinRoom 加入房间
func JoinRoom(c *gin.Context) {
	var req JoinRoomRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 查找房间
	var room models.Room
	if err := config.DB.Preload("Players").First(&room, "id = ?", req.RoomID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "房间不存在"})
		return
	}

	// 检查房间状态
	if room.Status != models.RoomStatusWaiting {
		c.JSON(http.StatusBadRequest, gin.H{"error": "房间已开始游戏"})
		return
	}

	// 检查房间是否已满
	if len(room.Players) >= room.MaxPlayers {
		c.JSON(http.StatusBadRequest, gin.H{"error": "房间已满"})
		return
	}

	// 创建玩家
	player := models.Player{
		ID:       uuid.New().String(),
		RoomID:   req.RoomID,
		Name:     req.Name,
		Health:   100,
		IsAlive:  true,
		Position: len(room.Players),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	// 保存玩家
	if err := config.DB.Create(&player).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "加入房间失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"data": gin.H{
			"room":   room,
			"player": player,
		},
		"message": "加入房间成功",
	})
}

// GetRoom 获取房间信息
func GetRoom(c *gin.Context) {
	roomID := c.Param("id")

	var room models.Room
	if err := config.DB.Preload("Players").Preload("Players.Items").Preload("Game").First(&room, "id = ?", roomID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "房间不存在"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"data": room,
	})
}

// LeaveRoom 离开房间
func LeaveRoom(c *gin.Context) {
	roomID := c.Param("id")

	var req struct {
		PlayerID string `json:"player_id" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 删除玩家
	if err := config.DB.Delete(&models.Player{}, "id = ? AND room_id = ?", req.PlayerID, roomID).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "离开房间失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"message": "离开房间成功",
	})
}

// StartGame 开始游戏
func StartGame(c *gin.Context) {
	roomID := c.Param("id")

	var room models.Room
	if err := config.DB.Preload("Players").First(&room, "id = ?", roomID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "房间不存在"})
		return
	}

	// 检查玩家数量
	if len(room.Players) < 2 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "至少需要2名玩家"})
		return
	}

	// 更新房间状态
	room.Status = models.RoomStatusPlaying
	room.UpdatedAt = time.Now()

	if err := config.DB.Save(&room).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "开始游戏失败"})
		return
	}

	// 生成子弹序列
	bullets := generateBullets()

	// 创建游戏实例
	game := models.Game{
		RoomID:        roomID,
		Status:        models.RoomStatusPlaying,
		CurrentPlayer: 0,
		Round:         1,
		Bullets:       encodeBullets(bullets),
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}

	if err := config.DB.Create(&game).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "创建游戏失败"})
		return
	}

	// 为玩家分配初始道具
	assignInitialItems(roomID)

	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"message": "游戏开始",
	})
}

// generateBullets 生成子弹序列
func generateBullets() []map[string]string {
	// 随机生成子弹数量 (2-8发)
	bulletCount := rand.Intn(7) + 2

	// 随机生成实弹比例 (30%-70%)
	realRatio := 0.3 + rand.Float64()*0.4
	realBulletCount := int(float64(bulletCount) * realRatio)

	if realBulletCount < 1 {
		realBulletCount = 1
	}
	if realBulletCount >= bulletCount {
		realBulletCount = bulletCount - 1
	}

	// 生成子弹数组
	bullets := make([]map[string]string, bulletCount)
	for i := 0; i < realBulletCount; i++ {
		bullets[i] = map[string]string{"type": "real", "index": fmt.Sprintf("%d", i)}
	}
	for i := realBulletCount; i < bulletCount; i++ {
		bullets[i] = map[string]string{"type": "fake", "index": fmt.Sprintf("%d", i)}
	}

	// 随机打乱子弹顺序
	rand.Shuffle(len(bullets), func(i, j int) {
		bullets[i], bullets[j] = bullets[j], bullets[i]
	})

	return bullets
}

// encodeBullets 将子弹序列编码为JSON字符串
func encodeBullets(bullets []map[string]string) string {
	jsonData, err := json.Marshal(bullets)
	if err != nil {
		return ""
	}
	return string(jsonData)
}

// assignInitialItems 为玩家分配初始道具
func assignInitialItems(roomID string) {
	var players []models.Player
	config.DB.Where("room_id = ?", roomID).Find(&players)

	for _, player := range players {
		// 随机分配1-3个道具
		itemCount := rand.Intn(3) + 1
		for i := 0; i < itemCount; i++ {
			itemType := randomItemType()
			var playerItem models.PlayerItem
			config.DB.Where("player_id = ? AND item_type = ?", player.ID, itemType).First(&playerItem)

			if playerItem.ID == 0 {
				playerItem = models.PlayerItem{
					PlayerID: player.ID,
					ItemType: itemType,
					Quantity: 1,
				}
				config.DB.Create(&playerItem)
			} else {
				playerItem.Quantity++
				config.DB.Save(&playerItem)
			}
		}
	}
}

// randomItemType 随机选择道具类型
func randomItemType() string {
	itemTypes := []string{"converter", "knife", "beer", "clip", "cigarette", "handcuffs"}
	return itemTypes[rand.Intn(len(itemTypes))]
}