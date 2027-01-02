# HashBurst HVM Framework

## Release references

[HVM framework v2.0.0](https://github.com/hashburst/blockchain-hvm-framework/releases/tag/v2.0.0) · [Node Installer v2.2.3](https://github.com/hashburst/node-installer/releases/tag/v2.2.3) · [Installation and verification](https://github.com/hashburst/node-installer/blob/v2.2.3/docs/operations/INSTALLER-v2.2.3-PRODUCTIVE.md)

The full-node profile requires a live TEP reader and private storage. Installer v2.2.3 starts the HVM observer and Web3 after explicit activation. Mining stays off. Earlier v2.2.2 instructions apply only to isolated field tests.


Complete framework for the HashBurst blockchain with HashBurst Virtual Machine (HVM),
DeFi protocols, scalability solutions, and a React web interface.

## Repository Structure

```
blockchain-hvm-framework/
|
|-- blockchain-core/        Go implementation: HVM, DeFi, scalability, P2P
|   |-- hvm/hvm.go          HashBurst Virtual Machine (HBT-20, HBT-721)
|   |-- defi/               DEX, lending protocol, staking protocol
|   |-- scalability/        Sharding, sidechains, state channels
|   |-- core-sourcecode/    Reference implementations (APoW, mining, wallet)
|   |-- main.go             HTTP API server + CLI entry point
|   `-- go.mod
|
|-- hvm-framework/          Standalone HVM Go service (minimal runtime)
|   |-- hvm/hvm.go          Simplified HBT-20/HBT-721 runtime
|   |-- main.go
|   `-- go.mod
|
|-- blockchain-master/      Reference blockchain source and documentation
|   |-- GO/                 Core Go source files
|   |-- evm/                EVM compatibility layer and PHP API
|   `-- hashburstNetworksBuilderFramework/   Python network builder
|
|-- backend/                FastAPI Python proxy
|   |-- server.py           REST API proxy to blockchain-core
|   `-- requirements.txt
|
|-- frontend/               React web interface
|   |-- src/App.js          Main dashboard (blockchain metrics, DeFi, contracts)
|   `-- package.json
|
|-- deploy.sh               Automated deployment script (Ubuntu/Debian)
|-- backend_test.py         API integration tests
|-- INSTALLATION_GUIDE.md   Complete installation guide
|-- USAGE_GUIDE.md          Usage guide (API, CLI, DeFi, contracts)
`-- README.md               This file
```

## Components

### blockchain-core (Go, port 8002)

The main blockchain implementation. Provides:

- **HVM**: deploy and call HBT-20 fungible tokens and HBT-721 NFTs
- **DEX**: AMM liquidity pools and order book trading
- **Lending**: supply/borrow with liquidation
- **Staking**: validator registration and delegation
- **Sharding**: 4-shard transaction distribution
- **Sidechains**: layer 2 chains with bridge operations
- **State Channels**: instant off-chain transactions
- **WebSocket**: real-time updates on port 8002/ws

### hvm-framework (Go, port 8181)

Standalone minimal HVM service compatible with the hashburst/blockchain node.
Exposes `/health` and `/api/contracts` (GET/POST).
Used when the full blockchain-core stack is not needed.

### backend (Python/FastAPI, port 8001)

REST proxy that forwards requests from the frontend to blockchain-core.
Adds MongoDB persistence for status checks.
Swagger UI available at `http://localhost:8001/docs`.

### frontend (React, port 3000)

Web dashboard showing real-time blockchain metrics, smart contract management,
DeFi operations (swap, lend, stake), and scalability statistics.

## Quick Start

```bash
# Automated deployment (Ubuntu 24.04, requires root)
chmod +x deploy.sh
sudo ./deploy.sh

# Manual: build blockchain-core
cd blockchain-core
go mod tidy
go build -o hashburst-core main.go
./hashburst-core api   # starts HTTP API on :8002
./hashburst-core cli   # interactive CLI

# Manual: start hvm-framework (standalone)
cd hvm-framework
go build -o hashburst-hvm main.go
./hashburst-hvm        # starts HVM on :8181

# Manual: start backend
cd backend
python3 -m venv venv && source venv/bin/activate
pip install -r requirements.txt
uvicorn server:app --host 0.0.0.0 --port 8001

# Manual: start frontend
cd frontend
yarn install && yarn start
```

See [INSTALLATION_GUIDE.md](INSTALLATION_GUIDE.md) for the complete guide.
See [USAGE_GUIDE.md](USAGE_GUIDE.md) for API reference and examples.

## API Endpoints (blockchain-core, port 8002)

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/status` | Full blockchain status |
| GET | `/api/contracts` | List deployed contracts |
| POST | `/api/contracts/deploy` | Deploy HBT-20 or HBT-721 |
| POST | `/api/contracts/call` | Call contract method |
| GET | `/api/dex/pools` | DEX liquidity pools |
| POST | `/api/dex/swap` | Swap tokens |
| GET | `/api/lending/markets` | Lending markets |
| POST | `/api/lending/supply` | Supply assets |
| GET | `/api/staking/validators` | Active validators |
| POST | `/api/staking/delegate` | Delegate stake |
| GET | `/api/shards` | Sharding statistics |
| GET | `/api/sidechains` | Sidechain list |
| GET | `/api/channels` | State channels |
| WS | `/ws` | Real-time updates |

## hvm-framework API (port 8181)

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/health` | Health check |
| GET | `/api/contracts` | List contracts |
| POST | `/api/contracts` | Deploy HBT-20 or HBT-721 |

## Token Standards

**HBT-20** (fungible token): mint, transfer, balanceOf, totalSupply, approve, transferFrom

**HBT-721** (NFT): mint, transfer, ownerOf, tokenURI, approve, getApproved

## System Requirements

- OS: Ubuntu 22.04+ or Ubuntu 24.04 LTS (recommended)
- Go: 1.19 or later (blockchain-core), 1.22+ (hvm-framework)
- Node.js: 18.0 or later
- Python: 3.8 or later
- MongoDB: 5.0 or later (backend only)
- RAM: 4 GB minimum, 8 GB recommended
- Storage: 20 GB free

## Related Repositories

| Repository | Description |
|-----------|-------------|
| [hashburst/blockchain](https://github.com/hashburst/blockchain) | Production blockchain node (mainnet) |
| [Node Installer v2.2.2](https://github.com/hashburst/node-installer/releases/tag/v2.2.2) | Signed private bootstrap for isolated Linux field tests |
| [hashburst/HashBurst-Blockchain-WebApp-Core](https://github.com/hashburst/HashBurst-Blockchain-WebApp-Core) | Web application |

## License

MIT
