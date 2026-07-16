package core

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/robert-mccray/chief-ai/orchestrator/internal/ports"
)

// Engine is the central orchestrator that wires the interfaces together
type Engine struct {
	Queue    ports.TaskQueue
	Secrets  ports.SecretStore
	AI       ports.AIProvider
	State    ports.StateStore
	Sandbox  ports.ExecutionSandbox
}

// NewEngine creates a new orchestrator engine
func NewEngine(q ports.TaskQueue, s ports.SecretStore, ai ports.AIProvider, st ports.StateStore, ex ports.ExecutionSandbox) *Engine {
	return &Engine{
		Queue:   q,
		Secrets: s,
		AI:      ai,
		State:   st,
		Sandbox: ex,
	}
}

// Start initiates the infinite loop that watches the queue and orchestrates agents
func (e *Engine) Start(ctx context.Context) {
	log.Println("Chief AI Orchestrator started. Listening for tasks...")

	for {
		// 1. Check the queue for new tasks
		task, err := e.Queue.Dequeue(ctx, "tasks")
		if err != nil {
			log.Printf("Error checking queue: %v\n", err)
			time.Sleep(2 * time.Second)
			continue
		}
		if task == nil {
			// No tasks, sleep briefly to prevent CPU spinning
			time.Sleep(1 * time.Second)
			continue
		}

		log.Printf("Picked up task [%s] for Agent: %s\n", task.ID, task.AgentRole)
		
		// Save initial task state to Postgres
		if err := e.State.SaveTask(ctx, *task); err != nil {
			log.Printf("Failed to save task state to DB: %v", err)
		}

		// 2. Identity Phase: Request JIT Credentials from Vault for this specific agent
		token, err := e.Secrets.GetJITToken(ctx, task.AgentRole)
		if err != nil {
			log.Printf("Security Block: Failed to get JIT token for %s: %v\n", task.AgentRole, err)
			continue
		}
	
		// 3. AI Phase: Ask the Python AI Service to generate the command
		log.Printf("Requesting command synthesis from AI layer for task [%s]...\n", task.ID)
		cmd, err := e.AI.GenerateCommand(ctx, task.AgentRole, "You are an API generation bot.", task.Payload)
		if err != nil {
			log.Printf("AI Synthesis Failed: %v\n", err)
			_ = e.Secrets.RevokeToken(ctx, token) // Always clean up secrets on failure
			continue
		}

		// 4. Execution Phase: Pass the command to the ephemeral worker
		log.Printf("Generated secure payload to deploy to Ephemeral Worker Pod: %s\n", cmd)
		
		result, execErr := e.Sandbox.Execute(ctx, task.AgentRole, cmd)
		if execErr != nil {
			log.Printf("CRITICAL: Failed to execute command in sandbox: %v\n", execErr)
			e.State.CompleteTask(ctx, task.ID, fmt.Sprintf("Error: %v", execErr)) // Save the failure
		} else {
			e.State.CompleteTask(ctx, task.ID, result) // Save the success
		}

		// 5. Cleanup Phase: Revoke the Vault token immediately after execution triggers
		_ = e.Secrets.RevokeToken(ctx, token)

		// 6. Acknowledge the task so it is removed from the queue
		if err := e.Queue.Ack(ctx, task.ID); err != nil {
			log.Printf("Failed to Ack task [%s]: %v\n", task.ID, err)
		} else {
			log.Printf("Task [%s] successfully orchestrated and cleared from queue.\n", task.ID)
		}
	}
}