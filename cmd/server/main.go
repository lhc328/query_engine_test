package main

import (
	"fmt"
	"log"
	"olap-gateway/internal/api"
	"olap-gateway/internal/config"
	"olap-gateway/internal/engine"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	configPath := "configs/config.yaml"
	if len(os.Args) > 1 {
		configPath = os.Args[1]
	}

	cfg, err := config.Load(configPath)
	if err != nil {
		log.Fatalf("Load config failed: %v", err)
	}

	_, err = engine.NewManager(cfg)
	if err != nil {
		log.Fatalf("Init engine manager failed: %v", err)
	}

	r := api.SetupRouter()

	go func() {
		addr := fmt.Sprintf(":%d", cfg.Server.Port)
		log.Printf("Server starting on %s", addr)
		if err := r.Run(addr); err != nil {
			log.Fatalf("Server start failed: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Shutting down server...")

	if mgr := engine.GetManager(); mgr != nil {
		if err := mgr.Close(); err != nil {
			log.Printf("Close engines failed: %v", err)
		}
	}
	log.Println("Server exited")
}
