#!/usr/bin/env bash
# HashBurst HVM Framework - Automated Deployment Script
# Ubuntu 22.04+ / Ubuntu 24.04 LTS
set -e

RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m'

ok()   { echo -e "${GREEN}[OK]${NC}    $1"; }
warn() { echo -e "${YELLOW}[WARN]${NC}  $1"; }
err()  { echo -e "${RED}[ERROR]${NC} $1"; }
info() { echo -e "${BLUE}[INFO]${NC}  $1"; }

echo "HashBurst HVM Framework - Deployment Starting"
echo "============================================="

if [[ $EUID -ne 0 ]]; then
   err "This script must be run as root"
   exit 1
fi

info "Environment: $(whoami) @ $(hostname) - $(date)"
echo ""

# 1. System dependencies
info "[1/10] Checking system dependencies..."

if ! command -v go &>/dev/null; then
    warn "Go not found, installing..."
    apt update && apt install -y golang-go
else
    ok "Go: $(go version)"
fi

if ! command -v node &>/dev/null; then
    err "Node.js not found. Install Node.js 18+ and retry."
    exit 1
else
    ok "Node.js: $(node --version)"
fi

if ! command -v yarn &>/dev/null; then
    err "Yarn not found. Install yarn and retry."
    exit 1
else
    ok "Yarn: $(yarn --version)"
fi

if ! systemctl is-active --quiet supervisor; then
    warn "Supervisor not running, starting..."
    systemctl start supervisor
else
    ok "Supervisor: running"
fi

# 2. Build blockchain-core
info "[2/10] Building blockchain-core..."
cd /app/blockchain-core

if [ ! -f "go.mod" ]; then
    err "go.mod not found in blockchain-core"
    exit 1
fi

go mod tidy
go build -ldflags="-s -w" -o hashburst-core main.go

if [ ! -f "hashburst-core" ]; then
    err "Build failed: hashburst-core binary not produced"
    exit 1
fi

chmod +x hashburst-core
ok "blockchain-core built: $(ls -lh hashburst-core | awk '{print $5}')"

# 3. Build hvm-framework
info "[3/10] Building hvm-framework..."
cd /app/hvm-framework

if [ -f "go.mod" ]; then
    go mod tidy
    go build -ldflags="-s -w" -o hashburst-hvm main.go
    chmod +x hashburst-hvm
    cp hashburst-hvm /usr/local/bin/hashburst-hvm
    ok "hvm-framework built"
else
    warn "hvm-framework/go.mod not found, skipping"
fi

# 4. Install backend dependencies
info "[4/10] Installing backend dependencies..."
cd /app/backend

if [ ! -f "requirements.txt" ]; then
    err "requirements.txt not found in backend"
    exit 1
fi

if [ ! -d "venv" ]; then
    python3 -m venv venv
fi

source venv/bin/activate
pip install --upgrade pip --quiet
pip install -r requirements.txt --quiet
ok "Backend dependencies installed"

# 5. Install frontend dependencies
info "[5/10] Installing frontend dependencies..."
cd /app/frontend

if [ ! -f "package.json" ]; then
    err "package.json not found in frontend"
    exit 1
fi

yarn install --silent
ok "Frontend dependencies installed"

# 6. Build frontend
info "[6/10] Building frontend..."
yarn build && ok "Frontend production build completed" || warn "Production build failed, using development mode"

# 7. Environment configuration
info "[7/10] Configuring environment..."

if [ ! -f "/app/backend/.env" ]; then
    cat > /app/backend/.env << 'ENVEOF'
MONGO_URL=mongodb://localhost:27017/hashburst_blockchain
DB_NAME=hashburst_blockchain
PYTHONPATH=/app/backend
CORS_ORIGINS=http://localhost:3000
ENVEOF
    warn "backend/.env created with defaults — review before production use"
fi

if [ ! -f "/app/frontend/.env" ]; then
    cat > /app/frontend/.env << 'ENVEOF'
REACT_APP_BACKEND_URL=http://localhost:8001
WDS_SOCKET_PORT=443
ENVEOF
    warn "frontend/.env created with defaults"
fi

ok "Environment configured"

# 8. MongoDB setup
info "[8/10] Setting up MongoDB..."

if ! systemctl is-active --quiet mongod; then
    warn "MongoDB not running, starting..."
    systemctl start mongod
    systemctl enable mongod
else
    ok "MongoDB: running"
fi

sleep 3

# 9. Supervisor configuration
info "[9/10] Configuring Supervisor..."

if [ ! -f "/etc/supervisor/conf.d/hashburst.conf" ]; then
    cat > /etc/supervisor/conf.d/hashburst.conf << 'SUPEOF'
[program:hashburst-blockchain]
command=/app/blockchain-core/hashburst-core api
directory=/app/blockchain-core
user=root
autostart=true
autorestart=true
stderr_logfile=/var/log/supervisor/hashburst-blockchain.err.log
stdout_logfile=/var/log/supervisor/hashburst-blockchain.out.log
environment=PORT=8002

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
SUPEOF
    ok "Supervisor configuration created"
fi

supervisorctl reread
supervisorctl update

# 10. Start services and health check
info "[10/10] Starting services..."

supervisorctl stop all 2>/dev/null || true
fuser -k 8002/tcp 2>/dev/null || true
fuser -k 8001/tcp 2>/dev/null || true
fuser -k 3000/tcp 2>/dev/null || true
sleep 2

# Start blockchain-core
cd /app/blockchain-core
nohup ./hashburst-core api > blockchain.log 2>&1 &
BLOCKCHAIN_PID=$!
sleep 3

if ! curl -sf http://localhost:8002/api/status >/dev/null; then
    err "Blockchain-core failed to start. Check blockchain.log"
    kill $BLOCKCHAIN_PID 2>/dev/null || true
    exit 1
fi
ok "Blockchain-core started (PID: $BLOCKCHAIN_PID)"

# Start backend
cd /app/backend
source venv/bin/activate
supervisorctl start hashburst-backend 2>/dev/null || \
    (python -m uvicorn server:app --host 0.0.0.0 --port 8001 &)
sleep 3

if ! curl -sf http://localhost:8001/api/blockchain/status >/dev/null; then
    err "Backend failed to start"
    exit 1
fi
ok "Backend API started"

# Start frontend
supervisorctl start hashburst-frontend 2>/dev/null || \
    (cd /app/frontend && yarn start &)
sleep 5

FRONTEND_STATUS=$(curl -s -o /dev/null -w "%{http_code}" http://localhost:3000)
if [ "$FRONTEND_STATUS" = "200" ]; then
    ok "Frontend started"
else
    err "Frontend health check failed (HTTP $FRONTEND_STATUS)"
fi

# Summary
echo ""
echo "=================================================="
ok "HASHBURST HVM FRAMEWORK DEPLOYMENT COMPLETE"
echo "=================================================="
echo ""
echo "  Blockchain Core:  http://localhost:8002"
echo "  Backend API:      http://localhost:8001"
echo "  Frontend UI:      http://localhost:3000"
echo "  API Docs:         http://localhost:8001/docs"
echo ""
info "Service commands:"
echo "  sudo supervisorctl status"
echo "  sudo supervisorctl restart all"
echo "  sudo supervisorctl stop all"
echo ""
info "Log files:"
echo "  blockchain:  /app/blockchain-core/blockchain.log"
echo "  backend:     /var/log/supervisor/hashburst-backend.*.log"
echo "  frontend:    /var/log/supervisor/hashburst-frontend.*.log"
echo ""
info "Verify:"
echo "  curl http://localhost:8002/api/status"
echo "  curl http://localhost:8001/api/blockchain/status"

exit 0
