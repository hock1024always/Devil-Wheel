package service

import (
	"math/rand"
	"net/http"

	"devil-wheel/config"
	"devil-wheel/models"

	"github.com/gin-gonic/gin"
)

// GameActionRequest 游戏动作请求
type GameActionRequest struct {
	PlayerID string `json:"player_id" binding:"required"`
	Action   string `json:"action" binding:"required"` // shoot_self, shoot_enemy, use_item, skip
	ItemType string `json:"item_type,omitempty"`       // 使用道具时指定道具类型
	TargetID string `json:"target_id,omitempty"`       // 目标玩家ID
}

// GameAction 处理游戏动作
func GameAction(c *gin.Context) {
	roomID := c.Param("id")

	var req GameActionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	config.Store.Mu.Lock()
	defer config.Store.Mu.Unlock()

	// 查找游戏
	game, exists := config.Store.Games[roomID]
	if !exists {
		c.JSON(http.StatusNotFound, gin.H{"error": "游戏不存在"})
		return
	}

	// 查找玩家
	player, exists := config.Store.Players[req.PlayerID]
	if !exists {
		c.JSON(http.StatusNotFound, gin.H{"error": "玩家不存在"})
		return
	}

	// 验证是否轮到该玩家
	room := config.Store.Rooms[roomID]
	currentPlayerID := room.Players[game.CurrentPlayer]
	if req.PlayerID != currentPlayerID {
		c.JSON(http.StatusBadRequest, gin.H{"error": "还没轮到你"})
		return
	}

	// 检查玩家是否被跳过
	if player.SkipTurn {
		player.SkipTurn = false
		nextTurn(game, room)
		BroadcastToRoom(roomID, WSMessage{
			Type: "turn_skipped",
			Data: gin.H{
				"player_id":      req.PlayerID,
				"current_player": game.CurrentPlayer,
			},
		})
		c.JSON(http.StatusOK, gin.H{
			"code":    200,
			"message": "你被手铐锁住，跳过本回合",
		})
		return
	}

	// 处理游戏动作
	var result map[string]interface{}
	var err error

	switch req.Action {
	case "shoot_self":
		result, err = processShootSelf(game, player, room)
	case "shoot_enemy":
		result, err = processShootEnemy(game, player, room, req.TargetID)
	case "use_item":
		result, err = processUseItem(game, player, room, req.ItemType, req.TargetID)
	case "skip":
		result, err = processSkip(game, player, room)
	default:
		c.JSON(http.StatusBadRequest, gin.H{"error": "未知的游戏动作"})
		return
	}

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "动作执行成功",
		"data":    result,
	})
}

// processShootSelf 对自己开枪
func processShootSelf(game *config.GameData, player *config.PlayerData, room *config.RoomData) (map[string]interface{}, error) {
	if len(game.Bullets) == 0 {
		return nil, &GameError{Message: "没有子弹了"}
	}

	// 获取当前子弹
	bullet := game.Bullets[0]
	game.Bullets = game.Bullets[1:]
	game.TotalBullets--

	isReal := bullet.Type == "real"

	if isReal {
		// 实弹 - 扣血
		damage := 1
		if player.DamageBoost {
			damage = 2
			player.DamageBoost = false
		}
		player.Health -= damage
		if player.Health <= 0 {
			player.Health = 0
			player.IsAlive = false
		}

		// 换人
		nextTurn(game, room)

		BroadcastToRoom(room.ID, WSMessage{
			Type: "shoot_result",
			Data: gin.H{
				"action":         "shoot_self",
				"player_id":      player.ID,
				"player_name":    player.Name,
				"is_real":        true,
				"damage":         damage,
				"health":         player.Health,
				"is_alive":       player.IsAlive,
				"remaining":      game.TotalBullets,
				"current_player": game.CurrentPlayer,
			},
		})

		// 检查本局是否结束
		checkRoundEnd(game, room)

		return gin.H{
			"is_real":   true,
			"damage":    damage,
			"health":    player.Health,
			"is_alive":  player.IsAlive,
			"remaining": game.TotalBullets,
		}, nil
	} else {
		// 空弹 - 继续行动
		game.FakeBullets--

		BroadcastToRoom(room.ID, WSMessage{
			Type: "shoot_result",
			Data: gin.H{
				"action":      "shoot_self",
				"player_id":   player.ID,
				"player_name": player.Name,
				"is_real":     false,
				"remaining":   game.TotalBullets,
				"continue":    true, // 继续行动
			},
		})

		// 检查子弹是否用完
		if len(game.Bullets) == 0 {
			reloadBullets(game)
		}

		return gin.H{
			"is_real":   false,
			"remaining": game.TotalBullets,
			"continue":  true,
		}, nil
	}
}

// processShootEnemy 对敌人开枪
func processShootEnemy(game *config.GameData, player *config.PlayerData, room *config.RoomData, targetID string) (map[string]interface{}, error) {
	if len(game.Bullets) == 0 {
		return nil, &GameError{Message: "没有子弹了"}
	}

	if targetID == "" {
		return nil, &GameError{Message: "请选择目标玩家"}
	}

	target, exists := config.Store.Players[targetID]
	if !exists || !target.IsAlive {
		return nil, &GameError{Message: "目标玩家无效"}
	}

	// 获取当前子弹
	bullet := game.Bullets[0]
	game.Bullets = game.Bullets[1:]
	game.TotalBullets--

	isReal := bullet.Type == "real"

	if isReal {
		// 实弹 - 目标扣血
		damage := 1
		if player.DamageBoost {
			damage = 2
			player.DamageBoost = false
		}
		target.Health -= damage
		if target.Health <= 0 {
			target.Health = 0
			target.IsAlive = false
		}

		// 换人
		nextTurn(game, room)

		BroadcastToRoom(room.ID, WSMessage{
			Type: "shoot_result",
			Data: gin.H{
				"action":         "shoot_enemy",
				"player_id":      player.ID,
				"player_name":    player.Name,
				"target_id":      target.ID,
				"target_name":    target.Name,
				"is_real":        true,
				"damage":         damage,
				"target_health":  target.Health,
				"target_alive":   target.IsAlive,
				"remaining":      game.TotalBullets,
				"current_player": game.CurrentPlayer,
			},
		})

		// 检查本局是否结束
		checkRoundEnd(game, room)

		return gin.H{
			"is_real":       true,
			"damage":        damage,
			"target_health": target.Health,
			"target_alive":  target.IsAlive,
			"remaining":     game.TotalBullets,
		}, nil
	} else {
		// 空弹 - 换人
		game.FakeBullets--
		nextTurn(game, room)

		BroadcastToRoom(room.ID, WSMessage{
			Type: "shoot_result",
			Data: gin.H{
				"action":         "shoot_enemy",
				"player_id":      player.ID,
				"player_name":    player.Name,
				"target_id":      target.ID,
				"target_name":    target.Name,
				"is_real":        false,
				"remaining":      game.TotalBullets,
				"current_player": game.CurrentPlayer,
			},
		})

		// 检查子弹是否用完
		if len(game.Bullets) == 0 {
			reloadBullets(game)
		}

		return gin.H{
			"is_real":   false,
			"remaining": game.TotalBullets,
		}, nil
	}
}

// processUseItem 使用道具
func processUseItem(game *config.GameData, player *config.PlayerData, room *config.RoomData, itemType string, targetID string) (map[string]interface{}, error) {
	if itemType == "" {
		return nil, &GameError{Message: "未指定道具"}
	}

	quantity, exists := player.Items[itemType]
	if !exists || quantity <= 0 {
		return nil, &GameError{Message: "没有该道具"}
	}

	// 处理道具效果
	result, err := useItemEffect(game, player, room, itemType, targetID)
	if err != nil {
		return nil, err
	}

	// 减少道具数量
	player.Items[itemType]--
	if player.Items[itemType] <= 0 {
		delete(player.Items, itemType)
	}

	BroadcastToRoom(room.ID, WSMessage{
		Type: "item_used",
		Data: gin.H{
			"player_id":   player.ID,
			"player_name": player.Name,
			"item_type":   itemType,
			"result":      result,
		},
	})

	return result, nil
}

// useItemEffect 处理道具效果
func useItemEffect(game *config.GameData, player *config.PlayerData, room *config.RoomData, itemType string, targetID string) (map[string]interface{}, error) {
	switch itemType {
	case models.ItemMagnifyingGlass:
		// 放大镜 - 查看当前子弹
		if len(game.Bullets) == 0 {
			return nil, &GameError{Message: "没有子弹可查看"}
		}
		return gin.H{
			"effect":     "magnifying_glass",
			"bullet_type": game.Bullets[0].Type,
			"message":    "查看了当前子弹",
		}, nil

	case models.ItemCigarette:
		// 香烟 - 回复1血
		if player.Health >= player.MaxHealth {
			return nil, &GameError{Message: "生命值已满"}
		}
		player.Health++
		if player.Health > player.MaxHealth {
			player.Health = player.MaxHealth
		}
		return gin.H{
			"effect":  "cigarette",
			"health":  player.Health,
			"message": "恢复了1点生命值",
		}, nil

	case models.ItemHandcuffs:
		// 手铐 - 跳过目标下一回合
		if targetID == "" {
			return nil, &GameError{Message: "请选择目标玩家"}
		}
		target, exists := config.Store.Players[targetID]
		if !exists || !target.IsAlive {
			return nil, &GameError{Message: "目标玩家无效"}
		}
		target.SkipTurn = true
		return gin.H{
			"effect":     "handcuffs",
			"target_id":  targetID,
			"target_name": target.Name,
			"message":    "锁住了目标玩家",
		}, nil

	case models.ItemKnife:
		// 锯子 - 下次伤害翻倍
		player.DamageBoost = true
		return gin.H{
			"effect":  "knife",
			"message": "下次射击伤害翻倍",
		}, nil

	case models.ItemBeer:
		// 饮料 - 退掉当前子弹
		if len(game.Bullets) == 0 {
			return nil, &GameError{Message: "没有子弹可退"}
		}
		removedBullet := game.Bullets[0]
		game.Bullets = game.Bullets[1:]
		game.TotalBullets--
		if removedBullet.Type == "real" {
			game.RealBullets--
		} else {
			game.FakeBullets--
		}
		return gin.H{
			"effect":       "beer",
			"removed_type": removedBullet.Type,
			"remaining":    game.TotalBullets,
			"message":      "退掉了一颗子弹",
		}, nil

	case models.ItemRemote:
		// 遥控器 - 改变回合顺序
		if len(room.Players) <= 2 {
			return nil, &GameError{Message: "仅多人模式可用"}
		}
		// 随机改变当前玩家索引
		game.CurrentPlayer = rand.Intn(len(room.Players))
		// 跳过已死亡的玩家
		for !config.Store.Players[room.Players[game.CurrentPlayer]].IsAlive {
			game.CurrentPlayer = (game.CurrentPlayer + 1) % len(room.Players)
		}
		return gin.H{
			"effect":         "remote",
			"current_player": game.CurrentPlayer,
			"message":        "改变了回合顺序",
		}, nil

	default:
		return nil, &GameError{Message: "未知道具"}
	}
}

// processSkip 跳过回合
func processSkip(game *config.GameData, player *config.PlayerData, room *config.RoomData) (map[string]interface{}, error) {
	nextTurn(game, room)

	BroadcastToRoom(room.ID, WSMessage{
		Type: "turn_changed",
		Data: gin.H{
			"player_id":      player.ID,
			"player_name":    player.Name,
			"current_player": game.CurrentPlayer,
			"action":         "skip",
		},
	})

	return gin.H{
		"action":         "skip",
		"current_player": game.CurrentPlayer,
	}, nil
}

// nextTurn 切换到下一位玩家
func nextTurn(game *config.GameData, room *config.RoomData) {
	// 获取存活玩家数量
	aliveCount := 0
	for _, playerID := range room.Players {
		if p, ok := config.Store.Players[playerID]; ok && p.IsAlive {
			aliveCount++
		}
	}

	if aliveCount <= 1 {
		return
	}

	// 找到下一个存活的玩家
	for {
		game.CurrentPlayer = (game.CurrentPlayer + 1) % len(room.Players)
		if p, ok := config.Store.Players[room.Players[game.CurrentPlayer]]; ok && p.IsAlive {
			break
		}
	}
}

// checkRoundEnd 检查本局是否结束
func checkRoundEnd(game *config.GameData, room *config.RoomData) {
	// 统计存活玩家
	alivePlayers := make([]string, 0)
	for _, playerID := range room.Players {
		if p, ok := config.Store.Players[playerID]; ok && p.IsAlive {
			alivePlayers = append(alivePlayers, playerID)
		}
	}

	// 只剩一人，本局结束
	if len(alivePlayers) == 1 {
		winnerID := alivePlayers[0]
		game.RoundWins[winnerID]++
		winner := config.Store.Players[winnerID]

		BroadcastToRoom(room.ID, WSMessage{
			Type: "round_end",
			Data: gin.H{
				"winner_id":   winnerID,
				"winner_name": winner.Name,
				"round":       game.CurrentRound,
				"round_wins":  game.RoundWins,
			},
		})

		// 检查是否获得最终胜利
		if game.RoundWins[winnerID] >= 2 {
			// 三局两胜，游戏结束
			game.Status = models.GameStatusFinished
			game.Winner = winnerID
			room.Status = models.RoomStatusFinished

			BroadcastToRoom(room.ID, WSMessage{
				Type: "game_end",
				Data: gin.H{
					"winner_id":   winnerID,
					"winner_name": winner.Name,
					"round_wins":  game.RoundWins,
				},
			})
			return
		}

		// 进入下一局
		startNextRound(game, room)
	}
}

// startNextRound 开始下一局
func startNextRound(game *config.GameData, room *config.RoomData) {
	game.CurrentRound++

	// 重置所有玩家状态
	for _, playerID := range room.Players {
		if p, ok := config.Store.Players[playerID]; ok {
			p.Health = models.MaxHealth
			p.IsAlive = true
			p.SkipTurn = false
			p.DamageBoost = false
			// 添加新道具
			for i := 0; i < game.CurrentRound; i++ {
				itemTypes := []string{
					models.ItemMagnifyingGlass,
					models.ItemCigarette,
					models.ItemHandcuffs,
					models.ItemKnife,
					models.ItemBeer,
				}
				itemType := itemTypes[rand.Intn(len(itemTypes))]
				p.Items[itemType]++
			}
		}
	}

	// 重新装填子弹
	game.Bullets = generateBullets(game.CurrentRound)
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

	// 重置当前玩家
	game.CurrentPlayer = 0

	BroadcastToRoom(room.ID, WSMessage{
		Type: "round_start",
		Data: gin.H{
			"round":          game.CurrentRound,
			"total_bullets":  game.TotalBullets,
			"real_bullets":   game.RealBullets,
			"fake_bullets":   game.FakeBullets,
			"current_player": game.CurrentPlayer,
		},
	})
}

// reloadBullets 重新装填子弹
func reloadBullets(game *config.GameData) {
	game.Bullets = generateBullets(game.CurrentRound)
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

	BroadcastToRoom(game.RoomID, WSMessage{
		Type: "bullets_reload",
		Data: gin.H{
			"total_bullets": game.TotalBullets,
			"real_bullets":  game.RealBullets,
			"fake_bullets":  game.FakeBullets,
		},
	})
}

// GetGameStatus 获取游戏状态
func GetGameStatus(c *gin.Context) {
	roomID := c.Param("id")

	config.Store.Mu.RLock()
	defer config.Store.Mu.RUnlock()

	game, exists := config.Store.Games[roomID]
	if !exists {
		c.JSON(http.StatusNotFound, gin.H{"error": "游戏不存在"})
		return
	}

	room := config.Store.Rooms[roomID]
	players := make([]*config.PlayerData, 0)
	for _, playerID := range room.Players {
		if p, ok := config.Store.Players[playerID]; ok {
			players = append(players, p)
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"data": gin.H{
			"game":    game,
			"room":    room,
			"players": players,
		},
	})
}

// GameError 游戏错误
type GameError struct {
	Message string
}

func (e *GameError) Error() string {
	return e.Message
}
