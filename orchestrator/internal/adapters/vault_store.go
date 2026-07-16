package adapters

import (
	"context"
	"fmt"
	"log"

	"github.com/hashicorp/vault/api"
)

// VaultStore implements ports.SecretStore
type VaultStore struct {
	client *api.Client
}

// NewVaultStore initializes the connection to the local Vault cluster
func NewVaultStore() *VaultStore {
	config := api.DefaultConfig()
	// Point to the internal cluster DNS for Vault
	//config.Address = "http://vault.chief-ai.svc.cluster.local:8200"
	config.Address = "http://localhost:8200"

	client, err := api.NewClient(config)
	if err != nil {
		log.Fatalf("Unable to initialize Vault client: %v", err)
	}

	// In Dev mode, we use the root token defined in our local-runtime.yaml
	// In Enterprise, this would use Kubernetes Service Account Auth (JWT)
	client.SetToken("platform_root_token_dev")

	return &VaultStore{client: client}
}

// GetJITToken requests a temporary token scoped to a specific agent role
func (v *VaultStore) GetJITToken(ctx context.Context, agentRole string) (string, error) {
	// In a real setup, you would request a token for a specific policy (e.g., "db-admin-policy")
	// For this local loop, we will simulate it by requesting a generic token with a short TTL.
	req := &api.TokenCreateRequest{
		Policies: []string{"default"}, // Imagine this is dynamically set by the agentRole
		TTL:      "5m",                // Token dies in 5 minutes regardless
	}

	secret, err := v.client.Auth().Token().CreateWithContext(ctx, req)
	if err != nil {
		return "", fmt.Errorf("failed to generate JIT token for role %s: %w", agentRole, err)
	}

	return secret.Auth.ClientToken, nil
}

// RevokeToken forcefully invalidates the token
func (v *VaultStore) RevokeToken(ctx context.Context, token string) error {
	// We instantiate a temporary client using the token we want to revoke, 
	// and ask it to revoke itself.
	tempClient, _ := v.client.Clone()
	tempClient.SetToken(token)

	err := tempClient.Auth().Token().RevokeSelfWithContext(ctx, token)
	if err != nil {
		return fmt.Errorf("failed to revoke token: %w", err)
	}
	return nil
}