package models

import (
	"time"

	"devil-wheel/config"
)

// 房间状态
const (
	RoomStatusWaiting  = "waiting"
	RoomStatusPlaying  = "playing"
	RoomStatusFinished = "finished"
)

// 房间模型
type Room struct {
	ID        string `gorm:"primaryKey;type:varchar(36)" json:"id"`
	Name      string `gorm:"type:varchar(100)" json:"name"`
	MaxPlayers int   `gorm:"default:4" json:"max_players"`
	Status    string `gorm:"type:varchar(20);default:'waiting'" json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	// 关联的玩家（一对多）
	Players []Player `gorm:"foreignKey:RoomID" json:"players"`
	// 关联的游戏（一对一）
	Game *Game `gorm:"foreignKey:RoomID" json:"game,omitempty"`
}

// 玩家模型
type Player struct {
	ID       string `gorm:"primaryKey;type:varchar(36)" json:"id"`
	RoomID   string `gorm:"type:varchar(36);index" json:"room_id"`
	Name     string `gorm:"type:varchar(50)" json:"name"`
	Health   int    `gorm:"default:100" json:"health"`
	IsAlive  bool   `gorm:"default:true" json:"is_alive"`
	Position int    `gorm:"default:0" json:"position"` // 在房间中的位置
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	// 关联的道具（一对多）
	Items []PlayerItem `gorm:"foreignKey:PlayerID" json:"items"`
}

// 玩家道具模型
type PlayerItem struct {
	ID       uint   `gorm:"primaryKey" json:"id"`
	PlayerID string `gorm:"type:varchar(36);index" json:"player_id"`
	ItemType string `gorm:"type:varchar(20)" json:"item_type"`
	Quantity int    `gorm:"default:1" json:"quantity"`
}

// 游戏模型
type Game struct {
	ID            uint      `gorm:"primaryKey" json:"id"`
	RoomID        string    `gorm:"type:varchar(36);uniqueIndex" json:"room_id"`
	CurrentPlayer int       `gorm:"default:0" json:"current_player"` // 当前玩家索引
	Round         int       `gorm:"default:1" json:"round"`
	Status        string    `gorm:"type:varchar(20);default:'waiting'" json:"status"`
	Bullets       string    `gorm:"type:text" json:"bullets"` // JSON格式存储子弹序列
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

// 道具配置模型
type ItemConfig struct {
	ID          uint    `gorm:"primaryKey" json:"id"`
	Type        string  `gorm:"type:varchar(20);unique" json:"type"`
	Name        string  `gorm:"type:varchar(50)" json:"name"`
	Description string  `gorm:"type:varchar(200)" json:"description"`
	Probability float64 `gorm:"type:decimal(5,4)" json:"probability"` // 出现概率
	MaxQuantity int     `gorm:"default:1" json:"max_quantity"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// 游戏配置模型
type GameConfig struct {
	ID         uint    `gorm:"primaryKey" json:"id"`
	Key        string  `gorm:"type:varchar(50);unique" json:"key"`
	Value      string  `gorm:"type:text" json:"value"`
	Category   string  `gorm:"type:varchar(20)" json:"category"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

// 自动迁移数据库表
func AutoMigrate() error {
	return config.DB.AutoMigrate(
		&Room{},
		&Player{},
		&PlayerItem{},
		&Game{},
		&ItemConfig{},
		&GameConfig{},
	)
}