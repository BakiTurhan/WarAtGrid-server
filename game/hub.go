package game

import (
	"encoding/json"
	"log"
	"time"
)

// Hub - Tüm oyuncuları yöneten merkez
type Hub struct {
	Players    map[*Player]bool // Bağlı oyuncular
	Register   chan *Player     // Yeni oyuncu kanalı
	Unregister chan *Player     // Ayrılan oyuncu kanalı
	Broadcast  chan []byte      // Herkese mesaj kanalı
	TickRate   int              // Saniyede kaç güncelleme
}

// NewHub - Yeni bir Hub oluşturur
func NewHub(tickRate int) *Hub {
	return &Hub{
		Players:    make(map[*Player]bool),
		Register:   make(chan *Player),
		Unregister: make(chan *Player),
		Broadcast:  make(chan []byte),
		TickRate:   tickRate,
	}
}

// Run - Hub'ın ana döngüsü
// Register/Unregister/Broadcast kanallarını dinler
func (h *Hub) Run() {
	for {
		select {
		case player := <-h.Register:
			// Yeni oyuncu geldi
			h.Players[player] = true
			log.Printf("Hub: %s katıldı. Toplam: %d oyuncu", player.Name, len(h.Players))

		case player := <-h.Unregister:
			// Oyuncu ayrıldı
			if _, ok := h.Players[player]; ok {
				delete(h.Players, player)
				close(player.Send) // Kanalı kapat
				log.Printf("Hub: %s ayrıldı. Toplam: %d oyuncu", player.Name, len(h.Players))
			}

		case message := <-h.Broadcast:
			// Mesajı tüm oyunculara gönder
			for player := range h.Players {
				select {
				case player.Send <- message:
					// Mesaj gönderildi
				default:
					// Gönderilemedi, oyuncuyu çıkar
					close(player.Send)
					delete(h.Players, player)
				}
			}
		}
	}
}

// GameLoop - Oyun durumunu periyodik olarak günceller ve yayınlar
func (h *Hub) GameLoop() {
	// Tick süresi hesapla (örn: 30 FPS = 33ms)
	tickDuration := time.Duration(1000/h.TickRate) * time.Millisecond
	ticker := time.NewTicker(tickDuration)
	defer ticker.Stop()

	var tickCount uint64 = 0

	log.Printf("GameLoop başladı (%d FPS)", h.TickRate)

	for range ticker.C {
		tickCount++

		// Oyuncu yoksa atla
		if len(h.Players) == 0 {
			continue
		}

		// Delta time hesapla (saniye cinsinden)
		dt := 1.0 / float64(h.TickRate)

		// 0. Oyuncu pozisyonlarını güncelle
		for player := range h.Players {
			player.Position.X += player.Velocity.X * dt
			player.Position.Y += player.Velocity.Y * dt

			// Basit sınır kontrolü (0-2000 arası)
			if player.Position.X < 0 {
				player.Position.X = 0
			}
			if player.Position.X > 2000 {
				player.Position.X = 2000
			}
			if player.Position.Y < 0 {
				player.Position.Y = 0
			}
			if player.Position.Y > 2000 {
				player.Position.Y = 2000
			}
		}

		// 1. Oyuncu durumlarını topla
		var playerStates []PlayerState
		for player := range h.Players {
			playerStates = append(playerStates, PlayerState{
				ID:       player.ID,
				X:        player.Position.X,
				Y:        player.Position.Y,
				Rotation: player.Rotation,
			})
		}

		// 2. State mesajı oluştur
		statePayload := StatePayload{
			Tick:    tickCount,
			Players: playerStates,
		}

		message := WSMessage{
			Type:    MsgState,
			Payload: statePayload,
		}

		// 3. JSON'a çevir
		jsonData, err := json.Marshal(message)
		if err != nil {
			log.Printf("JSON hatası: %v", err)
			continue
		}

		// 4. Herkese gönder (non-blocking)
		select {
		case h.Broadcast <- jsonData:
			// Gönderildi
		default:
			// Broadcast kanalı dolu, atla
		}
	}
}
