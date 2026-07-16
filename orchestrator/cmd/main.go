package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/robert-mccray/chief-ai/orchestrator/internal/adapters"
	"github.com/robert-mccray/chief-ai/orchestrator/internal/core"
)

func main() {
	log.Println("Booting Chief AI Orchestrator...")

	// 1. Initialize Adapters (The Infrastructure layer)
	redisQueue := adapters.NewRedisQueue()
	vaultStore := adapters.NewVaultStore()
	
	// Swap the direct Ollama call for the new Python AI Service!
	pythonAI := adapters.NewPythonAIProvider()
	k8sRunner := adapters.NewK8sRunner()
	postgresStore := adapters.NewPostgresStore()
	
	// 2. Inject Adapters into the Core Engine (The Business Logic layer)
	// Pass pythonAI as the 3rd argument
	engine := core.NewEngine(redisQueue, vaultStore, pythonAI, postgresStore, k8sRunner)
	// 3. Start the Engine in a goroutine
	ctx, cancel := context.WithCancel(context.Background())
	go engine.Start(ctx)

	// 4. Listen for shutdown signals for a graceful exit
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("\nShutting down Orchestrator gracefully...")
	cancel()
}