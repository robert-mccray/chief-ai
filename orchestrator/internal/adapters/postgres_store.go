package adapters

import (
	"context"
	"database/sql"
	"log"
	"time"

	_ "github.com/lib/pq"
	"github.com/robert-mccray/chief-ai/orchestrator/internal/ports"
)

type PostgresStore struct {
	db *sql.DB
}

func NewPostgresStore() *PostgresStore {
	// Connection string pointing to our localhost port-forward
	// Update user/password if your specific K8s Postgres deployment differs
	connStr := "host=127.0.0.1 port=5432 user=postgres password=postgres dbname=postgres sslmode=disable"

	db, err := sql.Open("postgres", connStr)
	if err != nil {
		log.Fatalf("Failed to open Postgres connection: %v", err)
	}

	// Retry loop: Try to ping Postgres up to 5 times before giving up
	var pingErr error
	for i := 0; i < 5; i++ {
		pingErr = db.Ping()
		if pingErr == nil {
			break
		}
		log.Printf("Waiting for Postgres tunnel to open... (Attempt %d/5)\n", i+1)
		time.Sleep(2 * time.Second)
	}

	if pingErr != nil {
		log.Fatalf("Failed to ping Postgres after 5 attempts: %v", pingErr)
	}

	// Auto-Migrate: Create the table if it doesn't exist
	createTableQuery := `
	CREATE TABLE IF NOT EXISTS tasks (
		id TEXT PRIMARY KEY,
		agent_role TEXT NOT NULL,
		payload TEXT NOT NULL,
		status TEXT NOT NULL,
		result TEXT,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);`
	
	_, err = db.Exec(createTableQuery)
	if err != nil {
		log.Fatalf("Failed to auto-migrate database table: %v", err)
	}

	log.Println("Postgres StateStore connected and verified.")
	return &PostgresStore{db: db}
}

func (p *PostgresStore) SaveTask(ctx context.Context, task ports.Task) error {
	query := `INSERT INTO tasks (id, agent_role, payload, status) VALUES ($1, $2, $3, $4) ON CONFLICT (id) DO NOTHING`
	_, err := p.db.ExecContext(ctx, query, task.ID, task.AgentRole, task.Payload, "running")
	return err
}

func (p *PostgresStore) CompleteTask(ctx context.Context, id string, result string) error {
	query := `UPDATE tasks SET status = $1, result = $2 WHERE id = $3`
	_, err := p.db.ExecContext(ctx, query, "completed", result, id)
	return err
}
