from fastapi import FastAPI, APIRouter, HTTPException
from dotenv import load_dotenv
from starlette.middleware.cors import CORSMiddleware
from motor.motor_asyncio import AsyncIOMotorClient
import os
import logging
from pathlib import Path
from pydantic import BaseModel, Field
from typing import List
import uuid
from datetime import datetime
import httpx


ROOT_DIR = Path(__file__).parent
load_dotenv(ROOT_DIR / '.env')

# MongoDB connection
mongo_url = os.environ['MONGO_URL']
client = AsyncIOMotorClient(mongo_url)
db = client[os.environ['DB_NAME']]

# Create the main app without a prefix
app = FastAPI()

# Create a router with the /api prefix
api_router = APIRouter(prefix="/api")


# Define Models
class StatusCheck(BaseModel):
    id: str = Field(default_factory=lambda: str(uuid.uuid4()))
    client_name: str
    timestamp: datetime = Field(default_factory=datetime.utcnow)

class StatusCheckCreate(BaseModel):
    client_name: str

# Add your routes to the router instead of directly to app
@api_router.get("/")
async def root():
    return {"message": "Hello World"}

@api_router.post("/status", response_model=StatusCheck)
async def create_status_check(input: StatusCheckCreate):
    status_dict = input.dict()
    status_obj = StatusCheck(**status_dict)
    _ = await db.status_checks.insert_one(status_obj.dict())
    return status_obj

@api_router.get("/status", response_model=List[StatusCheck])
async def get_status_checks():
    status_checks = await db.status_checks.find().to_list(1000)
    return [StatusCheck(**status_check) for status_check in status_checks]

# Blockchain API Proxy Routes
@api_router.get("/blockchain/status")
async def get_blockchain_status():
    try:
        async with httpx.AsyncClient() as client:
            response = await client.get("http://localhost:8002/api/status")
            return response.json()
    except Exception as e:
        raise HTTPException(status_code=503, detail=f"Blockchain API unavailable: {str(e)}")

@api_router.get("/blockchain/contracts")
async def get_blockchain_contracts():
    try:
        async with httpx.AsyncClient() as client:
            response = await client.get("http://localhost:8002/api/contracts")
            return response.json()
    except Exception as e:
        raise HTTPException(status_code=503, detail=f"Blockchain API unavailable: {str(e)}")

@api_router.post("/blockchain/contracts/deploy")
async def deploy_blockchain_contract(contract_data: dict):
    try:
        # Convert camelCase to snake_case if needed
        blockchain_params = {
            "creator": contract_data.get("creator"),
            "bytecode": contract_data.get("bytecode"),
            "abi": contract_data.get("abi"),
            "token_type": contract_data.get("tokenType")
        }
        
        async with httpx.AsyncClient() as client:
            response = await client.post("http://localhost:8002/api/contracts/deploy", json=blockchain_params)
            return response.json()
    except Exception as e:
        raise HTTPException(status_code=503, detail=f"Blockchain API unavailable: {str(e)}")

@api_router.get("/blockchain/dex/pools")
async def get_dex_pools():
    try:
        async with httpx.AsyncClient() as client:
            response = await client.get("http://localhost:8002/api/dex/pools")
            return response.json()
    except Exception as e:
        raise HTTPException(status_code=503, detail=f"Blockchain API unavailable: {str(e)}")

@api_router.post("/blockchain/dex/swap")
async def perform_dex_swap(swap_data: dict):
    try:
        # Convert camelCase frontend params to snake_case blockchain params
        blockchain_params = {
            "pool_id": swap_data.get("poolId"),
            "user_address": swap_data.get("userAddress"),
            "token_in": swap_data.get("tokenIn"),
            "amount_in": swap_data.get("amountIn"),
            "min_amount_out": swap_data.get("minAmountOut")
        }
        
        async with httpx.AsyncClient() as client:
            response = await client.post("http://localhost:8002/api/dex/swap", json=blockchain_params)
            return response.json()
    except Exception as e:
        raise HTTPException(status_code=503, detail=f"Blockchain API unavailable: {str(e)}")

# Include the router in the main app
app.include_router(api_router)

app.add_middleware(
    CORSMiddleware,
    allow_credentials=True,
    allow_origins=os.environ.get('CORS_ORIGINS', '*').split(','),
    allow_methods=["*"],
    allow_headers=["*"],
)

# Configure logging
logging.basicConfig(
    level=logging.INFO,
    format='%(asctime)s - %(name)s - %(levelname)s - %(message)s'
)
logger = logging.getLogger(__name__)

@app.on_event("shutdown")
async def shutdown_db_client():
    client.close()
