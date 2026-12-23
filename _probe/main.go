package main

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"time"

	"github.com/bdprk/pi-desktop/internal/bridge"
	"github.com/bdprk/pi-desktop/internal/config"
	"github.com/bdprk/pi-desktop/internal/session"
)

func main() {
	cfg, _ := config.DefaultStore()
	store, err := session.OpenDefaultStore()
	if err != nil { fmt.Println("store err:", err); os.Exit(1) }
	server, err := bridge.New(bridge.Options{Config: cfg, Sessions: store, PreviewDir: "./preview"})
	if err != nil { fmt.Println("new err:", err); os.Exit(1) }
	base, err := server.Start()
	if err != nil { fmt.Println("start err:", err); os.Exit(1) }
	defer server.Close()
	time.Sleep(700 * time.Millisecond)
	sessions := store.Sessions()
	if len(sessions) == 0 { fmt.Println("no sessions"); os.Exit(1) }
	sid := sessions[0].ID
	resp, err := http.Get(base + "api/sessions/detail?id=" + sid)
	if err != nil { fmt.Println("err:", err); os.Exit(1) }
	defer resp.Body.Close()
	out, _ := io.ReadAll(resp.Body)
	fmt.Printf("status=%d body=%s\n", resp.StatusCode, string(out[:min(1500, len(out))]))
}

func min(a, b int) int { if a < b { return a }; return b }
