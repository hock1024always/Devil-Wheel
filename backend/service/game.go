package service

import (
	"encoding/json"
	"errors"
	"math/rand"
	"net/http"
	"time"

	"devil-wheel/config"
	"devil-wheel/models"

	"github.com/gin-gonic/gin"
)

// GameActionRequest 游戏动作请求
type GameActionRequest struct {
	PlayerID string `json:"player_id" binding:"required"`
	Action   string `json:"action" binding:"required"` // shoot, use_item, skip
	ItemType string `json:"item_type,omitempty"`       // 使用道具时指定道具类型
	TargetID string `json:"target_id,omitempty"`       // 目标玩家ID（用于某些道具）
}

// GameAction 处理游戏动作
func GameAction(c *gin.Context) {
	roomID := c.Param("id")

	var req GameActionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 查找游戏
	var game models.Game
	if err := config.DB.First(&game, "room_id = ?", roomID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "游戏不存在"})
		return
	}

	// 验证玩家
	var player models.Player
	if err := config.DB.First(&player, "id = ? AND room_id = ?", req.PlayerID, roomID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "玩家不存在"})
		return
	}

	// 处理游戏动作
	result, err := processGameAction(&game, &player, req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"data": result,
		"message": "动作执行成功",
	})
}

// GetGameStatus 获取游戏状态
func GetGameStatus(c *gin.Context) {
	roomID := c.Param("id")

	var game models.Game
	if err := config.DB.First(&game, "room_id = ?", roomID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "游戏不存在"})
		return
	}

	// 获取房间和玩家信息
	var room models.Room
	if err := config.DB.Preload("Players").Preload("Players.Items").First(&room, "id = ?", roomID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "房间不存在"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"data": gin.H{
			"game":  game,
			"room":  room,
		},
	})
}

// processGameAction 处理游戏动作
func processGameAction(game *models.Game, player *models.Player, req GameActionRequest) (map[string]interface{}, error) {
	switch req.Action {
	case "shoot":
		return processShootAction(game, player, req)
	case "use_item":
		return processUseItemAction(game, player, req)
	case "skip":
		return processSkipAction(game, player, req)
	default:
		return nil, errors.New("未知的游戏动作")
	}
}

// processShootAction 处理射击动作
func processShootAction(game *models.Game, player *models.Player, req GameActionRequest) (map[string]interface{}, error) {
	// 解析子弹序列
	bullets, err := parseBullets(game.Bullets)
	if err != nil {
		return nil, errors.New("解析子弹序列失败")
	}

	if len(bullets) == 0 {
		return nil, errors.New("没有子弹了")
	}

	// 获取当前子弹
	currentBullet := bullets[0]

	// 检查是否有伤害翻倍道具效果
	damageMultiplier := 1.0
	// TODO: 检查玩家是否有伤害翻倍效果

	// 计算伤害
	damage := 0
	isReal := false

	if currentBullet["type"] == "real" {
		isReal = true
		baseDamage := 50 // 基础伤害
		damage = int(float64(baseDamage) * damageMultiplier)
	}

	// 更新玩家生命值
	if isReal {
		player.Health -= damage
		if player.Health < 0 {
			player.Health = 0
		}

		// 检查是否死亡
		if player.Health <= 0 {
			player.IsAlive = false
		}
	}

	// 保存玩家状态
	config.DB.Save(player)

	// 移除已使用的子弹
	remainingBullets := bullets[1:]
	game.Bullets = encodeBullets(remainingBullets)
	game.UpdatedAt = time.Now()
	config.DB.Save(game)

	// 广播游戏状态更新
	BroadcastToRoom(game.RoomID, WSMessage{
		Type: "game_update",
		Data: map[string]interface{}{
			"action": "shoot",
			"player_id": player.ID,
			"is_real": isReal,
			"damage": damage,
			"remaining_bullets": len(remainingBullets),
		},
	})

	return map[string]interface{}{
		"is_real": isReal,
		"damage": damage,
		"remaining_bullets": len(remainingBullets),
		"player_health": player.Health,
		"is_alive": player.IsAlive,
	}, nil
}

// processUseItemAction 处理使用道具动作
func processUseItemAction(game *models.Game, player *models.Player, req GameActionRequest) (map[string]interface{}, error) {
	if req.ItemType == "" {
		return nil, errors.New("未指定道具类型")
	}

	// 查找道具
	var item models.PlayerItem
	if err := config.DB.Where("player_id = ? AND item_type = ?", player.ID, req.ItemType).First(&item).Error; err != nil {
		return nil, errors.New("道具不存在")
	}

	if item.Quantity <= 0 {
		return nil, errors.New("道具数量不足")
	}

	// 处理道具效果
	result, err := processItemEffect(game, player, req.ItemType, req.TargetID)
	if err != nil {
		return nil, err
	}

	// 减少道具数量
	item.Quantity--
	if item.Quantity <= 0 {
		config.DB.Delete(&item)
	} else {
		config.DB.Save(&item)
	}

	// 广播道具使用消息
	BroadcastToRoom(game.RoomID, WSMessage{
		Type: "item_used",
		Data: map[string]interface{}{
			"player_id": player.ID,
			"item_type": req.ItemType,
			"target_id": req.TargetID,
		},
	})

	result["item_type"] = req.ItemType
	return result, nil
}

// processSkipAction 处理跳过回合动作
func processSkipAction(game *models.Game, player *models.Player, req GameActionRequest) (map[string]interface{}, error) {
	// 切换到下一位玩家
	nextPlayer(game)

	// 保存游戏状态
	game.UpdatedAt = time.Now()
	config.DB.Save(game)

	// 广播回合切换消息
	BroadcastToRoom(game.RoomID, WSMessage{
		Type: "turn_changed",
		Data: map[string]interface{}{
			"current_player": game.CurrentPlayer,
		},
	})

	result := map[string]interface{}{
		"action": "skip",
		"next_player": game.CurrentPlayer,
	}
	return result, nil
}

// parseBullets 解析子弹序列
func parseBullets(bulletsStr string) ([]map[string]string, error) {
	var bullets []map[string]string
	if bulletsStr == "" {
		return bullets, nil
	}

	err := json.Unmarshal([]byte(bulletsStr), &bullets)
	if err != nil {
		return nil, err
	}

	return bullets, nil
}


// nextPlayer 切换到下一位玩家
func nextPlayer(game *models.Game) {
	// 获取房间中的玩家数量
	var players []models.Player
	config.DB.Where("room_id = ?", game.RoomID).Find(&players)

	alivePlayers := make([]models.Player, 0)
	for _, p := range players {
		if p.IsAlive {
			alivePlayers = append(alivePlayers, p)
		}
	}

	if len(alivePlayers) == 0 {
		return
	}

	// 切换到下一位玩家
	game.CurrentPlayer = (game.CurrentPlayer + 1) % len(alivePlayers)
}

// processItemEffect 处理道具效果
func processItemEffect(game *models.Game, player *models.Player, itemType string, targetID string) (map[string]interface{}, error) {
	switch itemType {
	case "converter":
		return processConverter(game, player)
	case "knife":
		return processKnife(game, player)
	case "beer":
		return processBeer(game, player)
	case "clip":
		return processClip(game, player, targetID)
	case "cigarette":
		return processCigarette(game, player)
	case "handcuffs":
		return processHandcuffs(game, player, targetID)
	default:
		return nil, errors.New("未知道具类型")
	}
}

// processConverter 实弹虚弹转换器
func processConverter(game *models.Game, player *models.Player) (map[string]interface{}, error) {
	bullets, err := parseBullets(game.Bullets)
	if err != nil {
		return nil, err
	}

	if len(bullets) == 0 {
		return nil, errors.New("没有子弹可以转换")
	}

	// 将第一颗实弹转换为虚弹
	if bullets[0]["type"] == "real" {
		bullets[0]["type"] = "fake"
		game.Bullets = encodeBullets(bullets)
		config.DB.Save(game)
	}

	return map[string]interface{}{
		"effect": "converted",
		"message": "实弹已转换为虚弹",
	}, nil
}

// processKnife 伤害翻倍刀
func processKnife(game *models.Game, player *models.Player) (map[string]interface{}, error) {
	// 给玩家添加伤害翻倍效果
	// TODO: 实现效果系统
	return map[string]interface{}{
		"effect": "damage_boost",
		"message": "下次射击伤害翻倍",
	}, nil
}

// processBeer 退子弹的啤酒
func processBeer(game *models.Game, player *models.Player) (map[string]interface{}, error) {
	bullets, err := parseBullets(game.Bullets)
	if err != nil {
		return nil, err
	}

	if len(bullets) == 0 {
		return nil, errors.New("没有子弹可以退回")
	}

	// 移除第一颗子弹
	remainingBullets := bullets[1:]
	game.Bullets = encodeBullets(remainingBullets)
	config.DB.Save(game)

	return map[string]interface{}{
		"effect": "bullet_removed",
		"message": "退出一颗子弹",
		"remaining_bullets": len(remainingBullets),
	}, nil
}

// processClip 偷别人道具的夹子
func processClip(game *models.Game, player *models.Player, targetID string) (map[string]interface{}, error) {
	if targetID == "" {
		return nil, errors.New("未指定目标玩家")
	}

	// 随机偷取目标玩家的道具
	var targetItems []models.PlayerItem
	config.DB.Where("player_id = ?", targetID).Find(&targetItems)

	if len(targetItems) == 0 {
		return nil, errors.New("目标玩家没有道具")
	}

	// 随机选择一个道具
	targetItem := targetItems[rand.Intn(len(targetItems))]

	// 减少目标玩家道具数量
	targetItem.Quantity--
	if targetItem.Quantity <= 0 {
		config.DB.Delete(&targetItem)
	} else {
		config.DB.Save(&targetItem)
	}

	// 给当前玩家添加道具
	var playerItem models.PlayerItem
	config.DB.Where("player_id = ? AND item_type = ?", player.ID, targetItem.ItemType).First(&playerItem)

	if playerItem.ID == 0 {
		playerItem = models.PlayerItem{
			PlayerID: player.ID,
			ItemType: targetItem.ItemType,
			Quantity: 1,
		}
		config.DB.Create(&playerItem)
	} else {
		playerItem.Quantity++
		config.DB.Save(&playerItem)
	}

	result := map[string]interface{}{
		"effect": "item_stolen",
		"stolen_item": targetItem.ItemType,
		"message": "偷取了道具：" + targetItem.ItemType,
	}
	return result, nil
}

// processCigarette 恢复伤害的烟
func processCigarette(game *models.Game, player *models.Player) (map[string]interface{}, error) {
	healAmount := 25
	player.Health += healAmount

	// 限制最大生命值
	maxHealth := 100
	if player.Health > maxHealth {
		player.Health = maxHealth
	}

	config.DB.Save(player)

	return map[string]interface{}{
		"effect": "healed",
		"heal_amount": healAmount,
		"current_health": player.Health,
		"message": "恢复了25点生命值",
	}, nil
}

// processHandcuffs 锁住对方一回合的手铐
func processHandcuffs(game *models.Game, player *models.Player, targetID string) (map[string]interface{}, error) {
	if targetID == "" {
		return nil, errors.New("未指定目标玩家")
	}

	// TODO: 实现锁定效果系统
	return map[string]interface{}{
		"effect": "locked",
		"target_id": targetID,
		"message": "锁定了目标玩家一回合",
	}, nil
}