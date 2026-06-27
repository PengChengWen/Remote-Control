package main

import (
	"encoding/json"
	"flag"
	"log"
	"net/http"
	"os"
	"sync"
	"time"

	"github.com/gorilla/websocket"

	"remote-control/internal/protocol"
)

type safeConn struct {
	conn *websocket.Conn
	mu   sync.Mutex
}

func (c *safeConn) write(messageType int, data []byte) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.conn.SetWriteDeadline(time.Now().Add(5 * time.Second))
	return c.conn.WriteMessage(messageType, data)
}

func (c *safeConn) writeJSON(v interface{}) error {
	b, err := json.Marshal(v)
	if err != nil {
		return err
	}
	return c.write(websocket.TextMessage, b)
}

type hub struct {
	mu         sync.RWMutex
	agent      *safeConn
	agentID    string
	screenInfo *protocol.ScreenInfo
	controls   map[*safeConn]struct{}
}

func newHub() *hub {
	return &hub{controls: map[*safeConn]struct{}{}}
}

func (h *hub) setAgent(agent *safeConn, agentID string) {
	h.mu.Lock()
	old := h.agent
	h.agent = agent
	h.agentID = agentID
	h.mu.Unlock()

	if old != nil {
		_ = old.conn.Close()
	}
	h.broadcastJSON(protocol.Message{
		Type:    protocol.TypeStatus,
		AgentID: agentID,
		Payload: map[string]interface{}{
			"online": true,
			"status": "Agent connected",
		},
	})
}

func (h *hub) clearAgent(agent *safeConn) {
	h.mu.Lock()
	if h.agent == agent {
		h.agent = nil
		h.screenInfo = nil
	}
	agentID := h.agentID
	h.mu.Unlock()

	h.broadcastJSON(protocol.Message{
		Type:    protocol.TypeStatus,
		AgentID: agentID,
		Payload: map[string]interface{}{
			"online": false,
			"status": "Agent disconnected",
		},
	})
}

func (h *hub) addControl(control *safeConn) {
	h.mu.Lock()
	h.controls[control] = struct{}{}
	agentID := h.agentID
	online := h.agent != nil
	screenInfo := h.screenInfo
	h.mu.Unlock()

	_ = control.writeJSON(protocol.Message{
		Type:    protocol.TypeStatus,
		AgentID: agentID,
		Payload: map[string]interface{}{
			"online": online,
			"status": statusText(online),
		},
	})
	if screenInfo != nil {
		_ = control.writeJSON(protocol.Message{
			Type:    protocol.TypeScreenInfo,
			AgentID: agentID,
			Payload: screenInfo,
		})
	}
}

func (h *hub) removeControl(control *safeConn) {
	h.mu.Lock()
	delete(h.controls, control)
	h.mu.Unlock()
}

func (h *hub) forwardToAgent(data []byte) error {
	h.mu.RLock()
	agent := h.agent
	h.mu.RUnlock()
	if agent == nil {
		return nil
	}
	return agent.write(websocket.TextMessage, data)
}

func (h *hub) updateScreenInfo(info protocol.ScreenInfo) {
	h.mu.Lock()
	h.screenInfo = &info
	agentID := h.agentID
	h.mu.Unlock()
	h.broadcastJSON(protocol.Message{
		Type:    protocol.TypeScreenInfo,
		AgentID: agentID,
		Payload: info,
	})
}

func (h *hub) broadcastJSON(v interface{}) {
	b, err := json.Marshal(v)
	if err != nil {
		return
	}
	h.broadcast(websocket.TextMessage, b)
}

func (h *hub) broadcast(messageType int, data []byte) {
	h.mu.RLock()
	controls := make([]*safeConn, 0, len(h.controls))
	for control := range h.controls {
		controls = append(controls, control)
	}
	h.mu.RUnlock()

	for _, control := range controls {
		if err := control.write(messageType, data); err != nil {
			h.removeControl(control)
			_ = control.conn.Close()
		}
	}
}

func statusText(online bool) string {
	if online {
		return "Agent online"
	}
	return "Waiting for Agent"
}

func main() {
	addr := flag.String("addr", ":8080", "HTTP listen address")
	token := flag.String("token", envOrDefault("DEMO_TOKEN", "demo-token"), "demo token")
	flag.Parse()

	h := newHub()
	upgrader := websocket.Upgrader{
		ReadBufferSize:  1 << 20,
		WriteBufferSize: 1 << 20,
		CheckOrigin: func(r *http.Request) bool {
			return true
		},
	}

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		indexHTML, err := os.ReadFile("web/index.html")
		if err != nil {
			http.Error(w, "failed to read web/index.html", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(indexHTML)
	})

	http.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("ok"))
	})

	http.HandleFunc("/agent/ws", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("token") != *token {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			log.Printf("agent upgrade: %v", err)
			return
		}
		agentID := r.URL.Query().Get("agent_id")
		if agentID == "" {
			agentID = "demo-agent"
		}
		client := &safeConn{conn: conn}
		h.setAgent(client, agentID)
		log.Printf("agent connected: %s", agentID)

		defer func() {
			h.clearAgent(client)
			_ = conn.Close()
			log.Printf("agent disconnected: %s", agentID)
		}()

		for {
			messageType, data, err := conn.ReadMessage()
			if err != nil {
				return
			}
			switch messageType {
			case websocket.BinaryMessage:
				h.broadcast(websocket.BinaryMessage, data)
			case websocket.TextMessage:
				var msg protocol.Message
				if err := json.Unmarshal(data, &msg); err == nil && msg.Type == protocol.TypeScreenInfo {
					var raw json.RawMessage
					wrapped := struct {
						Payload json.RawMessage `json:"payload"`
					}{}
					if json.Unmarshal(data, &wrapped) == nil {
						raw = wrapped.Payload
					}
					var info protocol.ScreenInfo
					if len(raw) > 0 && json.Unmarshal(raw, &info) == nil {
						h.updateScreenInfo(info)
						continue
					}
				}
				h.broadcast(websocket.TextMessage, data)
			}
		}
	})

	http.HandleFunc("/control/ws", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("token") != *token {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			log.Printf("control upgrade: %v", err)
			return
		}
		client := &safeConn{conn: conn}
		h.addControl(client)
		log.Printf("control connected: %s", r.RemoteAddr)

		defer func() {
			h.removeControl(client)
			_ = conn.Close()
			log.Printf("control disconnected: %s", r.RemoteAddr)
		}()

		for {
			messageType, data, err := conn.ReadMessage()
			if err != nil {
				return
			}
			if messageType == websocket.TextMessage {
				if err := h.forwardToAgent(data); err != nil {
					log.Printf("forward input: %v", err)
				}
			}
		}
	})

	log.Printf("server listening on http://127.0.0.1%s/?token=%s", *addr, *token)
	if err := http.ListenAndServe(*addr, nil); err != nil {
		log.Fatal(err)
	}
}

func envOrDefault(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
