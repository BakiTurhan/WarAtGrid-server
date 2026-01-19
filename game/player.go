package game

import (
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
	Input    InputPayload    // Son gelen input
	Conn     *websocket.Conn // WebSocket bağlantısı
	Send     chan []byte     // Gönderilecek mesajlar kuyruğu
	Hub      *Hub            // Bağlı olduğu merkez
}

// ReadPump - Oyuncudan gelen mesajları okur
// Bu fonksiyon ayrı bir goroutine'de çalışır
func (p *Player) ReadPump() {
	// Fonksiyon bittiğinde (bağlantı koptuğunda):
	defer func() {
		p.Hub.Unregister <- p // Hub'a "Ben gidiyorum" de
		p.Conn.Close()        // Bağlantıyı kapat
	}()

	for {
		// Mesaj bekle
		_, message, err := p.Conn.ReadMessage()
		if err != nil {
			// Bağlantı koptu
			log.Printf("Okuma hatası (%s): %v", p.Name, err)
			break
		}

		// Mesajı logla (şimdilik)
		log.Printf("Mesaj geldi (%s): %s", p.Name, string(message))

		// TODO: Mesajı parse et ve işle
		// Örnek: {"type": "input", "payload": {"dx": 1, "dy": 0}}
	}
}

// WritePump - Oyuncuya mesaj gönderir
// Bu fonksiyon ayrı bir goroutine'de çalışır
func (p *Player) WritePump() {
	defer p.Conn.Close()

	for message := range p.Send {
		// Send kanalından mesaj al ve gönder
		err := p.Conn.WriteMessage(websocket.TextMessage, message)
		if err != nil {
			log.Printf("Yazma hatası (%s): %v", p.Name, err)
			break
		}
	}
}
