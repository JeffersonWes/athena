package service

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"
	"github.com/nats-io/nats.go"
)

type WebSocketService struct {
	clients    map[uuid.UUID]map[*websocket.Conn]bool // userID -> connections
	clientsMux sync.RWMutex
	upgrader   websocket.Upgrader
	natsConn   *nats.Conn
}

type NotificationMessage struct {
	Type      string      `json:"type"`
	Title     string      `json:"title"`
	Message   string      `json:"message"`
	Data      interface{} `json:"data,omitempty"`
	Timestamp time.Time   `json:"timestamp"`
}

type ClientMessage struct {
	Type string      `json:"type"`
	Data interface{} `json:"data,omitempty"`
}

type ConnectionStats struct {
	TotalConnections int         `json:"total_connections"`
	ActiveUsers      []uuid.UUID `json:"active_users"`
}

func NewWebSocketService(natsConn *nats.Conn) *WebSocketService {
	ws := &WebSocketService{
		clients:  make(map[uuid.UUID]map[*websocket.Conn]bool),
		natsConn: natsConn,
		upgrader: websocket.Upgrader{
			CheckOrigin: func(r *http.Request) bool {
				// Allow connections from any origin in development
				// In production, implement proper origin checking
				return true
			},
			ReadBufferSize:  1024,
			WriteBufferSize: 1024,
		},
	}

	// Subscribe to NATS subjects for real-time notifications
	if natsConn != nil {
		ws.subscribeToNATSEvents()
	}

	return ws
}

func (ws *WebSocketService) subscribeToNATSEvents() {
	// Subscribe to substitution notifications
	ws.natsConn.Subscribe("acadsync.substitution.substitution.created", func(msg *nats.Msg) {
		log.Printf("Received substitution event: %s", string(msg.Data))
		
		var event SubstitutionEvent
		if err := json.Unmarshal(msg.Data, &event); err != nil {
			log.Printf("Error unmarshaling substitution event: %v", err)
			return
		}
		
		// Convert to notification message
		notification := NotificationMessage{
			Type:      "substitution_created",
			Title:     "Substitution Created",
			Message:   fmt.Sprintf("%s will substitute for %s in %s", event.SubstituteTeacher, event.AbsentTeacher, event.SubjectName),
			Data:      event,
			Timestamp: event.Timestamp,
		}
		log.Printf("Broadcasting substitution notification to all clients")
		ws.broadcastToSection(notification)
	})

	// Subscribe to on-duty notifications
	ws.natsConn.Subscribe("onduty.status_changed", func(msg *nats.Msg) {
		var notification NotificationMessage
		if err := json.Unmarshal(msg.Data, &notification); err != nil {
			log.Printf("Error unmarshaling on-duty notification: %v", err)
			return
		}
		ws.broadcastToUser(notification)
	})

	// Subscribe to general announcements
	ws.natsConn.Subscribe("announcement.created", func(msg *nats.Msg) {
		var notification NotificationMessage
		if err := json.Unmarshal(msg.Data, &notification); err != nil {
			log.Printf("Error unmarshaling announcement: %v", err)
			return
		}
		ws.broadcastToAll(notification)
	})
}

func (ws *WebSocketService) HandleWebSocket(w http.ResponseWriter, r *http.Request, userID uuid.UUID) {
	conn, err := ws.upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("WebSocket upgrade error: %v", err)
		return
	}
	defer conn.Close()

	// Register client
	ws.registerClient(userID, conn)
	defer ws.unregisterClient(userID, conn)

	// Send welcome message
	welcomeMsg := NotificationMessage{
		Type:      "connection",
		Title:     "Connected",
		Message:   "WebSocket connection established",
		Timestamp: time.Now(),
	}
	ws.sendToConnection(conn, welcomeMsg)

	// Handle incoming messages and keep connection alive
	ws.handleConnection(conn, userID)
}

func (ws *WebSocketService) registerClient(userID uuid.UUID, conn *websocket.Conn) {
	ws.clientsMux.Lock()
	defer ws.clientsMux.Unlock()

	if ws.clients[userID] == nil {
		ws.clients[userID] = make(map[*websocket.Conn]bool)
	}
	ws.clients[userID][conn] = true

	log.Printf("Client registered: userID=%s, total connections=%d", userID, len(ws.clients[userID]))
}

func (ws *WebSocketService) unregisterClient(userID uuid.UUID, conn *websocket.Conn) {
	ws.clientsMux.Lock()
	defer ws.clientsMux.Unlock()

	if connections, exists := ws.clients[userID]; exists {
		delete(connections, conn)
		if len(connections) == 0 {
			delete(ws.clients, userID)
		}
	}

	log.Printf("Client unregistered: userID=%s", userID)
}

func (ws *WebSocketService) handleConnection(conn *websocket.Conn, userID uuid.UUID) {
	// Set read deadline and pong handler for keepalive
	conn.SetReadDeadline(time.Now().Add(60 * time.Second))
	conn.SetPongHandler(func(string) error {
		conn.SetReadDeadline(time.Now().Add(60 * time.Second))
		return nil
	})

	// Start ping ticker
	ticker := time.NewTicker(54 * time.Second)
	defer ticker.Stop()

	// Handle messages in separate goroutine
	go func() {
		for range ticker.C {
			conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if err := conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}()

	// Read messages from client
	for {
		var msg ClientMessage
		err := conn.ReadJSON(&msg)
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("WebSocket error: %v", err)
			}
			break
		}

		// Handle client messages (e.g., subscription requests)
		ws.handleClientMessage(conn, userID, msg)
	}
}

func (ws *WebSocketService) handleClientMessage(conn *websocket.Conn, userID uuid.UUID, msg ClientMessage) {
	switch msg.Type {
	case "ping":
		response := NotificationMessage{
			Type:      "pong",
			Message:   "pong",
			Data:      map[string]interface{}{}, // Empty map instead of nil
			Timestamp: time.Now(),
		}
		ws.sendToConnection(conn, response)
	case "subscribe":
		// Handle subscription to specific channels
		log.Printf("User %s subscribed to: %v", userID, msg.Data)
	default:
		log.Printf("Unknown message type from user %s: %s", userID, msg.Type)
	}
}

func (ws *WebSocketService) sendToConnection(conn *websocket.Conn, message NotificationMessage) {
	conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
	if err := conn.WriteJSON(message); err != nil {
		log.Printf("Error sending message: %v", err)
	}
}

func (ws *WebSocketService) sendToUser(userID uuid.UUID, message NotificationMessage) {
	ws.clientsMux.RLock()
	connections, exists := ws.clients[userID]
	ws.clientsMux.RUnlock()

	if !exists {
		return
	}

	for conn := range connections {
		go ws.sendToConnection(conn, message)
	}
}

// SendToUser sends a notification to a specific user
func (ws *WebSocketService) sendToUserWithCallback(userID uuid.UUID, message NotificationMessage, callback func(c *websocket.Conn, uid uuid.UUID)) {
	ws.clientsMux.RLock()
	connections, exists := ws.clients[userID]
	ws.clientsMux.RUnlock()

	if !exists {
		return
	}

	for conn := range connections {
		go ws.sendToConnection(conn, message)
	}
}

// SendToUsers sends a notification to multiple users
func (ws *WebSocketService) SendToUsers(userIDs []uuid.UUID, message NotificationMessage) {
	for _, userID := range userIDs {
		ws.sendToUser(userID, message)
	}
}

// broadcastToAll sends a message to all connected clients
func (ws *WebSocketService) broadcastToAll(message NotificationMessage) {
	ws.clientsMux.RLock()
	defer ws.clientsMux.RUnlock()

	for userID, connections := range ws.clients {
		for conn := range connections {
			go func(c *websocket.Conn, uid uuid.UUID) {
				ws.sendToConnection(c, message)
			}(conn, userID)
		}
	}
}

// broadcastToSection sends a message to all users in a section (placeholder)
func (ws *WebSocketService) broadcastToSection(message NotificationMessage) {
	// TODO: Implement section-based broadcasting
	// This would require section information in the message or client registration
	ws.broadcastToAll(message)
}

// broadcastToUser sends a message to a specific user (from NATS)
func (ws *WebSocketService) broadcastToUser(message NotificationMessage) {
	// Extract user ID from message data
	if data, ok := message.Data.(map[string]interface{}); ok {
		if userIDStr, ok := data["user_id"].(string); ok {
			if userID, err := uuid.Parse(userIDStr); err == nil {
				ws.sendToUser(userID, message)
			}
		}
	}
}

// GetConnectedUsers returns the list of currently connected user IDs
func (ws *WebSocketService) GetConnectedUsers() []uuid.UUID {
	ws.clientsMux.RLock()
	defer ws.clientsMux.RUnlock()

	userIDs := make([]uuid.UUID, 0, len(ws.clients))
	for userID := range ws.clients {
		userIDs = append(userIDs, userID)
	}
	return userIDs
}

// GetConnectionCount returns the total number of active connections
func (ws *WebSocketService) GetConnectionCount() int {
	ws.clientsMux.RLock()
	defer ws.clientsMux.RUnlock()

	count := 0
	for _, connections := range ws.clients {
		count += len(connections)
	}
	return count
}
