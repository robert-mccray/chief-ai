package ports

import "context"

// Task represents a single unit of work in the system
type Task struct {
	ID        string `json:"id"`
	AgentRole string `json:"agent_role"`
	Payload   string `json:"payload"`
	Status    string `json:"status"`
	Result    string `json:"result,omitempty"`
	CreatedAt string `json:"created_at,omitempty"`
}

// TaskQueue abstracts our Redis message broker
type TaskQueue interface {
	Dequeue(ctx context.Context, stream string) (*Task, error)
	Ack(ctx context.Context, id string) error
}

// SecretStore abstracts our HashiCorp Vault JIT credentials
type SecretStore interface {
	GetJITToken(ctx context.Context, agentRole string) (string, error)
	RevokeToken(ctx context.Context, token string) error
}

// AIProvider abstracts local Ollama or our new Python Inference Service
type AIProvider interface {
	GenerateCommand(ctx context.Context, agentRole string, systemContext string, userIntent string) (string, error)
}

// StateStore abstracts our Postgres database for persistent memory
type StateStore interface {
	SaveTask(ctx context.Context, task Task) error
	CompleteTask(ctx context.Context, id string, result string) error
}

// ExecutionSandbox abstracts where the shell command actually runs (K8s)
type ExecutionSandbox interface {
	Execute(ctx context.Context, agentRole string, command string) (string, error)
}