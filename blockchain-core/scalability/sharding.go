package scalability

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"math/big"
	"sync"
	"time"
)

// Shard represents a single shard in the blockchain
type Shard struct {
	ID          int                    `json:"id"`
	Validators  []string               `json:"validators"`
	Blocks      []*ShardBlock          `json:"blocks"`
	State       map[string]interface{} `json:"state"`
	LastHash    string                 `json:"last_hash"`
	mutex       sync.RWMutex
}

// ShardBlock represents a block within a shard
type ShardBlock struct {
	Index         int         `json:"index"`
	Timestamp     time.Time   `json:"timestamp"`
	Transactions  []Transaction `json:"transactions"`
	PrevHash      string      `json:"prev_hash"`
	Hash          string      `json:"hash"`
	ShardID       int         `json:"shard_id"`
	CrossShardTxs []CrossShardTx `json:"cross_shard_txs"`
}

// CrossShardTx represents a cross-shard transaction
type CrossShardTx struct {
	ID          string    `json:"id"`
	FromShard   int       `json:"from_shard"`
	ToShard     int       `json:"to_shard"`
	Amount      *big.Int  `json:"amount"`
	Status      string    `json:"status"` // pending, committed, failed
	Timestamp   time.Time `json:"timestamp"`
}

// Transaction represents a transaction within a shard
type Transaction struct {
	ID        string    `json:"id"`
	From      string    `json:"from"`
	To        string    `json:"to"`
	Amount    *big.Int  `json:"amount"`
	Fee       *big.Int  `json:"fee"`
	Timestamp time.Time `json:"timestamp"`
	ShardID   int       `json:"shard_id"`
}

// ShardingManager manages multiple shards
type ShardingManager struct {
	Shards           map[int]*Shard    `json:"shards"`
	ShardCount       int               `json:"shard_count"`
	CrossShardTxPool []CrossShardTx    `json:"cross_shard_tx_pool"`
	mutex            sync.RWMutex
}

// NewShardingManager creates a new sharding manager
func NewShardingManager(shardCount int) *ShardingManager {
	manager := &ShardingManager{
		Shards:           make(map[int]*Shard),
		ShardCount:       shardCount,
		CrossShardTxPool: make([]CrossShardTx, 0),
	}
	
	// Initialize shards
	for i := 0; i < shardCount; i++ {
		manager.Shards[i] = &Shard{
			ID:         i,
			Validators: make([]string, 0),
			Blocks:     make([]*ShardBlock, 0),
			State:      make(map[string]interface{}),
			LastHash:   "0x0000000000000000",
		}
	}
	
	return manager
}

// GetShardForAddress determines which shard an address belongs to
func (sm *ShardingManager) GetShardForAddress(address string) int {
	hash := sha256.Sum256([]byte(address))
	hashInt := new(big.Int).SetBytes(hash[:])
	shardID := new(big.Int).Mod(hashInt, big.NewInt(int64(sm.ShardCount)))
	return int(shardID.Int64())
}

// AddTransaction adds a transaction to the appropriate shard
func (sm *ShardingManager) AddTransaction(tx Transaction) error {
	fromShard := sm.GetShardForAddress(tx.From)
	toShard := sm.GetShardForAddress(tx.To)
	
	// Same shard transaction
	if fromShard == toShard {
		tx.ShardID = fromShard
		return sm.addTransactionToShard(fromShard, tx)
	}
	
	// Cross-shard transaction
	return sm.addCrossShardTransaction(tx, fromShard, toShard)
}

// addTransactionToShard adds a transaction to a specific shard
func (sm *ShardingManager) addTransactionToShard(shardID int, tx Transaction) error {
	sm.mutex.Lock()
	defer sm.mutex.Unlock()
	
	shard, exists := sm.Shards[shardID]
	if !exists {
		return errors.New("shard not found")
	}
	
	shard.mutex.Lock()
	defer shard.mutex.Unlock()
	
	// Add to pending transactions (simplified - would normally go to mempool)
	// For now, we'll create a new block immediately
	block := &ShardBlock{
		Index:        len(shard.Blocks),
		Timestamp:    time.Now(),
		Transactions: []Transaction{tx},
		PrevHash:     shard.LastHash,
		ShardID:      shardID,
	}
	
	block.Hash = sm.calculateBlockHash(block)
	shard.Blocks = append(shard.Blocks, block)
	shard.LastHash = block.Hash
	
	return nil
}

// addCrossShardTransaction handles cross-shard transactions
func (sm *ShardingManager) addCrossShardTransaction(tx Transaction, fromShard, toShard int) error {
	sm.mutex.Lock()
	defer sm.mutex.Unlock()
	
	crossTx := CrossShardTx{
		ID:        generateTxID(),
		FromShard: fromShard,
		ToShard:   toShard,
		Amount:    tx.Amount,
		Status:    "pending",
		Timestamp: time.Now(),
	}
	
	sm.CrossShardTxPool = append(sm.CrossShardTxPool, crossTx)
	
	// Process cross-shard transaction (simplified)
	go sm.processCrossShardTransaction(crossTx, tx)
	
	return nil
}

// processCrossShardTransaction processes a cross-shard transaction
func (sm *ShardingManager) processCrossShardTransaction(crossTx CrossShardTx, originalTx Transaction) {
	// Step 1: Lock funds in source shard
	err := sm.lockFundsInShard(crossTx.FromShard, originalTx.From, crossTx.Amount)
	if err != nil {
		sm.updateCrossShardTxStatus(crossTx.ID, "failed")
		return
	}
	
	// Step 2: Create transaction in destination shard
	destTx := Transaction{
		ID:        generateTxID(),
		From:      "cross_shard_" + crossTx.ID,
		To:        originalTx.To,
		Amount:    crossTx.Amount,
		Fee:       originalTx.Fee,
		Timestamp: time.Now(),
		ShardID:   crossTx.ToShard,
	}
	
	err = sm.addTransactionToShard(crossTx.ToShard, destTx)
	if err != nil {
		sm.unlockFundsInShard(crossTx.FromShard, originalTx.From, crossTx.Amount)
		sm.updateCrossShardTxStatus(crossTx.ID, "failed")
		return
	}
	
	// Step 3: Complete the transaction
	sm.updateCrossShardTxStatus(crossTx.ID, "committed")
}

// lockFundsInShard locks funds in the source shard
func (sm *ShardingManager) lockFundsInShard(shardID int, address string, amount *big.Int) error {
	shard := sm.Shards[shardID]
	shard.mutex.Lock()
	defer shard.mutex.Unlock()
	
	// Simplified fund locking - in reality, would check balance and create lock
	lockedFunds, exists := shard.State["locked_funds"].(map[string]*big.Int)
	if !exists {
		lockedFunds = make(map[string]*big.Int)
		shard.State["locked_funds"] = lockedFunds
	}
	
	if lockedFunds[address] == nil {
		lockedFunds[address] = big.NewInt(0)
	}
	lockedFunds[address].Add(lockedFunds[address], amount)
	
	return nil
}

// unlockFundsInShard unlocks funds in case of transaction failure
func (sm *ShardingManager) unlockFundsInShard(shardID int, address string, amount *big.Int) error {
	shard := sm.Shards[shardID]
	shard.mutex.Lock()
	defer shard.mutex.Unlock()
	
	lockedFunds, exists := shard.State["locked_funds"].(map[string]*big.Int)
	if !exists {
		return errors.New("no locked funds found")
	}
	
	if lockedFunds[address] != nil {
		lockedFunds[address].Sub(lockedFunds[address], amount)
	}
	
	return nil
}

// updateCrossShardTxStatus updates the status of a cross-shard transaction
func (sm *ShardingManager) updateCrossShardTxStatus(txID, status string) {
	sm.mutex.Lock()
	defer sm.mutex.Unlock()
	
	for i, tx := range sm.CrossShardTxPool {
		if tx.ID == txID {
			sm.CrossShardTxPool[i].Status = status
			break
		}
	}
}

// GetShardInfo returns information about a specific shard
func (sm *ShardingManager) GetShardInfo(shardID int) (*Shard, error) {
	sm.mutex.RLock()
	defer sm.mutex.RUnlock()
	
	shard, exists := sm.Shards[shardID]
	if !exists {
		return nil, errors.New("shard not found")
	}
	
	return shard, nil
}

// GetShardStats returns statistics for all shards
func (sm *ShardingManager) GetShardStats() map[string]interface{} {
	sm.mutex.RLock()
	defer sm.mutex.RUnlock()
	
	stats := make(map[string]interface{})
	
	for id, shard := range sm.Shards {
		shard.mutex.RLock()
		shardStats := map[string]interface{}{
			"block_count":      len(shard.Blocks),
			"validator_count":  len(shard.Validators),
			"last_hash":       shard.LastHash,
		}
		shard.mutex.RUnlock()
		
		stats[fmt.Sprintf("shard_%d", id)] = shardStats
	}
	
	stats["cross_shard_tx_count"] = len(sm.CrossShardTxPool)
	stats["total_shards"] = sm.ShardCount
	
	return stats
}

// calculateBlockHash calculates the hash of a block
func (sm *ShardingManager) calculateBlockHash(block *ShardBlock) string {
	data := fmt.Sprintf("%d%s%s%d", 
		block.Index, 
		block.Timestamp.String(), 
		block.PrevHash, 
		block.ShardID)
	
	for _, tx := range block.Transactions {
		data += tx.ID + tx.From + tx.To + tx.Amount.String()
	}
	
	hash := sha256.Sum256([]byte(data))
	return hex.EncodeToString(hash[:])
}

// generateTxID generates a unique transaction ID
func generateTxID() string {
	timestamp := time.Now().UnixNano()
	hash := sha256.Sum256([]byte(fmt.Sprintf("%d", timestamp)))
	return hex.EncodeToString(hash[:8])
}

// ValidateShardBlock validates a block within a shard
func (sm *ShardingManager) ValidateShardBlock(block *ShardBlock) error {
	shard := sm.Shards[block.ShardID]
	shard.mutex.RLock()
	defer shard.mutex.RUnlock()
	
	// Validate previous hash
	if len(shard.Blocks) > 0 {
		lastBlock := shard.Blocks[len(shard.Blocks)-1]
		if block.PrevHash != lastBlock.Hash {
			return errors.New("invalid previous hash")
		}
	}
	
	// Validate block hash
	expectedHash := sm.calculateBlockHash(block)
	if block.Hash != expectedHash {
		return errors.New("invalid block hash")
	}
	
	// Validate transactions
	for _, tx := range block.Transactions {
		if err := sm.validateTransaction(tx); err != nil {
			return fmt.Errorf("invalid transaction %s: %v", tx.ID, err)
		}
	}
	
	return nil
}

// validateTransaction validates a single transaction
func (sm *ShardingManager) validateTransaction(tx Transaction) error {
	// Basic validation
	if tx.From == "" || tx.To == "" {
		return errors.New("invalid addresses")
	}
	
	if tx.Amount == nil || tx.Amount.Cmp(big.NewInt(0)) <= 0 {
		return errors.New("invalid amount")
	}
	
	// Check if transaction belongs to correct shard
	expectedShard := sm.GetShardForAddress(tx.From)
	if tx.ShardID != expectedShard {
		return errors.New("transaction in wrong shard")
	}
	
	return nil
}