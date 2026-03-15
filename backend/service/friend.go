package service

import (
	"net/http"
	"time"

	"devil-wheel/config"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// 好友相关请求
type AddFriendRequest struct {
	UserID       string `json:"user_id" binding:"required"`
	FriendID     string `json:"friend_id" binding:"required"`
	FriendUsername string `json:"friend_username"`
}

type FriendResponseRequest struct {
	RequestID string `json:"request_id" binding:"required"`
	Accept    bool   `json:"accept"`
}

// SearchUser 搜索用户
func SearchUser(c *gin.Context) {
	keyword := c.Query("keyword")
	if keyword == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请输入搜索关键词"})
		return
	}

	config.Store.Mu.RLock()
	defer config.Store.Mu.RUnlock()

	results := make([]gin.H, 0)
	for _, user := range config.Store.Users {
		if user.Username == keyword || user.Nickname == keyword {
			results = append(results, gin.H{
				"user_id":       user.ID,
				"username":      user.Username,
				"nickname":      user.Nickname,
				"avatar":        user.Avatar,
				"online_status": user.OnlineStatus,
			})
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"data": results,
	})
}

// AddFriend 添加好友
func AddFriend(c *gin.Context) {
	var req AddFriendRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	config.FriendMu.Lock()
	defer config.FriendMu.Unlock()

	// 查找目标用户
	var targetUserID string
	if req.FriendID != "" {
		targetUserID = req.FriendID
	} else if req.FriendUsername != "" {
		for _, user := range config.Store.Users {
			if user.Username == req.FriendUsername {
				targetUserID = user.ID
				break
			}
		}
	}

	if targetUserID == "" {
		c.JSON(http.StatusNotFound, gin.H{"error": "用户不存在"})
		return
	}

	if targetUserID == req.UserID {
		c.JSON(http.StatusBadRequest, gin.H{"error": "不能添加自己为好友"})
		return
	}

	// 检查是否已经是好友
	if friends, exists := config.Store.Friends[req.UserID]; exists {
		for _, fid := range friends {
			if fid == targetUserID {
				c.JSON(http.StatusBadRequest, gin.H{"error": "已经是好友了"})
				return
			}
		}
	}

	// 检查是否已有待处理的请求
	for _, fr := range config.FriendRequests {
		if fr.FromUserID == req.UserID && fr.ToUserID == targetUserID && fr.Status == "pending" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "好友请求已发送"})
			return
		}
	}

	// 创建好友请求
	requestID := uuid.New().String()
	request := &config.FriendRequest{
		ID:        requestID,
		FromUserID: req.UserID,
		ToUserID:   targetUserID,
		Status:     "pending",
		CreatedAt:  time.Now().Unix(),
	}

	config.FriendRequests[requestID] = request

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "好友请求已发送",
		"data": gin.H{
			"request_id": requestID,
		},
	})
}

// GetFriendRequests 获取好友请求列表
func GetFriendRequests(c *gin.Context) {
	userID := c.Param("userId")

	config.FriendMu.RLock()
	defer config.FriendMu.RUnlock()

	requests := make([]gin.H, 0)
	for _, fr := range config.FriendRequests {
		if fr.ToUserID == userID && fr.Status == "pending" {
			fromUser := config.Store.Users[fr.FromUserID]
			if fromUser != nil {
				requests = append(requests, gin.H{
					"request_id":   fr.ID,
					"from_user_id": fr.FromUserID,
					"from_nickname": fromUser.Nickname,
					"from_avatar":  fromUser.Avatar,
					"created_at":   fr.CreatedAt,
				})
			}
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"data": requests,
	})
}

// RespondFriendRequest 响应好友请求
func RespondFriendRequest(c *gin.Context) {
	var req FriendResponseRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	config.FriendMu.Lock()
	defer config.FriendMu.Unlock()

	request, exists := config.FriendRequests[req.RequestID]
	if !exists {
		c.JSON(http.StatusNotFound, gin.H{"error": "请求不存在"})
		return
	}

	if req.Accept {
		// 接受请求，添加双向好友关系
		request.Status = "accepted"

		// A添加B
		if friends, ok := config.Store.Friends[request.FromUserID]; ok {
			config.Store.Friends[request.FromUserID] = append(friends, request.ToUserID)
		} else {
			config.Store.Friends[request.FromUserID] = []string{request.ToUserID}
		}

		// B添加A
		if friends, ok := config.Store.Friends[request.ToUserID]; ok {
			config.Store.Friends[request.ToUserID] = append(friends, request.FromUserID)
		} else {
			config.Store.Friends[request.ToUserID] = []string{request.FromUserID}
		}

		c.JSON(http.StatusOK, gin.H{
			"code":    200,
			"message": "已添加好友",
		})
	} else {
		// 拒绝请求
		request.Status = "rejected"
		c.JSON(http.StatusOK, gin.H{
			"code":    200,
			"message": "已拒绝请求",
		})
	}
}

// GetFriendList 获取好友列表
func GetFriendList(c *gin.Context) {
	userID := c.Param("userId")

	config.Store.Mu.RLock()
	defer config.Store.Mu.RUnlock()

	friends := make([]gin.H, 0)
	if friendIDs, exists := config.Store.Friends[userID]; exists {
		for _, friendID := range friendIDs {
			if friend, ok := config.Store.Users[friendID]; ok {
				friends = append(friends, gin.H{
					"user_id":       friend.ID,
					"nickname":      friend.Nickname,
					"avatar":        friend.Avatar,
					"online_status": friend.OnlineStatus,
					"total_games":   friend.TotalGames,
					"wins":          friend.Wins,
				})
			}
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"data": friends,
	})
}

// RemoveFriend 删除好友
func RemoveFriend(c *gin.Context) {
	userID := c.Param("userId")
	friendID := c.Param("friendId")

	config.Store.Mu.Lock()
	defer config.Store.Mu.Unlock()

	// 从用户的好友列表中移除
	if friends, exists := config.Store.Friends[userID]; exists {
		newFriends := make([]string, 0)
		for _, fid := range friends {
			if fid != friendID {
				newFriends = append(newFriends, fid)
			}
		}
		config.Store.Friends[userID] = newFriends
	}

	// 从对方的好友列表中移除
	if friends, exists := config.Store.Friends[friendID]; exists {
		newFriends := make([]string, 0)
		for _, fid := range friends {
			if fid != userID {
				newFriends = append(newFriends, fid)
			}
		}
		config.Store.Friends[friendID] = newFriends
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "已删除好友",
	})
}

// GetOnlineFriends 获取在线好友
func GetOnlineFriends(c *gin.Context) {
	userID := c.Param("userId")

	config.Store.Mu.RLock()
	defer config.Store.Mu.RUnlock()

	onlineFriends := make([]gin.H, 0)
	if friendIDs, exists := config.Store.Friends[userID]; exists {
		for _, friendID := range friendIDs {
			if friend, ok := config.Store.Users[friendID]; ok && friend.OnlineStatus {
				onlineFriends = append(onlineFriends, gin.H{
					"user_id":  friend.ID,
					"nickname": friend.Nickname,
					"avatar":   friend.Avatar,
				})
			}
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"data": onlineFriends,
	})
}
