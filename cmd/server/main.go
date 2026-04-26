package main

import (
	"fmt"
	"log"
	"olap-gateway/internal/api"
	"olap-gateway/internal/config"
	"olap-gateway/internal/engine"
	"olap-gateway/internal/metadata"
	"os"
	"os/signal"
	"syscall"
)

var (
	globalTableRegistry  *metadata.TableRegistry
	globalEngineSelector *engine.EngineSelector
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

	// 初始化引擎管理器
	_, err = engine.NewManager(cfg)
	if err != nil {
		log.Fatalf("Init engine manager failed: %v", err)
	}

	// 初始化表注册表
	globalTableRegistry = metadata.NewTableRegistry()
	if err := globalTableRegistry.LoadFromConfig(cfg.Metadata.ToTableRegistryConfig()); err != nil {
		log.Fatalf("Load table registry failed: %v", err)
	}

	// 初始化引擎选择器
	globalEngineSelector = engine.NewEngineSelector(globalTableRegistry)

	// 设置 API 的引擎选择器
	api.SetEngineSelector(globalEngineSelector)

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

// GetTableRegistry 获取全局表注册表
func GetTableRegistry() *metadata.TableRegistry {
	return globalTableRegistry
}

// GetEngineSelector 获取全局引擎选择器
func GetEngineSelector() *engine.EngineSelector {
	return globalEngineSelector
}
