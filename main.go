package main

import (
	"encoding/json"
	"flag"
	"log"
	"net/http"
	"os"

	"waratgrid-server/game"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"
)

// Config structure matches config.json
type Config struct {
	Port       string `json:"port"`
	MaxPlayers int    `json:"max_players"`
	TickRate   int    `json:"tick_rate"`
}

var serverConfig Config
var hub *game.Hub // Global Hub referansı

// Upgrader - HTTP bağlantısını WebSocket'e çevirir
var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true // Herkesi kabul et (geliştirme için)
	},
}

func loadConfig() {
	file, err := os.Open("config.json")
	if err != nil {
		log.Println("Config not found, using defaults.")
		serverConfig = Config{Port: ":8080", MaxPlayers: 32, TickRate: 30}
		return
	}
	defer file.Close()
	decoder := json.NewDecoder(file)
	err = decoder.Decode(&serverConfig)
	if err != nil {
		log.Fatal("Error decoding config:", err)
	}
}

// WebSocket Handler - Yeni oyuncu bağlandığında çalışır
func handleWebSocket(w http.ResponseWriter, r *http.Request) {
	// 1. HTTP bağlantısını WebSocket'e yükselt
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println("Upgrade failed:", err)
		return
	}

	// 2. Yeni Player oluştur
	player := &game.Player{
		ID:       uuid.New().String(),
		Name:     "Oyuncu-" + uuid.New().String()[:4],
		Position: game.Vector2{X: 100, Y: 100},
		Health:   100,
		Conn:     conn,
		Send:     make(chan []byte, 256),
		Hub:      hub,
	}

	log.Printf("Yeni oyuncu bağlandı: %s (%s)", player.Name, r.RemoteAddr)

	// 3. Hub'a kaydet
	hub.Register <- player

	// 4. Yazma pompasını arka planda başlat
	go player.WritePump()

	// 4.1 Welcome mesajını gönder (Yazma pompası başladıktan sonra)
	welcomeMsg := game.WSMessage{
		Type: game.MsgWelcome,
		Payload: map[string]interface{}{
			"id": player.ID,
			"x":  player.Position.X,
			"y":  player.Position.Y,
		},
	}
	if jsonData, err := json.Marshal(welcomeMsg); err == nil {
		player.Send <- jsonData
		log.Printf("[Main] Welcome sent to %s", player.ID)
	} else {
		log.Printf("[Main] Error marshalling welcome: %v", err)
	}

	// 5. Okuma pompasını başlat (bu satır bağlantı kopana kadar bekler)
	player.ReadPump()
}

func main() {
	// 1. Load Config
	loadConfig()

	// 2. Override with Flags (Optional, useful for VPS)
	portFlag := flag.String("port", serverConfig.Port, "Network port")
	flag.Parse()
	serverConfig.Port = *portFlag

	// 3. Hub oluştur ve başlat
	hub = game.NewHub(serverConfig.TickRate)
	go hub.Run()      // Ayrı goroutine'de çalıştır
	go hub.GameLoop() // Ayrı goroutine'de çalıştır

	// 4. Setup Routes
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("WarAtGrid Server is Running!"))
	})
	http.HandleFunc("/ws", handleWebSocket) // WebSocket endpoint

	// 5. Start Server
	log.Printf("WarAtGrid Server Started on %s", serverConfig.Port)
	log.Printf("   Max Players: %d | Tick Rate: %d FPS", serverConfig.MaxPlayers, serverConfig.TickRate)
	log.Println("   WebSocket endpoint: /ws")

	err := http.ListenAndServe(serverConfig.Port, nil)
	if err != nil {
		log.Fatal("Server failed to start:", err)
	}
}
