package websocket

import (
	"net/http"
	"time"

	"github.com/google/uuid"
	socketio "github.com/googollee/go-socket.io"
	"github.com/googollee/go-socket.io/engineio"
	"github.com/googollee/go-socket.io/engineio/transport"
	"github.com/googollee/go-socket.io/engineio/transport/polling"
	"github.com/googollee/go-socket.io/engineio/transport/websocket"
	"github.com/theanh2906/go-backend/pkg/logger"
)

// Hub wraps the socket.io server for broadcast operations.
type Hub struct {
	server *socketio.Server
}

// NewHub creates a new socket.io hub with the given path.
func NewHub(path string) *Hub {
	_ = path // Note: path parameter kept for API compatibility but not used in go-socket.io
	server := socketio.NewServer(&engineio.Options{
		PingTimeout:  60 * time.Second,
		PingInterval: 25 * time.Second,
		Transports: []transport.Transport{
			polling.Default,
			websocket.Default,
		},
	})

	hub := &Hub{server: server}
	hub.registerHandlers()
	return hub
}

// Run starts the socket.io server loop.
func (h *Hub) Run() {
	if err := h.server.Serve(); err != nil && err != http.ErrServerClosed {
		logger.Error().Err(err).Msg("Socket.IO server error")
	}
}

// Close shuts down the socket.io server.
func (h *Hub) Close() {
	if err := h.server.Close(); err != nil {
		logger.Error().Err(err).Msg("Error closing Socket.IO server")
	}
}

// ServeHTTP handles socket.io requests.
func (h *Hub) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	h.server.ServeHTTP(w, r)
}

// Broadcast sends an event to all connected clients.
func (h *Hub) Broadcast(msg Message) {
	h.server.BroadcastToNamespace("/", msg.Type, msg.Data)
}

// BroadcastToRoom sends an event to all clients in a room.
func (h *Hub) BroadcastToRoom(room string, msg Message) {
	if room == "" {
		return
	}
	h.server.BroadcastToRoom("/", room, msg.Type, msg.Data)
}

func (h *Hub) registerHandlers() {
	h.server.OnConnect("/", func(s socketio.Conn) error {
		userID := ""
		url := s.URL()
		userID = (&url).Query().Get("userId")
		if userID == "" {
			userID = uuid.New().String()
		}
		s.SetContext(userID)

		s.Emit("ready", map[string]string{"status": "connected"})
		logger.Info().Str("userId", userID).Msg("Socket.IO client connected")
		return nil
	})

	h.server.OnDisconnect("/", func(s socketio.Conn, reason string) {
		logger.Info().Str("userId", getUserID(s)).Str("reason", reason).Msg("Socket.IO client disconnected")
	})

	h.server.OnError("/", func(s socketio.Conn, err error) {
		logger.Error().Err(err).Str("userId", getUserID(s)).Msg("Socket.IO error")
	})

	h.server.OnEvent("/", "join-room", func(s socketio.Conn, payload interface{}) {
		parsedRoom, _ := parseRoomPayload(payload)
		if parsedRoom == "" {
			return
		}
		s.Join(parsedRoom)
		h.server.BroadcastToRoom("/", parsedRoom, "user-joined", map[string]string{
			"userId": getUserID(s),
			"room":   parsedRoom,
		})
		logger.Info().Str("room", parsedRoom).Str("userId", getUserID(s)).Msg("Client joined room")
	})

	h.server.OnEvent("/", "leave-room", func(s socketio.Conn, payload interface{}) {
		parsedRoom, _ := parseRoomPayload(payload)
		if parsedRoom == "" {
			return
		}
		s.Leave(parsedRoom)
		h.server.BroadcastToRoom("/", parsedRoom, "user-left", map[string]string{
			"userId": getUserID(s),
			"room":   parsedRoom,
		})
		logger.Info().Str("room", parsedRoom).Str("userId", getUserID(s)).Msg("Client left room")
	})

	h.server.OnEvent("/", "sync-data", func(s socketio.Conn, data interface{}) {
		s.Emit("sync-response", data)
	})

	h.server.OnEvent("/", "execute-command", func(s socketio.Conn, data interface{}) {
		logger.Info().Interface("data", data).Msg("Command execution requested")
	})

	h.server.OnEvent("/", "sync-firebase-file", func(s socketio.Conn, data interface{}) {
		logger.Info().Interface("data", data).Msg("Firebase file sync requested")
	})

	h.server.OnEvent("/", "offer", h.roomEventHandler("offer"))
	h.server.OnEvent("/", "answer", h.roomEventHandler("answer"))
	h.server.OnEvent("/", "ice-candidate", h.roomEventHandler("ice-candidate"))
}

func (h *Hub) roomEventHandler(event string) func(socketio.Conn, interface{}) {
	return func(s socketio.Conn, payload interface{}) {
		room, data := parseRoomPayload(payload)
		if room == "" {
			return
		}
		if data == nil {
			data = payload
		}
		h.server.BroadcastToRoom("/", room, event, data)
	}
}

func getUserID(s socketio.Conn) string {
	if s == nil {
		return ""
	}
	if value, ok := s.Context().(string); ok {
		return value
	}
	return ""
}

func parseRoomPayload(payload interface{}) (string, interface{}) {
	switch value := payload.(type) {
	case string:
		return value, nil
	case map[string]interface{}:
		room, _ := value["room"].(string)
		if data, ok := value["data"]; ok {
			return room, data
		}
		return room, value
	case []interface{}:
		if len(value) == 0 {
			return "", nil
		}
		room, _ := value[0].(string)
		if len(value) > 1 {
			return room, value[1]
		}
		return room, nil
	default:
		return "", nil
	}
}
