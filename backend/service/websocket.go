package service

import (
	"log"
	"net/http"
	"sync"

	"devil-wheel/config"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

// WebSocket连接管理器
type WSManager struct {
	clients   map[string]map[*WSClient]bool // roomID -> clients
	broadcast chan WSMessage
	mutex     sync.RWMutex
}

type WSClient struct {
	roomID   string
	playerID string
	conn     *websocket.Conn
	send     chan WSMessage
}

type WSMessage struct {
	Type   string      `json:"type"`
	Data   interface{} `json:"data"`
	RoomID string      `json:"room_id,omitempty"`
}

var wsManager = &WSManager{
	clients:   make(map[string]map[*WSClient]bool),
	broadcast: make(chan WSMessage, 1024),
}

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true // 允许跨域
	},
}

// HandleWebSocket 处理WebSocket连接
func HandleWebSocket(c *gin.Context) {
	roomID := c.Param("roomId")
	playerID := c.Query("player_id")

	// 升级HTTP连接为WebSocket
	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		log.Println("WebSocket升级失败:", err)
		return
	}

	// 创建客户端
	client := &WSClient{
		roomID:   roomID,
		playerID: playerID,
		conn:     conn,
		send:     make(chan WSMessage, 256),
	}

	// 注册客户端
	wsManager.mutex.Lock()
	if wsManager.clients[roomID] == nil {
		wsManager.clients[roomID] = make(map[*WSClient]bool)
	}
	wsManager.clients[roomID][client] = true
	wsManager.mutex.Unlock()

	// 保存连接信息
	config.WSMu.Lock()
	config.WSConnections[playerID] = &config.WSConnection{
		RoomID:   roomID,
		PlayerID: playerID,
	}
	config.WSMu.Unlock()

	log.Printf("玩家 %s 加入房间 %s 的WebSocket连接", playerID, roomID)

	// 启动读写协程
	go client.writePump()
	go client.readPump()
}

// BroadcastToRoom 广播消息到房间
func BroadcastToRoom(roomID string, message WSMessage) {
	message.RoomID = roomID
	wsManager.broadcast <- message
}

// 读取消息
func (c *WSClient) readPump() {
	defer func() {
		wsManager.mutex.Lock()
		if clients, ok := wsManager.clients[c.roomID]; ok {
			delete(clients, c)
			if len(clients) == 0 {
				delete(wsManager.clients, c.roomID)
			}
		}
		wsManager.mutex.Unlock()

		config.WSMu.Lock()
		delete(config.WSConnections, c.playerID)
		config.WSMu.Unlock()

		c.conn.Close()
	}()

	for {
		var message WSMessage
		err := c.conn.ReadJSON(&message)
		if err != nil {
			break
		}

		// 处理消息
		handleWSMessage(c.roomID, c.playerID, message)
	}
}

// 写入消息
func (c *WSClient) writePump() {
	defer c.conn.Close()

	for {
		select {
		case message, ok := <-c.send:
			if !ok {
				return
			}
			if err := c.conn.WriteJSON(message); err != nil {
				return
			}
		}
	}
}

// 处理WebSocket消息
func handleWSMessage(roomID string, playerID string, message WSMessage) {
	switch message.Type {
	case "chat":
		// 聊天消息
		if data, ok := message.Data.(map[string]interface{}); ok {
			if msg, ok := data["message"].(string); ok {
				player := config.Store.Players[playerID]
				if player != nil {
					chatMsg := config.ChatMessage{
						RoomID:     roomID,
						PlayerID:   playerID,
						PlayerName: player.Name,
						Message:    msg,
						Timestamp:  getCurrentTimestamp(),
					}

					// 保存聊天消息
					config.ChatMu.Lock()
					config.ChatMessages[roomID] = append(config.ChatMessages[roomID], chatMsg)
					// 最多保留100条消息
					if len(config.ChatMessages[roomID]) > 100 {
						config.ChatMessages[roomID] = config.ChatMessages[roomID][len(config.ChatMessages[roomID])-100:]
					}
					config.ChatMu.Unlock()

					BroadcastToRoom(roomID, WSMessage{
						Type: "chat",
						Data: chatMsg,
					})
				}
			}
		}
	case "ping":
		// 心跳
		BroadcastToRoom(roomID, WSMessage{
			Type: "pong",
			Data: gin.H{"player_id": playerID},
		})
	}
}

// 运行消息广播
func init() {
	go wsManager.run()
}

func (m *WSManager) run() {
	for {
		select {
		case message := <-m.broadcast:
			m.mutex.RLock()
			if clients, ok := m.clients[message.RoomID]; ok {
				for client := range clients {
					select {
					case client.send <- message:
					default:
						close(client.send)
						delete(clients, client)
					}
				}
			}
			m.mutex.RUnlock()
		}
	}
}

func getCurrentTimestamp() int64 {
	return 0 // 简化处理
}
