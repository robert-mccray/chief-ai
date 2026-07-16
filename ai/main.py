from fastapi import FastAPI, HTTPException
from pydantic import BaseModel
import requests
import os

app = FastAPI(title="Chief AI - Inference Service")

# Point this to Ollama (localhost for local dev, or the k3s service name later)
OLLAMA_ENDPOINT = os.getenv("OLLAMA_ENDPOINT", "http://localhost:11434")
MODEL_NAME = os.getenv("MODEL_NAME", "llama3")

# Define the data contract the Go Orchestrator will send us
class SynthesisRequest(BaseModel):
    agent_role: str
    user_intent: str
    system_context: str

class SynthesisResponse(BaseModel):
    command: str

@app.post("/synthesize", response_model=SynthesisResponse)
async def synthesize_command(request: SynthesisRequest):
    """
    Takes an intent from the Go Orchestrator, wraps it in complex agent logic,
    queries the LLM, and returns the strict execution string.
    """
    
    # In the future, this is where you inject LangChain, Vector DB lookups, 
    # and dynamic RAG context based on the agent_role.
    
    strict_prompt = f"""
    {request.system_context}
    
    CRITICAL INSTRUCTION: You are an execution agent with role: {request.agent_role}. 
    Output ONLY the raw, valid shell command. No markdown, no greetings.
    """

    payload = {
        "model": MODEL_NAME,
        "stream": False,
        "messages": [
            {"role": "system", "content": strict_prompt},
            {"role": "user", "content": request.user_intent}
        ]
    }

    try:
        response = requests.post(f"{OLLAMA_ENDPOINT}/api/chat", json=payload)
        response.raise_for_status()
        data = response.json()
        
        raw_output = data.get("message", {}).get("content", "").strip()
        
        # Clean markdown formatting if the LLM hallucinates it
        if raw_output.startswith("```"):
            raw_output = "\n".join(raw_output.split("\n")[1:-1])
            
        return SynthesisResponse(command=raw_output.strip())
        
    except Exception as e:
        raise HTTPException(status_code=500, detail=str(e))

if __name__ == "__main__":
    import uvicorn
    # Run the API on port 8000
    uvicorn.run(app, host="0.0.0.0", port=8000)