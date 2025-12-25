package controller

import (
	"fmt"
	"net/http"
	"site/config"
	"site/models"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

// Upgrader handles HTTP → WebSocket upgrade
var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

// Client represents a connected user
type Client struct {
	Conn    *websocket.Conn
	ID      uint
	IsAdmin bool
}

// Hub manages separate admin and user clients
type Hub struct {
	Users  map[uint]*Client
	Admins map[uint]*Client
	Mu     sync.Mutex
}

var ChatHub = Hub{
	Users:  make(map[uint]*Client),
	Admins: make(map[uint]*Client),
}

func HandleChat(c *gin.Context) {
	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		return
	}

	// Get user ID (handle numeric types)
	userIDRaw, _ := c.Get("user_id")
	var userID uint
	switch v := userIDRaw.(type) {
	case float64:
		userID = uint(v)
	case int:
		userID = uint(v)
	case int64:
		userID = uint(v)
	case uint:
		userID = v
	case string:
		if n, err := strconv.ParseUint(v, 10, 64); err == nil {
			userID = uint(n)
		} else {
			conn.Close()
			return
		}
	default:
		conn.Close()
		return
	}

	// Get isAdmin flag robustly
	isAdmin := false
	if val, ok := c.Get("is_admin"); ok {
		switch v := val.(type) {
		case bool:
			isAdmin = v
		case string:
			lv := strings.ToLower(v)
			isAdmin = (lv == "true" || lv == "1")
		case float64:
			isAdmin = v != 0
		case int:
			isAdmin = v != 0
		case int64:
			isAdmin = v != 0
		case uint:
			isAdmin = v != 0
		default:
			isAdmin = false
		}
	}

	client := &Client{Conn: conn, ID: userID, IsAdmin: isAdmin}

	// Register client in correct map (log it)
	ChatHub.Mu.Lock()
	if isAdmin {
		ChatHub.Admins[userID] = client
		fmt.Printf("Registered admin connection: userID=%d\n", userID)
	} else {
		ChatHub.Users[userID] = client
		fmt.Printf("Registered user connection: userID=%d\n", userID)
	}
	ChatHub.Mu.Unlock()

	// If admin connected, deliver recent pending messages addressed to admin (receiver_id = 1)
	if isAdmin {
		var pending []models.Message
		if err := config.DB.
			Where("receiver_id = ?", 1).
			Order("created_at asc").
			Limit(500).
			Find(&pending).Error; err == nil {
			fmt.Printf("Delivering %d pending messages to admin %d\n", len(pending), userID)
			for _, m := range pending {
				if err := conn.WriteJSON(m); err != nil {
					fmt.Printf("Failed sending pending msg %d to admin %d: %v\n", m.ID, userID, err)
				}
			}
		} else {
			fmt.Printf("DB error loading pending messages for admin %d: %v\n", userID, err)
		}
	}

	// Listen for messages
	go func() {
		defer func() {
			ChatHub.Mu.Lock()
			if isAdmin {
				delete(ChatHub.Admins, userID)
				fmt.Printf("Unregistered admin: %d\n", userID)
			} else {
				delete(ChatHub.Users, userID)
				fmt.Printf("Unregistered user: %d\n", userID)
			}
			ChatHub.Mu.Unlock()
			conn.Close()
		}()

		for {
			var msgData map[string]interface{}
			if err := conn.ReadJSON(&msgData); err != nil {
				fmt.Println("ReadJSON error:", err)
				break
			}

			// parse is_admin from incoming payload robustly
			isAdminReq := false
			if v, ok := msgData["is_admin"]; ok {
				switch t := v.(type) {
				case bool:
					isAdminReq = t
				case string:
					lv := strings.ToLower(t)
					isAdminReq = (lv == "true" || lv == "1")
				case float64:
					isAdminReq = t != 0
				case int:
					isAdminReq = t != 0
				default:
					isAdminReq = false
				}
			}

			// parse content
			content, ok := msgData["content"].(string)
			if !ok || content == "" {
				continue
			}

			// parse receiver id (if provided) robustly
			var targetID uint
			if isAdminReq {
				if v, ok := msgData["receiver_id"]; ok {
					switch t := v.(type) {
					case float64:
						targetID = uint(t)
					case int:
						targetID = uint(t)
					case string:
						if n, err := strconv.ParseUint(t, 10, 64); err == nil {
							targetID = uint(n)
						} else {
							targetID = 0
						}
					default:
						targetID = 0
					}
				} else {
					targetID = 0
				}
			} else {
				// broadcast to admins; store receiver as admin id placeholder (1) if needed
				targetID = 1
			}

			newMsg := models.Message{
				SenderID:   userID,
				ReceiverID: targetID,
				Content:    content,
				IsAdmin:    isAdminReq,
				CreatedAt:  time.Now(),
			}

			// Save to DB
			if err := config.DB.Create(&newMsg).Error; err != nil {
				fmt.Println("Failed to save message:", err)
			}

			// Send to receiver(s)
			ChatHub.Mu.Lock()
			if isAdminReq {
				// Admin → user
				if target, ok := ChatHub.Users[targetID]; ok {
					if err := target.Conn.WriteJSON(newMsg); err != nil {
						fmt.Printf("WriteJSON to user %d failed: %v\n", targetID, err)
					} else {
						fmt.Printf("Sent message %d -> user %d\n", newMsg.ID, targetID)
					}
				} else {
					fmt.Printf("Target user not connected: %d\n", targetID)
				}
			} else {
				// User → all admins
				fmt.Printf("Broadcasting message %d from user %d to %d admins\n", newMsg.ID, userID, len(ChatHub.Admins))
				if len(ChatHub.Admins) == 0 {
					fmt.Println("No admins connected to receive message")
				}
				for aid, admin := range ChatHub.Admins {
					if admin == nil || admin.Conn == nil {
						fmt.Printf("admin %d has nil conn\n", aid)
						continue
					}
					if err := admin.Conn.WriteJSON(newMsg); err != nil {
						fmt.Printf("WriteJSON to admin %d failed: %v\n", aid, err)
					} else {
						fmt.Printf("Sent message %d -> admin %d\n", newMsg.ID, aid)
					}
				}
			}

			// Echo back to sender
			if isAdmin {
				if sender, ok := ChatHub.Admins[userID]; ok {
					if err := sender.Conn.WriteJSON(newMsg); err != nil {
						fmt.Println("Echo write to admin sender failed:", err)
					}
				}
			} else {
				if sender, ok := ChatHub.Users[userID]; ok {
					if err := sender.Conn.WriteJSON(newMsg); err != nil {
						fmt.Println("Echo write to user sender failed:", err)
					}
				}
			}
			ChatHub.Mu.Unlock()
		}
	}()
}

func GetChatHistory(c *gin.Context) {
	userID := c.Param("userID")
	var messages []models.Message

	config.DB.Where("(sender_id = ? AND receiver_id = ?) OR (sender_id = ? AND receiver_id = ?)",
		1, userID, userID, 1).
		Order("created_at asc").
		Find(&messages)

	c.JSON(200, messages)
}
