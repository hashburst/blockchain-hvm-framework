# HashBurst HVM Framework - Usage Guide

Complete guide for using the HashBurst blockchain platform with HVM,
DeFi protocols, and scalability features.

## Table of Contents

- [Getting Started](#getting-started)
- [Web Interface](#web-interface)
- [Smart Contracts (HVM)](#smart-contracts-hvm)
- [DeFi Protocols](#defi-protocols)
- [CLI Commands](#cli-commands)
- [API Reference](#api-reference)
- [Advanced Features](#advanced-features)
- [Development and Customization](#development-and-customization)

## Getting Started

### Access Points

After installation:

- Web Dashboard: http://localhost:3000
- Backend API (Swagger): http://localhost:8001/docs
- Blockchain API: http://localhost:8002/api/status
- Standalone HVM: http://localhost:8181/health
- CLI: `./hashburst-core cli`

### First Steps

1. Check system status via the web dashboard
2. Explore smart contracts on the Smart Contracts page
3. Try DeFi features in the DeFi section
4. Review blockchain data in the Explorer

## Web Interface

### Dashboard Overview

Real-time blockchain metrics:

**Core Metrics:**
- HVM Contracts: number of deployed smart contracts
- Active Shards: scalability shards in operation
- Sidechains: layer 2 chains connected to main chain
- Validators: active network validators

**DeFi Statistics:**
- DEX: liquidity pools, total trades, total liquidity
- Lending: active markets, users, liquidations
- Staking: total staked, reward rates

The dashboard refreshes every 10 seconds.

## Smart Contracts (HVM)

### HashBurst Virtual Machine

HVM supports three contract types:

- **HBT-20**: fungible tokens (ERC-20 compatible)
- **HBT-721**: non-fungible tokens (ERC-721 compatible)
- **Generic**: custom contract logic

### Deploying Contracts

#### Via API (blockchain-core, port 8002)

```bash
curl -X POST http://localhost:8002/api/contracts/deploy \
  -H "Content-Type: application/json" \
  -d '{
    "creator": "0xYourAddress",
    "token_type": "HBT-20",
    "bytecode": "demo_bytecode",
    "abi": "demo_abi"
  }'
```

#### Via Backend Proxy (port 8001)

```bash
curl -X POST http://localhost:8001/api/blockchain/contracts/deploy \
  -H "Content-Type: application/json" \
  -d '{
    "creator": "0xYourAddress",
    "tokenType": "HBT-20",
    "bytecode": "demo_bytecode",
    "abi": "demo_abi"
  }'
```

#### Via Standalone HVM (port 8181)

```bash
curl -X POST http://localhost:8181/api/contracts \
  -H "Content-Type: application/json" \
  -d '{
    "type": "HBT-20",
    "owner": "0xYourAddress",
    "name": "MyToken",
    "symbol": "MTK"
  }'
```

### HBT-20 Token Operations

```bash
# Mint tokens
curl -X POST http://localhost:8002/api/contracts/call \
  -H "Content-Type: application/json" \
  -d '{
    "address": "0xContractAddress",
    "method": "mint",
    "args": ["0xRecipient", "1000"]
  }'

# Transfer tokens
curl -X POST http://localhost:8002/api/contracts/call \
  -H "Content-Type: application/json" \
  -d '{
    "address": "0xContractAddress",
    "method": "transfer",
    "args": ["0xFrom", "0xTo", "100"]
  }'

# Check balance
curl -X POST http://localhost:8002/api/contracts/call \
  -H "Content-Type: application/json" \
  -d '{
    "address": "0xContractAddress",
    "method": "balanceOf",
    "args": ["0xAccount"]
  }'

# Total supply
curl -X POST http://localhost:8002/api/contracts/call \
  -H "Content-Type: application/json" \
  -d '{
    "address": "0xContractAddress",
    "method": "totalSupply",
    "args": []
  }'
```

### HBT-721 NFT Operations

```bash
# Mint NFT
curl -X POST http://localhost:8002/api/contracts/call \
  -H "Content-Type: application/json" \
  -d '{
    "address": "0xContractAddress",
    "method": "mint",
    "args": ["0xRecipient", "https://metadata-url.com/1"]
  }'

# Transfer NFT
curl -X POST http://localhost:8002/api/contracts/call \
  -H "Content-Type: application/json" \
  -d '{
    "address": "0xContractAddress",
    "method": "transfer",
    "args": ["0xFrom", "0xTo", "1"]
  }'

# Check owner
curl -X POST http://localhost:8002/api/contracts/call \
  -H "Content-Type: application/json" \
  -d '{
    "address": "0xContractAddress",
    "method": "ownerOf",
    "args": ["1"]
  }'
```

### Cross-Chain Compatibility

HVM contracts can generate compatible bytecode for:
- Ethereum (ERC-20/721)
- Binance Smart Chain (BEP-20/721)
- Tron (TRC-20/721)

## DeFi Protocols

### Decentralized Exchange (DEX)

#### Token Swapping

```bash
curl -X POST http://localhost:8001/api/blockchain/dex/swap \
  -H "Content-Type: application/json" \
  -d '{
    "poolId": "HBT-USDC",
    "userAddress": "0xYourAddress",
    "tokenIn": "HBT",
    "amountIn": "100",
    "minAmountOut": "1"
  }'
```

#### Get Pool Information

```bash
curl http://localhost:8001/api/blockchain/dex/pools
```

### Lending Protocol

```bash
# Supply tokens to earn interest
curl -X POST http://localhost:8002/api/lending/supply \
  -H "Content-Type: application/json" \
  -d '{
    "userAddress": "0xYourAddress",
    "token": "HBT",
    "amount": "1000"
  }'

# Borrow against collateral
curl -X POST http://localhost:8002/api/lending/borrow \
  -H "Content-Type: application/json" \
  -d '{
    "userAddress": "0xYourAddress",
    "token": "USDC",
    "amount": "500"
  }'
```

Positions with health factor below 100% are liquidated automatically.

### Staking Protocol

```bash
# Register as validator
curl -X POST http://localhost:8002/api/staking/register-validator \
  -H "Content-Type: application/json" \
  -d '{
    "address": "0xValidatorAddress",
    "name": "My Validator",
    "selfStake": "10000",
    "commission": "500"
  }'

# Delegate to validator
curl -X POST http://localhost:8001/api/blockchain/staking/delegate \
  -H "Content-Type: application/json" \
  -d '{
    "delegatorAddress": "0xYourAddress",
    "validatorAddress": "0xValidatorAddress",
    "amount": "1000"
  }'

# Claim rewards
curl -X POST http://localhost:8002/api/staking/claim-rewards \
  -H "Content-Type: application/json" \
  -d '{"userAddress": "0xYourAddress"}'
```

## CLI Commands

```bash
cd blockchain-core
./hashburst-core cli
```

Available commands:

```
hashburst> help
  help       - Show this help message
  status     - Show blockchain status
  contracts  - List deployed contracts
  dex        - Show DEX statistics
  lending    - Show lending protocol stats
  staking    - Show staking protocol stats
  shards     - Show sharding statistics
  sidechains - Show sidechain statistics
  channels   - Show state channel statistics
  mint       - Mint tokens (interactive)
  swap       - Swap tokens (interactive)
  exit       - Exit the program
```

Example CLI session:

```
hashburst> status
Hashburst Blockchain Status
HVM Contracts: 3
Shards: 4
Cross-shard transactions: 0
Sidechains: 1
State Channels: 0
DEX Pools: 1
Total Trades: 4
Lending Markets: 1
Active Users: 0
Validators: 1
Total Staked: 10000

hashburst> mint
Token Minting
Enter contract address: 0xa1b2c3d4e5f6...
Enter recipient address: 0x1234567890ab...
Enter amount: 1000
Minted 1000 tokens to 0x1234567890ab...
```

## API Reference

### Blockchain Core (port 8002)

```
GET  /api/status                  Full blockchain status
GET  /api/contracts               List all deployed contracts
POST /api/contracts/deploy        Deploy new contract (HBT-20, HBT-721)
POST /api/contracts/call          Call contract method
GET  /api/dex/pools               DEX pool information
POST /api/dex/swap                Perform token swap
GET  /api/lending/markets         Lending markets
POST /api/lending/supply          Supply assets to lending
POST /api/lending/borrow          Borrow against collateral
GET  /api/staking/validators      Validator information
POST /api/staking/delegate        Delegate to validator
POST /api/staking/register-validator  Register as validator
POST /api/staking/claim-rewards   Claim staking rewards
GET  /api/shards                  Sharding information
GET  /api/sidechains              Sidechain information
GET  /api/channels                State channel information
WS   /ws                          Real-time updates
```

### Backend Proxy (port 8001)

All blockchain endpoints available at `/api/blockchain/<path>`.
Additional endpoints:
```
GET  /api/status     Backend health check
POST /api/status     Create status check (MongoDB)
GET  /docs           Swagger API documentation
```

### Standalone HVM (port 8181)

```
GET  /health          Health check with contract count
GET  /api/contracts   List deployed contracts
POST /api/contracts   Deploy new contract
GET  /api/contracts/<address>  Get specific contract
```

### WebSocket (port 8002)

```javascript
const ws = new WebSocket('ws://localhost:8002/ws');
ws.onmessage = (event) => {
    const data = JSON.parse(event.data);
    // data contains live blockchain updates
};
ws.send(JSON.stringify({ command: 'subscribe', args: ['blockchain_status'] }));
```

## Advanced Features

### Scalability Solutions

**Sharding** — transactions distributed across 4 shards by address hash:

```bash
curl http://localhost:8002/api/shards
curl http://localhost:8002/api/shards/cross-shard-txs
```

**Sidechains** — layer 2 chains for specific applications:

```bash
curl -X POST http://localhost:8002/api/sidechains/create \
  -H "Content-Type: application/json" \
  -d '{
    "id": "gaming-sidechain",
    "name": "Gaming Sidechain",
    "description": "High-performance sidechain for gaming DApps",
    "chainParams": {
      "blockTime": "2s",
      "maxBlockSize": 2048000,
      "minValidators": 3
    }
  }'
```

**State Channels** — instant off-chain transactions:

```bash
curl -X POST http://localhost:8002/api/channels/open \
  -H "Content-Type: application/json" \
  -d '{
    "participants": ["0xUser1", "0xUser2"],
    "initialBalances": {"0xUser1": "1000", "0xUser2": "1000"},
    "timeout": "24h"
  }'
```

### Bridge Operations

```bash
# Deposit to sidechain
curl -X POST http://localhost:8002/api/bridge/deposit \
  -H "Content-Type: application/json" \
  -d '{
    "sidechainId": "defi-sidechain",
    "from": "0xMainChainAddress",
    "to": "0xSidechainAddress",
    "amount": "1000",
    "mainchainTxHash": "0xTxHash"
  }'

# Withdraw from sidechain
curl -X POST http://localhost:8002/api/bridge/withdraw \
  -H "Content-Type: application/json" \
  -d '{
    "sidechainId": "defi-sidechain",
    "from": "0xSidechainAddress",
    "to": "0xMainChainAddress",
    "amount": "500"
  }'
```

## Development and Customization

### Extending HBT-20 Tokens

```go
type CustomToken struct {
    *hvm.HBT20Token
    MaxSupply     *big.Int
    MintingPaused bool
}

func (ct *CustomToken) MintWithLimit(to string, amount *big.Int) error {
    if ct.MintingPaused {
        return errors.New("minting is paused")
    }
    newSupply := new(big.Int).Add(ct.TotalSupply, amount)
    if newSupply.Cmp(ct.MaxSupply) > 0 {
        return errors.New("would exceed max supply")
    }
    return ct.HBT20Token.Mint(to, amount)
}
```

### Adding Custom Frontend Pages

```javascript
// Custom analytics page
const AnalyticsPage = () => (
    <div className="py-12">
        <div className="max-w-7xl mx-auto px-4">
            <h1 className="text-4xl font-extrabold text-white">Analytics</h1>
        </div>
    </div>
);

// Add to App.js
<Route path="/analytics" element={<AnalyticsPage />} />
```

## Best Practices

### Security

- Do not hardcode private keys in contracts or frontend code
- Validate all user inputs before blockchain operations
- Implement rate limiting on API endpoints
- Use proper authentication for sensitive operations

### Performance

- Batch multiple operations when possible
- Implement caching for frequently accessed data
- Use connection pooling for database operations
- Monitor resource usage and set up alerting

### Development Workflow

- Test on local environment before deploying
- Use comprehensive logging for debugging
- Track contract versions and migrations
- Document all custom implementations

## Troubleshooting Checklist

- All services running (blockchain-core, backend, frontend)
- MongoDB accessible and healthy
- No port conflicts (3000, 8001, 8002, 8181)
- Environment variables correctly set in .env files
- Sufficient system resources (RAM, CPU, disk)

For installation instructions, see [INSTALLATION_GUIDE.md](INSTALLATION_GUIDE.md).
