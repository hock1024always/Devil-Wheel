package service

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"time"

	"devil-wheel/config"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// 用户相关请求结构
type RegisterRequest struct {
	Username string `json:"username" binding:"required,min=3,max=20"`
	Password string `json:"password" binding:"required,min=6"`
	Nickname string `json:"nickname" binding:"required,max=20"`
}

type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type UpdateProfileRequest struct {
	UserID   string `json:"user_id" binding:"required"`
	Nickname string `json:"nickname" binding:"max=20"`
	Avatar   string `json:"avatar" binding:"max=100"`
}

// 简单密码哈希
func hashPassword(password string) string {
	hash := sha256.Sum256([]byte(password))
	return hex.EncodeToString(hash[:])
}

// Register 用户注册
func Register(c *gin.Context) {
	var req RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	config.Store.Mu.Lock()
	defer config.Store.Mu.Unlock()

	// 检查用户名是否已存在
	for _, user := range config.Store.Users {
		if user.Username == req.Username {
			c.JSON(http.StatusBadRequest, gin.H{"error": "用户名已存在"})
			return
		}
	}

	// 创建用户
	userID := uuid.New().String()
	user := &config.UserData{
		ID:           userID,
		Username:     req.Username,
		Password:     hashPassword(req.Password),
		Nickname:     req.Nickname,
		Avatar:       "🎮",
		TotalGames:   0,
		Wins:         0,
		OnlineStatus: true,
		LastLogin:    time.Now().Unix(),
		CreatedAt:    time.Now().Unix(),
		UpdatedAt:    time.Now().Unix(),
	}

	config.Store.Users[userID] = user

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "注册成功",
		"data": gin.H{
			"user_id":  userID,
			"username": user.Username,
			"nickname": user.Nickname,
			"avatar":   user.Avatar,
		},
	})
}

// Login 用户登录
func Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	config.Store.Mu.Lock()
	defer config.Store.Mu.Unlock()

	// 查找用户
	var foundUser *config.UserData
	for _, user := range config.Store.Users {
		if user.Username == req.Username {
			foundUser = user
			break
		}
	}

	if foundUser == nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "用户名或密码错误"})
		return
	}

	// 验证密码
	if foundUser.Password != hashPassword(req.Password) {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "用户名或密码错误"})
		return
	}

	// 更新登录状态
	foundUser.OnlineStatus = true
	foundUser.LastLogin = time.Now().Unix()
	foundUser.UpdatedAt = time.Now().Unix()

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "登录成功",
		"data": gin.H{
			"user_id":       foundUser.ID,
			"username":      foundUser.Username,
			"nickname":      foundUser.Nickname,
			"avatar":        foundUser.Avatar,
			"total_games":   foundUser.TotalGames,
			"wins":          foundUser.Wins,
			"online_status": foundUser.OnlineStatus,
		},
	})
}

// GetUserProfile 获取用户信息
func GetUserProfile(c *gin.Context) {
	userID := c.Param("id")

	config.Store.Mu.RLock()
	defer config.Store.Mu.RUnlock()

	user, exists := config.Store.Users[userID]
	if !exists {
		c.JSON(http.StatusNotFound, gin.H{"error": "用户不存在"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"data": gin.H{
			"user_id":       user.ID,
			"username":      user.Username,
			"nickname":      user.Nickname,
			"avatar":        user.Avatar,
			"total_games":   user.TotalGames,
			"wins":          user.Wins,
			"win_rate":      calculateWinRate(user.TotalGames, user.Wins),
			"online_status": user.OnlineStatus,
		},
	})
}

// UpdateProfile 更新用户信息
func UpdateProfile(c *gin.Context) {
	var req UpdateProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	config.Store.Mu.Lock()
	defer config.Store.Mu.Unlock()

	user, exists := config.Store.Users[req.UserID]
	if !exists {
		c.JSON(http.StatusNotFound, gin.H{"error": "用户不存在"})
		return
	}

	if req.Nickname != "" {
		user.Nickname = req.Nickname
	}
	if req.Avatar != "" {
		user.Avatar = req.Avatar
	}
	user.UpdatedAt = time.Now().Unix()

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "更新成功",
		"data": gin.H{
			"nickname": user.Nickname,
			"avatar":   user.Avatar,
		},
	})
}

// Logout 用户登出
func Logout(c *gin.Context) {
	userID := c.Param("id")

	config.Store.Mu.Lock()
	defer config.Store.Mu.Unlock()

	if user, exists := config.Store.Users[userID]; exists {
		user.OnlineStatus = false
		user.UpdatedAt = time.Now().Unix()
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "登出成功",
	})
}

// GetUserStats 获取用户统计
func GetUserStats(c *gin.Context) {
	userID := c.Param("id")

	config.Store.Mu.RLock()
	defer config.Store.Mu.RUnlock()

	user, exists := config.Store.Users[userID]
	if !exists {
		c.JSON(http.StatusNotFound, gin.H{"error": "用户不存在"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"data": gin.H{
			"total_games": user.TotalGames,
			"wins":        user.Wins,
			"losses":      user.TotalGames - user.Wins,
			"win_rate":    calculateWinRate(user.TotalGames, user.Wins),
		},
	})
}

// GetLeaderboard 获取排行榜
func GetLeaderboard(c *gin.Context) {
	config.Store.Mu.RLock()
	defer config.Store.Mu.RUnlock()

	type UserStats struct {
		UserID   string `json:"user_id"`
		Nickname string `json:"nickname"`
		Avatar   string `json:"avatar"`
		Wins     int    `json:"wins"`
		Games    int    `json:"games"`
		WinRate  string `json:"win_rate"`
	}

	stats := make([]UserStats, 0)
	for _, user := range config.Store.Users {
		if user.TotalGames > 0 {
			stats = append(stats, UserStats{
				UserID:   user.ID,
				Nickname: user.Nickname,
				Avatar:   user.Avatar,
				Wins:     user.Wins,
				Games:    user.TotalGames,
				WinRate:  calculateWinRate(user.TotalGames, user.Wins),
			})
		}
	}

	// 按胜场排序
	for i := 0; i < len(stats); i++ {
		for j := i + 1; j < len(stats); j++ {
			if stats[j].Wins > stats[i].Wins {
				stats[i], stats[j] = stats[j], stats[i]
			}
		}
	}

	// 只返回前10名
	if len(stats) > 10 {
		stats = stats[:10]
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"data": stats,
	})
}

// calculateWinRate 计算胜率
func calculateWinRate(total, wins int) string {
	if total == 0 {
		return "0%"
	}
	rate := float64(wins) / float64(total) * 100
	return fmt.Sprintf("%.1f%%", rate)
}
