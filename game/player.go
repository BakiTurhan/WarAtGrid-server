package game

import (
	"encoding/json"
	"log"
	"time"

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
	Health   float64         // Can puanı
	Input    InputPayload    // Son gelen input
	Conn     *websocket.Conn // WebSocket bağlantısı
	Send     chan []byte     // Gönderilecek mesajlar kuyruğu
	Hub      *Hub            // Bağlı olduğu merkez
	LastShot time.Time       // Son ateş zamanı
}

const (
	playerSpeed   = 200.0 // Piksel/saniye
	shootCooldown = 200 * time.Millisecond
)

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
	data, err := json.Marshal(payload)
	if err != nil {
		log.Printf("[Player] JSON marshal error: %v", err)
		return
	}

	// Log raw payload to debug missing actions
	log.Printf("[Player %s] Raw Input: %s", p.ID, string(data))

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

	// Log movement input (only if moving)
	if input.Dx != 0 || input.Dy != 0 {
		log.Printf("[Player %s] Input: (%.2f, %.2f) -> Speed: (%.1f, %.1f)", p.ID, input.Dx, input.Dy, p.Velocity.X, p.Velocity.Y)
	}

	// Actions işle
	if len(input.Actions) > 0 {
		log.Printf("[Player %s] Input Actions: %v", p.ID, input.Actions)
	}

	for _, action := range input.Actions {
		switch action {
		case "shoot":
			// Mermi oluştur
			if time.Since(p.LastShot) > shootCooldown {
				log.Printf("[Player %s] ACTION: SHOOT", p.ID)
				p.Hub.AddBullet(p.ID, p.Position.X, p.Position.Y, p.Rotation)
				p.LastShot = time.Now()
			} else {
				// Debug için gereksiz log kirliliğini önlemek adına bunu açıp kapayabiliriz
				// log.Printf("[Player %s] SHOOT IGNORED (Cooldown)", p.ID)
			}
		}
	}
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
