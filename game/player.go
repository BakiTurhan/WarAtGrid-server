package game

import (
	"encoding/json"
	"log"

	"github.com/gorilla/websocket"
)

// Vector2 - Basit 2D koordinat
type Vector2 struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
}

// Player - Bağlı bir oyuncuyu temsil eder
type Player struct {
	ID       string          // Benzersiz kimlik
	Name     string          // Oyuncu ismi
	Position Vector2         // X, Y koordinatı
	Rotation float64         // Bakış açısı (radyan)
	Velocity Vector2         // Hareket hızı
	Input    InputPayload    // Son gelen input
	Conn     *websocket.Conn // WebSocket bağlantısı
	Send     chan []byte     // Gönderilecek mesajlar kuyruğu
	Hub      *Hub            // Bağlı olduğu merkez
}

const playerSpeed = 200.0 // Piksel/saniye

// ReadPump - Oyuncudan gelen mesajları okur
func (p *Player) ReadPump() {
	defer func() {
		p.Hub.Unregister <- p
		p.Conn.Close()
	}()

	for {
		_, message, err := p.Conn.ReadMessage()
		if err != nil {
			log.Printf("Okuma hatası (%s): %v", p.Name, err)
			break
		}

		// Mesajı parse et
		var wsMsg WSMessage
		if err := json.Unmarshal(message, &wsMsg); err != nil {
			log.Printf("JSON parse hatası (%s): %v", p.Name, err)
			continue
		}

		// Mesaj tipine göre işle
		switch wsMsg.Type {
		case MsgInput:
			p.handleInput(wsMsg.Payload)
		case MsgJoin:
			p.handleJoin(wsMsg.Payload)
		default:
			log.Printf("Bilinmeyen mesaj tipi (%s): %s", p.Name, wsMsg.Type)
		}
	}
}

// handleInput - Input mesajını işle
func (p *Player) handleInput(payload interface{}) {
	// Payload'ı InputPayload'a çevir
	data, err := json.Marshal(payload)
	if err != nil {
		return
	}
	
	var input InputPayload
	if err := json.Unmarshal(data, &input); err != nil {
		return
	}
	
	// Input'u kaydet
	p.Input = input
	p.Rotation = input.Rotation
	
	// Velocity hesapla (dx, dy -1 ile 1 arası)
	p.Velocity.X = input.Dx * playerSpeed
	p.Velocity.Y = input.Dy * playerSpeed
}

// handleJoin - Join mesajını işle
func (p *Player) handleJoin(payload interface{}) {
	data, err := json.Marshal(payload)
	if err != nil {
		return
	}
	
	var join JoinPayload
	if err := json.Unmarshal(data, &join); err != nil {
		return
	}
	
	if join.Name != "" {
		p.Name = join.Name
		log.Printf("Oyuncu isim değiştirdi: %s", p.Name)
	}
}

// WritePump - Oyuncuya mesaj gönderir
func (p *Player) WritePump() {
	defer p.Conn.Close()

	for message := range p.Send {
		err := p.Conn.WriteMessage(websocket.TextMessage, message)
		if err != nil {
			log.Printf("Yazma hatası (%s): %v", p.Name, err)
			break
		}
	}
}

