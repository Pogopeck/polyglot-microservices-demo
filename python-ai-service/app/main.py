import logging
import os
import requests
from fastapi import FastAPI, Header, HTTPException
from pydantic import BaseModel
from pythonjsonlogger import jsonlogger

# Structured JSON logging
log_handler = logging.StreamHandler()
formatter = jsonlogger.JsonFormatter()
log_handler.setFormatter(formatter)
logger = logging.getLogger()
logger.addHandler(log_handler)
logger.setLevel(logging.INFO)

app = FastAPI(title="AI Feature Service")

class AnalysisRequest(BaseModel):
    query: str

@app.post("/analyze")
def analyze(request: AnalysisRequest, authorization: str = Header(None)):
    if not authorization:
        raise HTTPException(status_code=401, detail="Missing token")
    
    # Optional: validate token with Go service (skip for demo)
    logger.info("Received analysis request", extra={"query": request.query})
    
    # Mock AI logic
    result = f"AI insight for: {request.query}"
    logger.info("Generated insight", extra={"result": result})
    
    return {"insight": result}