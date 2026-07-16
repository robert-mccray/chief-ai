#!/bin/bash
echo "🚀 Booting Chief AI Local Development Environment..."

# 1. Start Kubernetes Port Forwards in the background
echo "🚀 Booting Chief AI Local Development Environment..."
kubectl port-forward svc/redis 6379:6379 -n chief-ai > /dev/null 2>&1 &
REDIS_PID=$!
kubectl port-forward svc/vault 8200:8200 -n chief-ai > /dev/null 2>&1 &
VAULT_PID=$!
kubectl port-forward svc/postgres 5432:5432 -n chief-ai > /dev/null 2>&1 &
PG_PID=$!

# wait a couple of seconds for tunnels to establish
sleep 2

# 2. Start the Python AI Service in the background
echo "🧠 Starting Python AI Service..."
cd ai
source venv/Scripts/activate
python main.py > /dev/null 2>&1 &
PYTHON_PID=$!
cd ..

echo "✅ Infrastructure and AI Brain are online."

# 3. Trap Ctrl+C to cleanly shut down all background processes when you exit
trap "echo '🛑 Shutting down environment...'; kill $REDIS_PID $VAULT_PID $PG_PID $PYTHON_PID; exit" INT TERM

# 4. Start the Go Orchestrator in the foreground
echo "⚙️ Starting Go Orchestrator..."
cd orchestrator
go run cmd/main.go