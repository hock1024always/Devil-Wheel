package service

import (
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
	PlayerName string `json:"player_name" binding:"required"`
}

// JoinRoomRequest 加入房间请求
type JoinRoomRequest struct {
	RoomID     string `json:"room_id" binding:"required"`
	PlayerName string `json:"player_name" binding:"required"`
}

// CreateRoom 创建房间
func CreateRoom(c *gin.Context) {
	var req CreateRoomRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 生成房间ID和玩家ID
	roomID := uuid.New().String()[:8]
	playerID := uuid.New().String()

	// 创建房间
	room := &config.RoomData{
		ID:         roomID,
		Name:       req.Name,
		MaxPlayers: req.MaxPlayers,
		Status:     models.RoomStatusWaiting,
		Players:    []string{playerID},
		CreatedAt:  time.Now().Unix(),
		UpdatedAt:  time.Now().Unix(),
	}

	// 创建玩家
	player := &config.PlayerData{
		ID:        playerID,
		RoomID:    roomID,
		Name:      req.PlayerName,
		Health:    models.MaxHealth,
		MaxHealth: models.MaxHealth,
		IsAlive:   true,
		Position:  0,
		Items:     make(map[string]int),
		CreatedAt: time.Now().Unix(),
		UpdatedAt: time.Now().Unix(),
	}

	// 保存到内存
	config.Store.Mu.Lock()
	config.Store.Rooms[roomID] = room
	config.Store.Players[playerID] = player
	config.Store.Mu.Unlock()

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "房间创建成功",
		"data": gin.H{
			"room":   room,
			"player": player,
		},
	})
}

// JoinRoom 加入房间
func JoinRoom(c *gin.Context) {
	var req JoinRoomRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	config.Store.Mu.Lock()
	defer config.Store.Mu.Unlock()

	// 查找房间
	room, exists := config.Store.Rooms[req.RoomID]
	if !exists {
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
	playerID := uuid.New().String()
	player := &config.PlayerData{
		ID:        playerID,
		RoomID:    req.RoomID,
		Name:      req.PlayerName,
		Health:    models.MaxHealth,
		MaxHealth: models.MaxHealth,
		IsAlive:   true,
		Position:  len(room.Players),
		Items:     make(map[string]int),
		CreatedAt: time.Now().Unix(),
		UpdatedAt: time.Now().Unix(),
	}

	// 保存玩家
	config.Store.Players[playerID] = player
	room.Players = append(room.Players, playerID)
	room.UpdatedAt = time.Now().Unix()

	// 广播玩家加入消息
	BroadcastToRoom(req.RoomID, WSMessage{
		Type: "player_joined",
		Data: gin.H{
			"player_id":   playerID,
			"player_name": player.Name,
			"position":    player.Position,
		},
	})

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "加入房间成功",
		"data": gin.H{
			"room":   room,
			"player": player,
		},
	})
}

// GetRoom 获取房间信息
func GetRoom(c *gin.Context) {
	roomID := c.Param("id")

	config.Store.Mu.RLock()
	defer config.Store.Mu.RUnlock()

	room, exists := config.Store.Rooms[roomID]
	if !exists {
		c.JSON(http.StatusNotFound, gin.H{"error": "房间不存在"})
		return
	}

	// 获取玩家信息
	players := make([]*config.PlayerData, 0)
	for _, playerID := range room.Players {
		if player, ok := config.Store.Players[playerID]; ok {
			players = append(players, player)
		}
	}

	// 获取游戏信息
	game, _ := config.Store.Games[roomID]

	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"data": gin.H{
			"room":    room,
			"players": players,
			"game":    game,
		},
	})
}

// GetRoomList 获取房间列表
func GetRoomList(c *gin.Context) {
	config.Store.Mu.RLock()
	defer config.Store.Mu.RUnlock()

	rooms := make([]*config.RoomData, 0)
	for _, room := range config.Store.Rooms {
		if room.Status == models.RoomStatusWaiting {
			rooms = append(rooms, room)
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"data": rooms,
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

	config.Store.Mu.Lock()
	defer config.Store.Mu.Unlock()

	room, exists := config.Store.Rooms[roomID]
	if !exists {
		c.JSON(http.StatusNotFound, gin.H{"error": "房间不存在"})
		return
	}

	// 如果游戏正在进行，不能离开
	if room.Status == models.RoomStatusPlaying {
		c.JSON(http.StatusBadRequest, gin.H{"error": "游戏进行中，不能离开房间"})
		return
	}

	// 移除玩家
	delete(config.Store.Players, req.PlayerID)
	newPlayers := make([]string, 0)
	for _, pid := range room.Players {
		if pid != req.PlayerID {
			newPlayers = append(newPlayers, pid)
		}
	}
	room.Players = newPlayers
	room.UpdatedAt = time.Now().Unix()

	// 如果房间为空，删除房间
	if len(room.Players) == 0 {
		delete(config.Store.Rooms, roomID)
	}

	// 广播玩家离开消息
	BroadcastToRoom(roomID, WSMessage{
		Type: "player_left",
		Data: gin.H{
			"player_id": req.PlayerID,
		},
	})

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "离开房间成功",
	})
}

// StartGame 开始游戏
func StartGame(c *gin.Context) {
	roomID := c.Param("id")

	config.Store.Mu.Lock()
	defer config.Store.Mu.Unlock()

	room, exists := config.Store.Rooms[roomID]
	if !exists {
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
	room.UpdatedAt = time.Now().Unix()

	// 初始化玩家状态
	roundWins := make(map[string]int)
	for _, playerID := range room.Players {
		if player, ok := config.Store.Players[playerID]; ok {
			player.Health = models.MaxHealth
			player.IsAlive = true
			player.SkipTurn = false
			player.DamageBoost = false
			player.Items = generateInitialItems(1) // 第1局每人2个道具
			roundWins[playerID] = 0
		}
	}

	// 创建游戏实例
	game := &config.GameData{
		RoomID:        roomID,
		CurrentPlayer: 0,
		CurrentRound:  1,
		Bullets:       generateBullets(1),
		Status:        models.GameStatusPlaying,
		RoundWins:     roundWins,
		CreatedAt:     time.Now().Unix(),
		UpdatedAt:     time.Now().Unix(),
	}

	// 计算子弹统计
	game.TotalBullets = len(game.Bullets)
	game.RealBullets = 0
	game.FakeBullets = 0
	for _, b := range game.Bullets {
		if b.Type == "real" {
			game.RealBullets++
		} else {
			game.FakeBullets++
		}
	}

	config.Store.Games[roomID] = game

	// 广播游戏开始
	BroadcastToRoom(roomID, WSMessage{
		Type: "game_started",
		Data: gin.H{
			"round":          1,
			"total_bullets":  game.TotalBullets,
			"real_bullets":   game.RealBullets,
			"fake_bullets":   game.FakeBullets,
			"current_player": game.CurrentPlayer,
		},
	})

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "游戏开始",
		"data": gin.H{
			"game": game,
		},
	})
}

// generateBullets 生成子弹序列
func generateBullets(round int) []config.BulletData {
	var minBullets, maxBullets int
	switch round {
	case 1:
		minBullets, maxBullets = models.MinBulletsRound1, models.MaxBulletsRound1
	case 2:
		minBullets, maxBullets = models.MinBulletsRound2, models.MaxBulletsRound2
	default:
		minBullets, maxBullets = models.MinBulletsRound3, models.MaxBulletsRound3
	}

	// 随机生成子弹数量
	bulletCount := minBullets + rand.Intn(maxBullets-minBullets+1)

	// 确保至少1发实弹和1发空弹
	realCount := 1 + rand.Intn(bulletCount-1)
	_ = bulletCount - realCount // fakeCount

	bullets := make([]config.BulletData, bulletCount)

	// 填充实弹
	for i := 0; i < realCount; i++ {
		bullets[i] = config.BulletData{Type: "real", Used: false}
	}
	// 填充空弹
	for i := realCount; i < bulletCount; i++ {
		bullets[i] = config.BulletData{Type: "fake", Used: false}
	}

	// 随机打乱
	rand.Shuffle(len(bullets), func(i, j int) {
		bullets[i], bullets[j] = bullets[j], bullets[i]
	})

	return bullets
}

// generateInitialItems 生成初始道具
func generateInitialItems(count int) map[string]int {
	items := make(map[string]int)
	itemTypes := []string{
		models.ItemMagnifyingGlass,
		models.ItemCigarette,
		models.ItemHandcuffs,
		models.ItemKnife,
		models.ItemBeer,
	}

	for i := 0; i < count; i++ {
		itemType := itemTypes[rand.Intn(len(itemTypes))]
		items[itemType]++
	}

	return items
}
