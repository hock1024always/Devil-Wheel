package config

import (
	"sync"
)

// 内存存储管理器
type MemoryStore struct {
	Rooms    map[string]*RoomData
	Players  map[string]*PlayerData
	Games    map[string]*GameData
	Users    map[string]*UserData    // 注册用户
	Friends  map[string][]string     // userID -> friendIDs
	Mu       sync.RWMutex
}

// 房间数据
type RoomData struct {
	ID         string
	Name       string
	MaxPlayers int
	Status     string // waiting, playing, finished
	Players    []string // player IDs in order
	CreatedAt  int64
	UpdatedAt  int64
}

// 玩家数据 (游戏内临时数据)
type PlayerData struct {
	ID          string
	RoomID      string
	UserID      string // 关联的注册用户ID
	Name        string
	Health      int
	MaxHealth   int
	IsAlive     bool
	Position    int
	Items       map[string]int // item_type -> quantity
	SkipTurn    bool // 是否被跳过回合
	DamageBoost bool // 下次伤害是否翻倍
	CreatedAt   int64
	UpdatedAt   int64
}

// 用户数据 (持久化用户账户)
type UserData struct {
	ID           string
	Username     string // 用户名
	Password     string // 密码(简单存储，生产环境应加密)
	Nickname     string // 昵称
	Avatar       string // 头像URL或emoji
	TotalGames   int    // 总游戏场次
	Wins         int    // 获胜场次
	OnlineStatus bool   // 在线状态
	LastLogin    int64  // 最后登录时间
	CreatedAt    int64
	UpdatedAt    int64
}

// 游戏数据
type GameData struct {
	RoomID        string
	CurrentPlayer int // 当前玩家索引
	CurrentRound  int // 当前局数 (1-3)
	Bullets       []BulletData
	TotalBullets  int // 本局总子弹数
	RealBullets   int // 实弹数量
	FakeBullets   int // 空弹数量
	Status        string // playing, finished
	Winner        string // 获胜者ID
	RoundWins     map[string]int // 玩家ID -> 胜场数
	CreatedAt     int64
	UpdatedAt     int64
}

// 子弹数据
type BulletData struct {
	Type string // "real" or "fake"
	Used bool
}

// 聊天消息
type ChatMessage struct {
	RoomID     string
	PlayerID   string
	PlayerName string
	Message    string
	Timestamp  int64
}

// 好友请求
type FriendRequest struct {
	ID         string
	FromUserID string
	ToUserID   string
	Status     string // pending, accepted, rejected
	CreatedAt  int64
}

// 全局存储实例
var Store = &MemoryStore{
	Rooms:   make(map[string]*RoomData),
	Players: make(map[string]*PlayerData),
	Games:   make(map[string]*GameData),
	Users:   make(map[string]*UserData),
	Friends: make(map[string][]string),
}

// 好友请求存储
var FriendRequests = make(map[string]*FriendRequest)
var FriendMu sync.RWMutex

// 聊天消息存储
var ChatMessages = make(map[string][]ChatMessage) // roomID -> messages
var ChatMu sync.RWMutex

// WebSocket连接管理
type WSConnection struct {
	RoomID   string
	PlayerID string
	UserID   string
}

var WSConnections = make(map[string]*WSConnection) // playerID -> connection
var WSMu sync.RWMutex
