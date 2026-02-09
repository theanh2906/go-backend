package websocket

import "net/http"

// ServeWs handles socket.io transport requests.
func ServeWs(hub *Hub, w http.ResponseWriter, r *http.Request) {
	hub.ServeHTTP(w, r)
}
