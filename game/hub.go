package game

import (
	"encoding/json"
	"log"
	"math"
	"time"

	"github.com/google/uuid"
)

// Bullet - Sunucuda yönetilen mermi
type Bullet struct {
	ID        string
	OwnerID   string
	X         float64
	Y         float64
	Rotation  float64
	VelocityX float64
	VelocityY float64
	Lifetime  float64 // Kalan ömür (saniye)
}

const (
	bulletSpeed    = 800.0 // Piksel/saniye
	bulletLifetime = 2.0   // Saniye
	bulletDamage   = 20.0
	playerHealth   = 100.0
)

// Hub - Tüm oyuncuları yöneten merkez
type Hub struct {
	Players    map[*Player]bool // Bağlı oyuncular
	Bullets    []*Bullet        // Aktif mermiler
	Register   chan *Player     // Yeni oyuncu kanalı
	Unregister chan *Player     // Ayrılan oyuncu kanalı
	Broadcast  chan []byte      // Herkese mesaj kanalı
	TickRate   int              // Saniyede kaç güncelleme
}

// NewHub - Yeni bir Hub oluşturur
func NewHub(tickRate int) *Hub {
	return &Hub{
		Players:    make(map[*Player]bool),
		Bullets:    make([]*Bullet, 0),
		Register:   make(chan *Player),
		Unregister: make(chan *Player),
		Broadcast:  make(chan []byte),
		TickRate:   tickRate,
	}
}

// AddBullet - Yeni mermi ekle
func (h *Hub) AddBullet(ownerID string, x, y, rotation float64) {
	bullet := &Bullet{
		ID:        uuid.New().String(),
		OwnerID:   ownerID,
		X:         x,
		Y:         y,
		Rotation:  rotation,
		VelocityX: math.Cos(rotation) * bulletSpeed,
		VelocityY: math.Sin(rotation) * bulletSpeed,
		Lifetime:  bulletLifetime,
	}
	h.Bullets = append(h.Bullets, bullet)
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
	tickDuration := time.Duration(1000/h.TickRate) * time.Millisecond
	ticker := time.NewTicker(tickDuration)
	defer ticker.Stop()

	var tickCount uint64 = 0

	log.Printf("GameLoop başladı (%d FPS)", h.TickRate)

	for range ticker.C {
		tickCount++

		if len(h.Players) == 0 {
			continue
		}

		dt := 1.0 / float64(h.TickRate)

		// 0. Oyuncu pozisyonlarını güncelle
		for player := range h.Players {
			// oldX, oldY := player.Position.X, player.Position.Y
			player.Position.X += player.Velocity.X * dt
			player.Position.Y += player.Velocity.Y * dt

			if player.Velocity.X != 0 || player.Velocity.Y != 0 {
				// log.Printf("[Hub] Player %s moved: (%.1f, %.1f) -> (%.1f, %.1f)", player.ID, oldX, oldY, player.Position.X, player.Position.Y)
			}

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

		// 1. Mermileri güncelle
		var activeBullets []*Bullet
		for _, bullet := range h.Bullets {
			// oldX, oldY := bullet.X, bullet.Y
			bullet.X += bullet.VelocityX * dt
			bullet.Y += bullet.VelocityY * dt
			bullet.Lifetime -= dt

			// log.Printf("[Hub] Bullet %s moved: (%.1f, %.1f) -> (%.1f, %.1f)", bullet.ID, oldX, oldY, bullet.X, bullet.Y)

			// Ömrü veya sınır kontrolü
			if bullet.Lifetime <= 0 || bullet.X < 0 || bullet.X > 2000 || bullet.Y < 0 || bullet.Y > 2000 {
				continue
			}

			// Çarpışma kontrolü
			hit := false
			for player := range h.Players {
				if player.ID == bullet.OwnerID {
					continue
				}
				dx := player.Position.X - bullet.X
				dy := player.Position.Y - bullet.Y
				dist := math.Sqrt(dx*dx + dy*dy)
				if dist < 20 {
					player.Health -= bulletDamage
					if player.Health < 0 {
						player.Health = 0
					}
					hit = true
					log.Printf("Hit! %s vuruld. Health: %.0f", player.Name, player.Health)
					break
				}
			}

			if !hit {
				activeBullets = append(activeBullets, bullet)
			}
		}
		h.Bullets = activeBullets

		// 2. Durumları topla
		var playerStates []PlayerState
		for player := range h.Players {
			playerStates = append(playerStates, PlayerState{
				ID:       player.ID,
				Name:     player.Name,
				X:        player.Position.X,
				Y:        player.Position.Y,
				Rotation: player.Rotation,
				Health:   player.Health,
			})
		}

		var bulletStates []BulletState
		for _, bullet := range h.Bullets {
			bulletStates = append(bulletStates, BulletState{
				ID:       bullet.ID,
				OwnerID:  bullet.OwnerID,
				X:        bullet.X,
				Y:        bullet.Y,
				Rotation: bullet.Rotation,
			})
		}

		statePayload := StatePayload{
			Tick:    tickCount,
			Players: playerStates,
			Bullets: bulletStates,
		}

		message := WSMessage{
			Type:    MsgState,
			Payload: statePayload,
		}

		// Log detailed state if there are multiple players or bullets
		if len(playerStates) > 1 || len(bulletStates) > 0 {
			ids := make([]string, 0)
			for _, p := range playerStates {
				ids = append(ids, p.ID)
			}
			log.Printf("[Hub] Broadcasting state: %d players, %d bullets. Players: %v", len(playerStates), len(bulletStates), ids)
		}

		jsonData, err := json.Marshal(message)
		if err != nil {
			log.Printf("JSON hatası: %v", err)
			continue
		}

		for player := range h.Players {
			select {
			case player.Send <- jsonData:
			default:
			}
		}
	}
}
