package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"image"
	"image/jpeg"
	"log"
	"net/url"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/gorilla/websocket"
	"github.com/kbinani/screenshot"
	"golang.org/x/image/draw"

	"remote-control/internal/protocol"
)

func main() {
	serverURL := flag.String("server", "ws://127.0.0.1:8080/agent/ws", "server websocket URL")
	token := flag.String("token", "demo-token", "demo token")
	agentID := flag.String("id", hostnameOrDefault("demo-agent"), "agent id")
	width := flag.Int("width", 1920, "max stream width")
	height := flag.Int("height", 1080, "max stream height")
	captureLeft := flag.Int("capture-left", -1, "capture region left; default captures primary display")
	captureTop := flag.Int("capture-top", -1, "capture region top; default captures primary display")
	captureWidth := flag.Int("capture-width", 0, "capture region width; default captures primary display")
	captureHeight := flag.Int("capture-height", 0, "capture region height; default captures primary display")
	fps := flag.Int("fps", 15, "stream fps")
	quality := flag.Int("quality", 70, "JPEG quality")
	scaleMode := flag.String("scale", "fast", "scale mode: fast or quality")
	flag.Parse()

	log.Printf("Remote Control Agent started, connecting to %s", *serverURL)
	log.Printf("This machine is the controlled side. Press Ctrl+C to disconnect.")

	conn, _, err := websocket.DefaultDialer.Dial(buildURL(*serverURL, *token, *agentID), nil)
	if err != nil {
		log.Fatalf("connect server: %v", err)
	}
	defer conn.Close()

	bounds := captureBounds(*captureLeft, *captureTop, *captureWidth, *captureHeight)
	streamWidth, streamHeight := fitSize(bounds.Dx(), bounds.Dy(), *width, *height)
	info := protocol.ScreenInfo{Width: streamWidth, Height: streamHeight}
	if err := conn.WriteJSON(protocol.Message{
		Type:    protocol.TypeScreenInfo,
		AgentID: *agentID,
		Payload: info,
	}); err != nil {
		log.Fatalf("send screen info: %v", err)
	}

	done := make(chan struct{})
	interrupt := make(chan os.Signal, 1)
	signal.Notify(interrupt, os.Interrupt, syscall.SIGTERM)

	go readControlEvents(conn, bounds, info, done)
	go streamScreen(conn, bounds, info, *fps, *quality, *scaleMode, done)

	select {
	case <-interrupt:
		log.Printf("Interrupt received, Agent exits")
	case <-done:
		log.Printf("Server connection closed, Agent exits")
	}
}

func captureBounds(left, top, width, height int) image.Rectangle {
	if left >= 0 && top >= 0 && width > 0 && height > 0 {
		return image.Rect(left, top, left+width, top+height)
	}
	return screenshot.GetDisplayBounds(0)
}

func buildURL(rawURL, token, agentID string) string {
	u, err := url.Parse(rawURL)
	if err != nil {
		return rawURL
	}
	q := u.Query()
	q.Set("token", token)
	q.Set("agent_id", agentID)
	u.RawQuery = q.Encode()
	return u.String()
}

func fitSize(sourceW, sourceH, maxW, maxH int) (int, int) {
	if sourceW <= 0 || sourceH <= 0 {
		return maxW, maxH
	}
	scaleW := float64(maxW) / float64(sourceW)
	scaleH := float64(maxH) / float64(sourceH)
	scale := scaleW
	if scaleH < scale {
		scale = scaleH
	}
	if scale <= 0 || scale > 1 {
		scale = 1
	}
	return int(float64(sourceW) * scale), int(float64(sourceH) * scale)
}

func readControlEvents(conn *websocket.Conn, bounds image.Rectangle, info protocol.ScreenInfo, done chan<- struct{}) {
	defer close(done)
	for {
		messageType, data, err := conn.ReadMessage()
		if err != nil {
			return
		}
		if messageType != websocket.TextMessage {
			continue
		}

		var raw struct {
			Type    string          `json:"type"`
			Payload json.RawMessage `json:"payload"`
		}
		if err := json.Unmarshal(data, &raw); err != nil || raw.Type != protocol.TypeInputEvent {
			continue
		}

		var event protocol.InputEvent
		if err := json.Unmarshal(raw.Payload, &event); err != nil {
			continue
		}
		handleInput(event, bounds, info)
	}
}

func streamScreen(conn *websocket.Conn, bounds image.Rectangle, info protocol.ScreenInfo, fps int, quality int, scaleMode string, done <-chan struct{}) {
	if fps <= 0 {
		fps = 15
	}
	if fps > 30 {
		fps = 30
	}
	if quality <= 0 || quality > 100 {
		quality = 70
	}
	interval := time.Second / time.Duration(fps)
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	statsTicker := time.NewTicker(time.Second)
	defer statsTicker.Stop()
	frames := 0

	for {
		select {
		case <-done:
			return
		case <-statsTicker.C:
			log.Printf("stream: %d fps, %dx%d, jpeg quality %d", frames, info.Width, info.Height, quality)
			frames = 0
		case <-ticker.C:
			frame, err := captureJPEG(bounds, info.Width, info.Height, quality, scaleMode)
			if err != nil {
				log.Printf("capture frame: %v", err)
				continue
			}
			conn.SetWriteDeadline(time.Now().Add(2 * time.Second))
			if err := conn.WriteMessage(websocket.BinaryMessage, frame); err != nil {
				log.Printf("send frame: %v", err)
				return
			}
			frames++
		}
	}
}

func captureJPEG(bounds image.Rectangle, width int, height int, quality int, scaleMode string) ([]byte, error) {
	img, err := screenshot.CaptureRect(bounds)
	if err != nil {
		return nil, err
	}

	source := image.Image(img)
	if img.Bounds().Dx() != width || img.Bounds().Dy() != height {
		dst := image.NewRGBA(image.Rect(0, 0, width, height))
		if scaleMode == "quality" {
			draw.CatmullRom.Scale(dst, dst.Bounds(), img, img.Bounds(), draw.Over, nil)
		} else {
			draw.ApproxBiLinear.Scale(dst, dst.Bounds(), img, img.Bounds(), draw.Over, nil)
		}
		source = dst
	}

	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, source, &jpeg.Options{Quality: quality}); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func hostnameOrDefault(fallback string) string {
	name, err := os.Hostname()
	if err != nil || strings.TrimSpace(name) == "" {
		return fallback
	}
	return name
}
