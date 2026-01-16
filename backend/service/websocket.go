package service

import (
	"log"
	"net/http"
	"sync"

	"devil-wheel/config"
	"devil-wheel/models"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

// WebSocket连接管理器
type WSManager struct {
	clients   map[string]*WSClient // roomID -> client
	broadcast chan WSMessage       // 广播消息通道
	mutex     sync.RWMutex
}

type WSClient struct {
	roomID string
	conn   *websocket.Conn
	send   chan WSMessage
}

type WSMessage struct {
	Type    string      `json:"type"`
	Data    interface{} `json:"data"`
	RoomID  string      `json:"room_id,omitempty"`
	PlayerID string     `json:"player_id,omitempty"`
}

var wsManager = &WSManager{
	clients:   make(map[string]*WSClient),
	broadcast: make(chan WSMessage, 256),
}

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true // 允许跨域，生产环境需要限制
	},
}

// HandleWebSocket 处理WebSocket连接
func HandleWebSocket(c *gin.Context) {
	roomID := c.Param("roomId")

	// 验证房间存在
	var room models.Room
	if err := config.DB.First(&room, "id = ?", roomID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "房间不存在"})
		return
	}

	// 升级HTTP连接为WebSocket
	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		log.Println("WebSocket升级失败:", err)
		return
	}

	// 创建客户端
	client := &WSClient{
		roomID: roomID,
		conn:   conn,
		send:   make(chan WSMessage, 256),
	}

	// 注册客户端
	wsManager.mutex.Lock()
	wsManager.clients[roomID] = client
	wsManager.mutex.Unlock()

	log.Printf("玩家加入房间 %s 的WebSocket连接", roomID)

	// 启动读写协程
	go client.writePump()
	go client.readPump()
}

// 广播消息到房间
func BroadcastToRoom(roomID string, message WSMessage) {
	message.RoomID = roomID
	select {
	case wsManager.broadcast <- message:
	default:
		log.Println("广播通道已满")
	}
}

// 读取消息
func (c *WSClient) readPump() {
	defer func() {
		wsManager.mutex.Lock()
		delete(wsManager.clients, c.roomID)
		wsManager.mutex.Unlock()
		c.conn.Close()
	}()

	for {
		var message WSMessage
		err := c.conn.ReadJSON(&message)
		if err != nil {
			log.Println("读取WebSocket消息失败:", err)
			break
		}

		// 处理消息
		handleWSMessage(c.roomID, message)
	}
}

// 写入消息
func (c *WSClient) writePump() {
	defer c.conn.Close()

	for {
		select {
		case message := <-c.send:
			if err := c.conn.WriteJSON(message); err != nil {
				log.Println("写入WebSocket消息失败:", err)
				return
			}
		}
	}
}

// 处理WebSocket消息
func handleWSMessage(roomID string, message WSMessage) {
	switch message.Type {
	case "join":
		// 玩家加入消息
		BroadcastToRoom(roomID, WSMessage{
			Type: "player_joined",
			Data: message.Data,
		})
	case "game_action":
		// 游戏动作
		BroadcastToRoom(roomID, WSMessage{
			Type: "game_update",
			Data: message.Data,
		})
	default:
		log.Printf("未知消息类型: %s", message.Type)
	}
}

// 初始化WebSocket管理器
func init() {
	go wsManager.run()
}

// 运行消息广播
func (m *WSManager) run() {
	for {
		select {
		case message := <-m.broadcast:
			m.mutex.RLock()
			if client, exists := m.clients[message.RoomID]; exists {
				select {
				case client.send <- message:
				default:
					close(client.send)
					delete(m.clients, message.RoomID)
				}
			}
			m.mutex.RUnlock()
		}
	}
}