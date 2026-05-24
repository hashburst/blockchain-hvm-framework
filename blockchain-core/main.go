package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"math/big"
	"net/http"
	"os"
	"strconv"
	"time"

	"hashburst-blockchain/defi"
	"hashburst-blockchain/hvm"
	"hashburst-blockchain/scalability"

	"github.com/gorilla/websocket"
)

// HashburstCore represents the main blockchain core
type HashburstCore struct {
	HVM              *hvm.HVM
	ShardingManager  *scalability.ShardingManager
	SidechainManager *scalability.SidechainManager
	ChannelManager   *scalability.StateChannelManager
	DEX              *defi.DEX
	LendingProtocol  *defi.LendingProtocol
	StakingProtocol  *defi.StakingProtocol
	
	// CLI and API settings
	APIPort    string
	EnableCLI  bool
	EnableAPI  bool
}

// API Response structures
type APIResponse struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
}

// CLI Command structure
type CLICommand struct {
	Command string   `json:"command"`
	Args    []string `json:"args"`
}

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true // Allow connections from any origin
	},
}

// NewHashburstCore creates a new instance of the blockchain core
func NewHashburstCore() *HashburstCore {
	// Initialize HVM
	hvm := hvm.NewHVM()
	
	// Initialize scalability solutions
	shardingManager := scalability.NewShardingManager(4) // 4 shards
	sidechainManager := scalability.NewSidechainManager(nil) // Mainchain interface to be implemented
	channelManager := scalability.NewStateChannelManager(nil)
	
	// Initialize DeFi protocols
	dex := defi.NewDEX("Hashburst DEX")
	lendingProtocol := defi.NewLendingProtocol("Hashburst Lending")
	stakingProtocol := defi.NewStakingProtocol("Hashburst Staking")
	
	return &HashburstCore{
		HVM:              hvm,
		ShardingManager:  shardingManager,
		SidechainManager: sidechainManager,
		ChannelManager:   channelManager,
		DEX:              dex,
		LendingProtocol:  lendingProtocol,
		StakingProtocol:  stakingProtocol,
		APIPort:          "8002",
		EnableCLI:        true,
		EnableAPI:        true,
	}
}

func main() {
	fmt.Println("🚀 Hashburst Blockchain Core Starting...")
	fmt.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
	
	core := NewHashburstCore()
	
	// Initialize demo data
	core.initializeDemoData()
	
	// Parse command line arguments
	args := os.Args[1:]
	
	if len(args) > 0 {
		switch args[0] {
		case "cli":
			core.runCLI()
		case "api":
			core.runAPI()
		case "both":
			go core.runAPI()
			core.runCLI()
		default:
			core.showHelp()
		}
	} else {
		// Default: run both CLI and API
		go core.runAPI()
		core.runCLI()
	}
}

// initializeDemoData sets up demo data for testing
func (hc *HashburstCore) initializeDemoData() {
	fmt.Println("🔧 Initializing demo data...")
	
	// Deploy demo HBT-20 token
	contract, err := hc.HVM.DeployContract("0xCreator", "demo_bytecode", "demo_abi", "HBT-20")
	if err == nil {
		fmt.Printf("   ✅ HBT-20 Token deployed at: %s\n", contract.Address)
		
		// Mint some tokens
		_, err = hc.HVM.CallContract(contract.Address, "mint", "0xUser1", big.NewInt(1000000))
		if err == nil {
			fmt.Println("   ✅ Minted 1,000,000 tokens to 0xUser1")
		}
	}
	
	// Deploy demo HBT-721 NFT
	nftContract, err := hc.HVM.DeployContract("0xCreator", "nft_bytecode", "nft_abi", "HBT-721")
	if err == nil {
		fmt.Printf("   ✅ HBT-721 NFT deployed at: %s\n", nftContract.Address)
		
		// Mint demo NFT
		_, err = hc.HVM.CallContract(nftContract.Address, "mint", "0xUser1", "https://hashburst.io/nft/1")
		if err == nil {
			fmt.Println("   ✅ Minted NFT #1 to 0xUser1")
		}
	}
	
	// Create demo DEX pool
	pool, err := hc.DEX.CreateLiquidityPool("HBT", "USDC", big.NewInt(100000), big.NewInt(100000), "0xCreator")
	if err == nil {
		fmt.Printf("   ✅ DEX Pool created: %s\n", pool.ID)
	}
	
	// Create demo lending market
	market, err := hc.LendingProtocol.CreateMarket("HBT", big.NewInt(7500))
	if err == nil {
		fmt.Printf("   ✅ Lending market created for: %s\n", market.Token)
	}
	
	// Register demo validator
	err = hc.StakingProtocol.RegisterValidator("0xValidator1", "Hashburst Validator 1", big.NewInt(10000), big.NewInt(500))
	if err == nil {
		fmt.Println("   ✅ Demo validator registered")
	}
	
	// Create demo sidechain
	params := scalability.ChainParameters{
		BlockTime:      10 * time.Second,
		MaxBlockSize:   1024 * 1024, // 1MB
		MinValidators:  3,
		CheckpointFreq: 100,
		BridgeFee:      big.NewInt(100),
		ConsensusType:  "PoS",
	}
	
	sidechain, err := hc.SidechainManager.CreateSidechain("defi-sidechain", "DeFi Sidechain", "High-throughput sidechain for DeFi operations", params)
	if err == nil {
		fmt.Printf("   ✅ Sidechain created: %s\n", sidechain.Name)
	}
	
	fmt.Println("🎉 Demo data initialization complete!")
	fmt.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
}

// runCLI starts the CLI interface
func (hc *HashburstCore) runCLI() {
	fmt.Println("💻 CLI Mode Active - Type 'help' for commands")
	fmt.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
	
	for {
		fmt.Print("hashburst> ")
		var input string
		fmt.Scanln(&input)
		
		switch input {
		case "help":
			hc.showCLIHelp()
		case "status":
			hc.showStatus()
		case "contracts":
			hc.listContracts()
		case "dex":
			hc.showDEXStats()
		case "lending":
			hc.showLendingStats()
		case "staking":
			hc.showStakingStats()
		case "shards":
			hc.showShardStats()
		case "sidechains":
			hc.showSidechainStats()
		case "channels":
			hc.showChannelStats()
		case "mint":
			hc.mintTokensCLI()
		case "swap":
			hc.swapTokensCLI()
		case "exit":
			fmt.Println("Goodbye! 👋")
			os.Exit(0)
		default:
			fmt.Printf("Unknown command: %s. Type 'help' for available commands.\n", input)
		}
	}
}

// runAPI starts the API server
func (hc *HashburstCore) runAPI() {
	fmt.Printf("🌐 API Server starting on port %s\n", hc.APIPort)
	
	// REST API endpoints
	http.HandleFunc("/api/status", hc.handleStatus)
	http.HandleFunc("/api/contracts", hc.handleContracts)
	http.HandleFunc("/api/contracts/deploy", hc.handleDeployContract)
	http.HandleFunc("/api/contracts/call", hc.handleCallContract)
	
	// DeFi endpoints
	http.HandleFunc("/api/dex/pools", hc.handleDEXPools)
	http.HandleFunc("/api/dex/swap", hc.handleDEXSwap)
	http.HandleFunc("/api/lending/markets", hc.handleLendingMarkets)
	http.HandleFunc("/api/lending/supply", hc.handleLendingSupply)
	http.HandleFunc("/api/staking/validators", hc.handleStakingValidators)
	http.HandleFunc("/api/staking/delegate", hc.handleStakingDelegate)
	
	// Scalability endpoints
	http.HandleFunc("/api/shards", hc.handleShards)
	http.HandleFunc("/api/sidechains", hc.handleSidechains)
	http.HandleFunc("/api/channels", hc.handleChannels)
	
	// WebSocket endpoint for real-time updates
	http.HandleFunc("/ws", hc.handleWebSocket)
	
	// Serve static files if needed
	http.Handle("/", http.FileServer(http.Dir("./web/")))
	
	log.Printf("API Server listening on :%s", hc.APIPort)
	log.Fatal(http.ListenAndServe(":"+hc.APIPort, nil))
}

// CLI Helper functions
func (hc *HashburstCore) showHelp() {
	fmt.Println("Hashburst Blockchain Core")
	fmt.Println("Usage: hashburst-core [mode]")
	fmt.Println("")
	fmt.Println("Modes:")
	fmt.Println("  cli    - Run in CLI mode only")
	fmt.Println("  api    - Run API server only")
	fmt.Println("  both   - Run both CLI and API (default)")
	fmt.Println("")
	fmt.Println("Examples:")
	fmt.Println("  ./hashburst-core cli")
	fmt.Println("  ./hashburst-core api")
	fmt.Println("  ./hashburst-core both")
}

func (hc *HashburstCore) showCLIHelp() {
	fmt.Println("Available Commands:")
	fmt.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
	fmt.Println("  help       - Show this help message")
	fmt.Println("  status     - Show blockchain status")
	fmt.Println("  contracts  - List deployed contracts")
	fmt.Println("  dex        - Show DEX statistics")
	fmt.Println("  lending    - Show lending protocol stats")
	fmt.Println("  staking    - Show staking protocol stats")
	fmt.Println("  shards     - Show sharding statistics")
	fmt.Println("  sidechains - Show sidechain statistics")
	fmt.Println("  channels   - Show state channel statistics")
	fmt.Println("  mint       - Mint tokens (interactive)")
	fmt.Println("  swap       - Swap tokens (interactive)")
	fmt.Println("  exit       - Exit the program")
	fmt.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
}

func (hc *HashburstCore) showStatus() {
	fmt.Println("📊 Hashburst Blockchain Status")
	fmt.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
	fmt.Printf("🔧 HVM Contracts: %d\n", len(hc.HVM.ListContracts()))
	
	shardStats := hc.ShardingManager.GetShardStats()
	fmt.Printf("🧩 Shards: %v\n", shardStats["total_shards"])
	fmt.Printf("🔗 Cross-shard transactions: %v\n", shardStats["cross_shard_tx_count"])
	
	sidechainStats := hc.SidechainManager.GetSidechainStats()
	fmt.Printf("⛓️  Sidechains: %v\n", sidechainStats["total_sidechains"])
	
	channelStats := hc.ChannelManager.GetChannelStats()
	fmt.Printf("📡 State Channels: %v\n", channelStats["total_channels"])
	
	dexStats := hc.DEX.GetDEXStats()
	fmt.Printf("💱 DEX Pools: %v\n", dexStats["liquidity_pools"])
	fmt.Printf("📈 Total Trades: %v\n", dexStats["total_trades"])
	
	lendingStats := hc.LendingProtocol.GetProtocolStats()
	fmt.Printf("🏦 Lending Markets: %v\n", lendingStats["total_markets"])
	fmt.Printf("👥 Active Users: %v\n", lendingStats["active_users"])
	
	stakingStats := hc.StakingProtocol.GetProtocolStats()
	fmt.Printf("🥩 Validators: %v\n", stakingStats["total_validators"])
	fmt.Printf("💰 Total Staked: %v\n", stakingStats["total_staked"])
	
	fmt.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
}

func (hc *HashburstCore) listContracts() {
	contracts := hc.HVM.ListContracts()
	fmt.Println("📄 Deployed Smart Contracts")
	fmt.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
	
	if len(contracts) == 0 {
		fmt.Println("No contracts deployed yet.")
		return
	}
	
	for address, contract := range contracts {
		fmt.Printf("📄 %s\n", address)
		fmt.Printf("   Type: %s\n", contract.TokenType)
		fmt.Printf("   Creator: %s\n", contract.Creator)
		fmt.Printf("   Created: %s\n", contract.CreatedAt.Format(time.RFC3339))
		fmt.Println()
	}
}

func (hc *HashburstCore) showDEXStats() {
	stats := hc.DEX.GetDEXStats()
	fmt.Println("💱 DEX Statistics")
	fmt.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
	
	data, _ := json.MarshalIndent(stats, "", "  ")
	fmt.Println(string(data))
}

func (hc *HashburstCore) showLendingStats() {
	stats := hc.LendingProtocol.GetProtocolStats()
	fmt.Println("🏦 Lending Protocol Statistics")
	fmt.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
	
	data, _ := json.MarshalIndent(stats, "", "  ")
	fmt.Println(string(data))
}

func (hc *HashburstCore) showStakingStats() {
	stats := hc.StakingProtocol.GetProtocolStats()
	fmt.Println("🥩 Staking Protocol Statistics")
	fmt.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
	
	data, _ := json.MarshalIndent(stats, "", "  ")
	fmt.Println(string(data))
}

func (hc *HashburstCore) showShardStats() {
	stats := hc.ShardingManager.GetShardStats()
	fmt.Println("🧩 Sharding Statistics")
	fmt.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
	
	data, _ := json.MarshalIndent(stats, "", "  ")
	fmt.Println(string(data))
}

func (hc *HashburstCore) showSidechainStats() {
	stats := hc.SidechainManager.GetSidechainStats()
	fmt.Println("⛓️ Sidechain Statistics")
	fmt.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
	
	data, _ := json.MarshalIndent(stats, "", "  ")
	fmt.Println(string(data))
}

func (hc *HashburstCore) showChannelStats() {
	stats := hc.ChannelManager.GetChannelStats()
	fmt.Println("📡 State Channel Statistics")
	fmt.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
	
	data, _ := json.MarshalIndent(stats, "", "  ")
	fmt.Println(string(data))
}

func (hc *HashburstCore) mintTokensCLI() {
	fmt.Println("🪙 Token Minting")
	fmt.Print("Enter contract address: ")
	var contractAddr string
	fmt.Scanln(&contractAddr)
	
	fmt.Print("Enter recipient address: ")
	var recipient string
	fmt.Scanln(&recipient)
	
	fmt.Print("Enter amount: ")
	var amountStr string
	fmt.Scanln(&amountStr)
	
	amount, err := strconv.ParseInt(amountStr, 10, 64)
	if err != nil {
		fmt.Printf("Invalid amount: %v\n", err)
		return
	}
	
	result, err := hc.HVM.CallContract(contractAddr, "mint", recipient, big.NewInt(amount))
	if err != nil {
		fmt.Printf("Error minting tokens: %v\n", err)
		return
	}
	
	fmt.Printf("✅ %v\n", result)
}

func (hc *HashburstCore) swapTokensCLI() {
	fmt.Println("🔄 Token Swap")
	fmt.Print("Enter pool ID (e.g., HBT-USDC): ")
	var poolID string
	fmt.Scanln(&poolID)
	
	fmt.Print("Enter your address: ")
	var userAddr string
	fmt.Scanln(&userAddr)
	
	fmt.Print("Enter token to swap (HBT/USDC): ")
	var tokenIn string
	fmt.Scanln(&tokenIn)
	
	fmt.Print("Enter amount: ")
	var amountStr string
	fmt.Scanln(&amountStr)
	
	amount, err := strconv.ParseInt(amountStr, 10, 64)
	if err != nil {
		fmt.Printf("Invalid amount: %v\n", err)
		return
	}
	
	result, err := hc.DEX.SwapExactTokensForTokens(poolID, userAddr, tokenIn, big.NewInt(amount), big.NewInt(1))
	if err != nil {
		fmt.Printf("Error swapping tokens: %v\n", err)
		return
	}
	
	fmt.Printf("✅ Received %s tokens\n", result.String())
}

// API Handler functions

func (hc *HashburstCore) handleStatus(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	
	status := map[string]interface{}{
		"hvm_contracts":     len(hc.HVM.ListContracts()),
		"shard_stats":       hc.ShardingManager.GetShardStats(),
		"sidechain_stats":   hc.SidechainManager.GetSidechainStats(),
		"channel_stats":     hc.ChannelManager.GetChannelStats(),
		"dex_stats":         hc.DEX.GetDEXStats(),
		"lending_stats":     hc.LendingProtocol.GetProtocolStats(),
		"staking_stats":     hc.StakingProtocol.GetProtocolStats(),
		"timestamp":         time.Now(),
	}
	
	response := APIResponse{Success: true, Data: status}
	json.NewEncoder(w).Encode(response)
}

func (hc *HashburstCore) handleContracts(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	
	contracts := hc.HVM.ListContracts()
	response := APIResponse{Success: true, Data: contracts}
	json.NewEncoder(w).Encode(response)
}

func (hc *HashburstCore) handleDeployContract(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	
	w.Header().Set("Content-Type", "application/json")
	
	var req struct {
		Creator   string `json:"creator"`
		Bytecode  string `json:"bytecode"`
		ABI       string `json:"abi"`
		TokenType string `json:"token_type"`
	}
	
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response := APIResponse{Success: false, Error: err.Error()}
		json.NewEncoder(w).Encode(response)
		return
	}
	
	contract, err := hc.HVM.DeployContract(req.Creator, req.Bytecode, req.ABI, req.TokenType)
	if err != nil {
		response := APIResponse{Success: false, Error: err.Error()}
		json.NewEncoder(w).Encode(response)
		return
	}
	
	response := APIResponse{Success: true, Data: contract}
	json.NewEncoder(w).Encode(response)
}

func (hc *HashburstCore) handleCallContract(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	
	w.Header().Set("Content-Type", "application/json")
	
	var req struct {
		Address string        `json:"address"`
		Method  string        `json:"method"`
		Args    []interface{} `json:"args"`
	}
	
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response := APIResponse{Success: false, Error: err.Error()}
		json.NewEncoder(w).Encode(response)
		return
	}
	
	result, err := hc.HVM.CallContract(req.Address, req.Method, req.Args...)
	if err != nil {
		response := APIResponse{Success: false, Error: err.Error()}
		json.NewEncoder(w).Encode(response)
		return
	}
	
	response := APIResponse{Success: true, Data: result}
	json.NewEncoder(w).Encode(response)
}

func (hc *HashburstCore) handleDEXPools(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	
	stats := hc.DEX.GetDEXStats()
	response := APIResponse{Success: true, Data: stats}
	json.NewEncoder(w).Encode(response)
}

func (hc *HashburstCore) handleDEXSwap(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	
	w.Header().Set("Content-Type", "application/json")
	
	var req struct {
		PoolID       string `json:"pool_id"`
		UserAddr     string `json:"user_address"`
		TokenIn      string `json:"token_in"`
		AmountIn     string `json:"amount_in"`
		MinAmountOut string `json:"min_amount_out"`
	}
	
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response := APIResponse{Success: false, Error: err.Error()}
		json.NewEncoder(w).Encode(response)
		return
	}
	
	amountIn, ok := new(big.Int).SetString(req.AmountIn, 10)
	if !ok {
		response := APIResponse{Success: false, Error: "Invalid amount_in"}
		json.NewEncoder(w).Encode(response)
		return
	}
	
	minAmountOut, ok := new(big.Int).SetString(req.MinAmountOut, 10)
	if !ok {
		response := APIResponse{Success: false, Error: "Invalid min_amount_out"}
		json.NewEncoder(w).Encode(response)
		return
	}
	
	result, err := hc.DEX.SwapExactTokensForTokens(req.PoolID, req.UserAddr, req.TokenIn, amountIn, minAmountOut)
	if err != nil {
		response := APIResponse{Success: false, Error: err.Error()}
		json.NewEncoder(w).Encode(response)
		return
	}
	
	response := APIResponse{Success: true, Data: map[string]string{"amount_out": result.String()}}
	json.NewEncoder(w).Encode(response)
}

func (hc *HashburstCore) handleLendingMarkets(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	
	stats := hc.LendingProtocol.GetProtocolStats()
	response := APIResponse{Success: true, Data: stats}
	json.NewEncoder(w).Encode(response)
}

func (hc *HashburstCore) handleLendingSupply(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	
	w.Header().Set("Content-Type", "application/json")
	
	var req struct {
		UserAddr string `json:"user_address"`
		Token    string `json:"token"`
		Amount   string `json:"amount"`
	}
	
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response := APIResponse{Success: false, Error: err.Error()}
		json.NewEncoder(w).Encode(response)
		return
	}
	
	amount, ok := new(big.Int).SetString(req.Amount, 10)
	if !ok {
		response := APIResponse{Success: false, Error: "Invalid amount"}
		json.NewEncoder(w).Encode(response)
		return
	}
	
	err := hc.LendingProtocol.Supply(req.UserAddr, req.Token, amount)
	if err != nil {
		response := APIResponse{Success: false, Error: err.Error()}
		json.NewEncoder(w).Encode(response)
		return
	}
	
	response := APIResponse{Success: true, Data: "Supply successful"}
	json.NewEncoder(w).Encode(response)
}

func (hc *HashburstCore) handleStakingValidators(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	
	stats := hc.StakingProtocol.GetProtocolStats()
	response := APIResponse{Success: true, Data: stats}
	json.NewEncoder(w).Encode(response)
}

func (hc *HashburstCore) handleStakingDelegate(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	
	w.Header().Set("Content-Type", "application/json")
	
	var req struct {
		DelegatorAddr string `json:"delegator_address"`
		ValidatorAddr string `json:"validator_address"`
		Amount        string `json:"amount"`
	}
	
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response := APIResponse{Success: false, Error: err.Error()}
		json.NewEncoder(w).Encode(response)
		return
	}
	
	amount, ok := new(big.Int).SetString(req.Amount, 10)
	if !ok {
		response := APIResponse{Success: false, Error: "Invalid amount"}
		json.NewEncoder(w).Encode(response)
		return
	}
	
	err := hc.StakingProtocol.DelegateTokens(req.DelegatorAddr, req.ValidatorAddr, amount)
	if err != nil {
		response := APIResponse{Success: false, Error: err.Error()}
		json.NewEncoder(w).Encode(response)
		return
	}
	
	response := APIResponse{Success: true, Data: "Delegation successful"}
	json.NewEncoder(w).Encode(response)
}

func (hc *HashburstCore) handleShards(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	
	stats := hc.ShardingManager.GetShardStats()
	response := APIResponse{Success: true, Data: stats}
	json.NewEncoder(w).Encode(response)
}

func (hc *HashburstCore) handleSidechains(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	
	stats := hc.SidechainManager.GetSidechainStats()
	response := APIResponse{Success: true, Data: stats}
	json.NewEncoder(w).Encode(response)
}

func (hc *HashburstCore) handleChannels(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	
	stats := hc.ChannelManager.GetChannelStats()
	response := APIResponse{Success: true, Data: stats}
	json.NewEncoder(w).Encode(response)
}

func (hc *HashburstCore) handleWebSocket(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Print("upgrade failed: ", err)
		return
	}
	defer conn.Close()
	
	// Send real-time updates
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	
	go func() {
		ticker := time.NewTicker(5 * time.Second)
		defer ticker.Stop()
		
		for {
			select {
			case <-ticker.C:
				status := map[string]interface{}{
					"timestamp":       time.Now(),
					"hvm_contracts":   len(hc.HVM.ListContracts()),
					"shard_stats":     hc.ShardingManager.GetShardStats(),
					"dex_stats":       hc.DEX.GetDEXStats(),
					"lending_stats":   hc.LendingProtocol.GetProtocolStats(),
					"staking_stats":   hc.StakingProtocol.GetProtocolStats(),
				}
				
				if err := conn.WriteJSON(status); err != nil {
					log.Println("write:", err)
					return
				}
			case <-ctx.Done():
				return
			}
		}
	}()
	
	// Handle incoming messages
	for {
		var cmd CLICommand
		err := conn.ReadJSON(&cmd)
		if err != nil {
			log.Println("read:", err)
			break
		}
		
		// Process WebSocket commands here
		response := map[string]interface{}{
			"command": cmd.Command,
			"result":  "Command processed",
		}
		
		if err := conn.WriteJSON(response); err != nil {
			log.Println("write:", err)
			break
		}
	}
}