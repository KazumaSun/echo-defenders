package main

import (
	"encoding/json"
	"log"
	"net/http"
	"sync"
	"time"

	"app/internal/game"

	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true // 開発環境用。本番環境では適切に設定すること
	},
}

type Server struct {
	game    *game.Game
	clients map[*websocket.Conn]bool
	mu      sync.Mutex
}

func NewServer() *Server {
	return &Server{
		game:    game.NewGame(800, 600),
		clients: make(map[*websocket.Conn]bool),
	}
}

func (s *Server) handleWebSocket(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println("WebSocket upgrade error:", err)
		return
	}
	defer conn.Close()

	s.mu.Lock()
	s.clients[conn] = true
	s.mu.Unlock()

	defer func() {
		s.mu.Lock()
		delete(s.clients, conn)
		s.mu.Unlock()
	}()

	log.Println("Client connected")

	// クライアントからのメッセージを受信
	for {
		var msg map[string]interface{}
		err := conn.ReadJSON(&msg)
		if err != nil {
			log.Println("Read error:", err)
			break
		}

		// メッセージタイプに応じて処理
		if msgType, ok := msg["type"].(string); ok {
			s.handleMessage(msgType, msg)
		}
	}
}

func (s *Server) handleMessage(msgType string, msg map[string]interface{}) {
	s.mu.Lock()
	defer s.mu.Unlock()

	switch msgType {
	case "place_unit":
		// ユニット配置処理
		if x, ok := msg["x"].(float64); ok {
			if y, ok := msg["y"].(float64); ok {
				s.game.PlacePlayer(x, y)
				log.Printf("Unit placed at (%.2f, %.2f)", x, y)
			}
		}
	case "spawn_enemy":
		// 敵生成処理
		if x, ok := msg["x"].(float64); ok {
			if y, ok := msg["y"].(float64); ok {
				s.game.SpawnEnemy(x, y)
				log.Printf("Enemy spawned at (%.2f, %.2f)", x, y)
			}
		}
	case "upgrade_unit":
		// ユニットアップグレード処理
		log.Println("Upgrade unit requested")
	}
}

func (s *Server) gameLoop() {
	ticker := time.NewTicker(time.Second / 60) // 60 FPS
	defer ticker.Stop()

	for range ticker.C {
		s.mu.Lock()
		s.game.Update()
		state := s.game.GetState()
		s.mu.Unlock()

		// 全クライアントに状態を送信
		s.broadcast(state)
	}
}

func (s *Server) broadcast(state interface{}) {
	s.mu.Lock()
	defer s.mu.Unlock()

	data, err := json.Marshal(state)
	if err != nil {
		log.Println("Marshal error:", err)
		return
	}

	for conn := range s.clients {
		err := conn.WriteMessage(websocket.TextMessage, data)
		if err != nil {
			log.Println("Write error:", err)
			conn.Close()
			delete(s.clients, conn)
		}
	}
}

func main() {
	server := NewServer()

	// WebSocketエンドポイント
	http.HandleFunc("/ws", server.handleWebSocket)

	// 静的ファイル配信（開発用）
	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	// ゲームループを別のゴルーチンで起動
	go server.gameLoop()

	log.Println("Server starting on :8080")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatal("ListenAndServe error:", err)
	}
}
