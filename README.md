# WarAtGrid Server

Multiplayer game server for WarAtGrid. Built with Go + WebSocket.

## Features
- WebSocket-based real-time communication
- 30 FPS game state broadcasting
- Multi-player support

## Run

```bash
go run main.go
```

## Build

```bash
go build -o server
./server
```

## Docker

```bash
docker build -t waratgrid-server .
docker run -p 8080:8080 waratgrid-server
```

## Config

Edit `config.json`:
```json
{
  "port": ":8080",
  "max_players": 32,
  "tick_rate": 30
}
```
