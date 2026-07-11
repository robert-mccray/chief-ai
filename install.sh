#!/bin/bash
set -e

echo "Starting Local Environment Bootstrap..."

# 1. Check if k3s/kubectl is available
if ! command -v kubectl &> /dev/null; then
    echo "Error: kubectl is not running or installed. Please verify your k3s/Docker runtime."
    exit 1
fi

# 2. Deploy core data runtime resources
echo "Applying internal cluster datastores..."
kubectl apply -f charts/core-services/local-runtime.yaml

# 3. Await system readiness
echo "Waiting for core system plane to establish readiness..."
kubectl wait --namespace chief-ai --for=condition=ready pod -l app=postgres --timeout=90s
kubectl wait --namespace chief-ai --for=condition=ready pod -l app=redis --timeout=90s
kubectl wait --namespace chief-ai --for=condition=ready pod -l app=vault --timeout=90s

echo "=========================================================="
echo "SUCCESS: Local cluster runtime environment is online."
echo "Internal Network Mappings:"
echo " - PostgreSQL Backend: postgres.chief-ai.svc.cluster.local:5432"
echo " - Task Queue System:  redis.chief-ai.svc.cluster.local:6379"
echo " - Binary File Cache:  minio.chief-ai.svc.cluster.local:9000"
echo " - Vector Memory Hub:  qdrant.chief-ai.svc.cluster.local:6333"
echo " - Secret Manager App: vault.chief-ai.svc.cluster.local:8200"
echo "=========================================================="