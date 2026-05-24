# HashBurst HVM Framework - Installation Guide

Complete installation guide for the HashBurst blockchain framework with HVM,
DeFi protocols, and web interface.

## Table of Contents

- [System Requirements](#system-requirements)
- [Quick Start](#quick-start)
- [Manual Installation](#manual-installation)
- [Configuration](#configuration)
- [Service Management](#service-management)
- [Troubleshooting](#troubleshooting)
- [Architecture Overview](#architecture-overview)

## System Requirements

### Minimum Requirements

- OS: Ubuntu 22.04+ or Ubuntu 24.04 LTS (recommended)
- RAM: 4 GB minimum, 8 GB recommended
- Storage: 20 GB free space
- CPU: 2 cores minimum, 4 cores recommended
- Network: Internet connection for dependency installation

### Required Software

- Go: 1.19 or later (blockchain-core), 1.22+ (hvm-framework)
- Node.js: 18.0 or later
- Python: 3.8 or later
- MongoDB: 5.0 or later
- Yarn: latest version
- Supervisor: for process management

## Quick Start

### Option 1: Automated Deployment (Recommended)

```bash
chmod +x deploy.sh
sudo ./deploy.sh
```

The script checks and installs all dependencies, builds blockchain-core and
frontend, configures all services, starts the complete stack, and performs
health checks.

**Access points after deployment:**

- Web interface: http://localhost:3000
- Backend API: http://localhost:8001
- Blockchain API: http://localhost:8002
- Standalone HVM: http://localhost:8181 (if using hvm-framework only)

### Option 2: Standalone HVM (minimal setup)

If you only need the HVM runtime alongside the hashburst/blockchain node:

```bash
cd hvm-framework
go mod tidy
go build -o hashburst-hvm main.go
./hashburst-hvm
# Listening on 0.0.0.0:8181
```

## Manual Installation

### Step 1: System Dependencies

```bash
sudo apt update && sudo apt upgrade -y

# Go
sudo apt install -y golang-go

# Node.js and Yarn
curl -fsSL https://deb.nodesource.com/setup_18.x | sudo -E bash -
sudo apt-get install -y nodejs
npm install -g yarn

# Python
sudo apt install -y python3 python3-pip python3-venv

# MongoDB
wget -qO - https://www.mongodb.org/static/pgp/server-5.0.asc | sudo apt-key add -
echo "deb [ arch=amd64,arm64 ] https://repo.mongodb.org/apt/ubuntu focal/mongodb-org/5.0 multiverse" \
    | sudo tee /etc/apt/sources.list.d/mongodb-org-5.0.list
sudo apt-get update && sudo apt-get install -y mongodb-org

# Supervisor
sudo apt install -y supervisor

# Start services
sudo systemctl start mongod supervisor
sudo systemctl enable mongod supervisor
```

### Step 2: Build Blockchain Core

```bash
cd blockchain-core
go mod tidy
go build -o hashburst-core main.go
chmod +x hashburst-core

# Verify
./hashburst-core --help
```

### Step 3: Build Standalone HVM (optional)

```bash
cd hvm-framework
go mod tidy
go build -o hashburst-hvm main.go
chmod +x hashburst-hvm
```

### Step 4: Setup Backend

```bash
cd backend
python3 -m venv venv
source venv/bin/activate
pip install --upgrade pip
pip install -r requirements.txt
```

### Step 5: Setup Frontend

```bash
cd frontend
yarn install

# Production build (optional)
yarn build
```

### Step 6: Configure Environment

**Backend** (`backend/.env`):

```env
MONGO_URL=mongodb://localhost:27017/hashburst_blockchain
DB_NAME=hashburst_blockchain
PYTHONPATH=/app/backend
CORS_ORIGINS=http://localhost:3000
```

**Frontend** (`frontend/.env`):

```env
REACT_APP_BACKEND_URL=http://localhost:8001
WDS_SOCKET_PORT=443
```

### Step 7: Start Services

```bash
# Blockchain core (API mode)
cd blockchain-core
nohup ./hashburst-core api > blockchain.log 2>&1 &

# Backend
cd backend
source venv/bin/activate
uvicorn server:app --host 0.0.0.0 --port 8001 &

# Frontend
cd frontend
yarn start &
```

## Service Management

### Supervisor Configuration

Create `/etc/supervisor/conf.d/hashburst.conf`:

```ini
[program:hashburst-blockchain]
command=/app/blockchain-core/hashburst-core api
directory=/app/blockchain-core
user=root
autostart=true
autorestart=true
stderr_logfile=/var/log/supervisor/hashburst-blockchain.err.log
stdout_logfile=/var/log/supervisor/hashburst-blockchain.out.log

[program:hashburst-backend]
command=python -m uvicorn server:app --host 0.0.0.0 --port 8001
directory=/app/backend
user=root
autostart=true
autorestart=true
stderr_logfile=/var/log/supervisor/hashburst-backend.err.log
stdout_logfile=/var/log/supervisor/hashburst-backend.out.log

[program:hashburst-frontend]
command=yarn start
directory=/app/frontend
user=root
autostart=true
autorestart=true
stderr_logfile=/var/log/supervisor/hashburst-frontend.err.log
stdout_logfile=/var/log/supervisor/hashburst-frontend.out.log
environment=PORT=3000
```

```bash
sudo supervisorctl reread
sudo supervisorctl update
sudo supervisorctl start all
sudo supervisorctl status
```

### Integration with hashburst/blockchain Node

If running alongside the production node from hashburst/blockchain, use
hvm-framework instead of the full blockchain-core stack:

```bash
# systemd unit for hvm-framework
cat > /etc/systemd/system/hashburst-hvm.service << 'UNIT'
[Unit]
Description=HashBurst HVM Framework
After=network.target hashburst-node.service

[Service]
Type=simple
ExecStart=/usr/local/bin/hashburst-hvm
Restart=always
RestartSec=5
User=root
Environment=HVM_PORT=8181
StandardOutput=append:/var/log/hashburst/hvm.log
StandardError=append:/var/log/hashburst/hvm.log

[Install]
WantedBy=multi-user.target
UNIT

systemctl daemon-reload
systemctl enable --now hashburst-hvm
```

nginx proxy for hvm-framework (add to existing server block):

```nginx
location /hvm/ {
    proxy_pass         http://127.0.0.1:8181/;
    proxy_http_version 1.1;
    proxy_set_header   Host $host;
    proxy_read_timeout 60s;
}
```

## Troubleshooting

### Go not found

```bash
export PATH=$PATH:/usr/local/go/bin
echo 'export PATH=$PATH:/usr/local/go/bin' >> ~/.bashrc
```

### Port already in use

```bash
sudo fuser -k 8002/tcp   # blockchain-core
sudo fuser -k 8001/tcp   # backend
sudo fuser -k 3000/tcp   # frontend
sudo fuser -k 8181/tcp   # hvm-framework
```

### MongoDB connection failed

```bash
sudo systemctl start mongod
sudo systemctl status mongod
```

### Blockchain core does not start

```bash
cd blockchain-core
cat blockchain.log
go clean && go build -o hashburst-core main.go
```

### Check all service status

```bash
ps aux | grep -E "(hashburst|node|python|uvicorn)"
netstat -tlnp | grep -E "(3000|8001|8002|8181)"
tail -f /var/log/supervisor/hashburst-*.log
```

### Performance Tuning

For production environments:

```bash
# Optimized Go build
cd blockchain-core
go build -ldflags="-s -w" -o hashburst-core main.go

# Production React build
cd frontend
yarn build
# Serve with nginx instead of yarn start
```

## Architecture Overview

```
+-------------------+     +-------------------+     +-------------------+
|   Frontend        |     |   Backend         |     |  Blockchain Core  |
|   (React)         |<--->|   (FastAPI)       |<--->|  (Go)             |
|   Port: 3000      |     |   Port: 8001      |     |  Port: 8002       |
+-------------------+     +-------------------+     +-------------------+
                                    |                         |
                          +------------------+      +------------------+
                          |   MongoDB        |      |  HVM Framework   |
                          |   Port: 27017    |      |  Port: 8181      |
                          +------------------+      +------------------+
```

### Technology Stack

- Frontend: React 18, Tailwind CSS, Axios, shadcn/ui
- Backend: FastAPI, Python 3.8+, Motor (async MongoDB)
- Blockchain Core: Go 1.19+, Gorilla WebSocket, libp2p
- HVM Framework: Go 1.22+ (standalone, no external dependencies)
- Database: MongoDB 5.0+
- Process Management: Supervisor or systemd

### Key Features

- HVM (HashBurst Virtual Machine): native smart contract execution
- Token Standards: HBT-20 (fungible) and HBT-721 (NFT)
- Scalability: sharding (4 shards), sidechains, state channels
- DeFi Protocols: DEX with AMM, lending with liquidation, staking with validators
- Web Interface: React dashboard with real-time metrics
- WebSocket: live blockchain updates
- REST API: complete RESTful interface with Swagger documentation

## Updates and Maintenance

```bash
# Update blockchain-core
cd blockchain-core
go mod tidy
go build -ldflags="-s -w" -o hashburst-core main.go
sudo supervisorctl restart hashburst-blockchain

# Update backend
cd backend
source venv/bin/activate
pip install --upgrade -r requirements.txt
sudo supervisorctl restart hashburst-backend

# Update frontend
cd frontend
yarn upgrade
yarn build
sudo supervisorctl restart hashburst-frontend

# Update hvm-framework
cd hvm-framework
go mod tidy
go build -o /usr/local/bin/hashburst-hvm main.go
systemctl restart hashburst-hvm
```

## Backup

```bash
# MongoDB
mongodump --db hashburst_blockchain --out /backup/mongodb/

# Configuration files
tar -czf /backup/config.tar.gz backend/.env frontend/.env

# Blockchain data
cp -r blockchain-core/data /backup/blockchain-data/
```

For usage instructions, see [USAGE_GUIDE.md](USAGE_GUIDE.md).
