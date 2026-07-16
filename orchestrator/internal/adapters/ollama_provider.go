package adapters

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

// PythonAIProvider implements ports.AIProvider
type PythonAIProvider struct {
	Endpoint string
}

func NewPythonAIProvider() *PythonAIProvider {
	return &PythonAIProvider{
		Endpoint: "http://localhost:8000", // Pointing to our new Python service!
	}
}

func (p *PythonAIProvider) GenerateCommand(ctx context.Context, agentRole, systemContext, userIntent string) (string, error) {
	// Match the Pydantic model we built in Python
	payload := map[string]string{
		"agent_role":     agentRole,
		"user_intent":    userIntent,
		"system_context": systemContext,
	}

	jsonData, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}

	req, err := http.NewRequestWithContext(ctx, "POST", p.Endpoint+"/synthesize", bytes.NewBuffer(jsonData))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to reach Python AI Service: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("python service returned status %d: %s", resp.StatusCode, string(body))
	}

	var responseData struct {
		Command string `json:"command"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&responseData); err != nil {
		return "", err
	}

	return responseData.Command, nil
}