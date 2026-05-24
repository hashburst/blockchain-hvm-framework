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

// StateChannel represents a state channel between parties
type StateChannel struct {
	ID                string                 `json:"id"`
	Participants      []string               `json:"participants"`
	InitialBalances   map[string]*big.Int    `json:"initial_balances"`
	CurrentBalances   map[string]*big.Int    `json:"current_balances"`
	States            []*ChannelState        `json:"states"`
	Status            string                 `json:"status"` // open, closed, disputed
	Timeout           time.Time              `json:"timeout"`
	DisputeTimeout    time.Duration          `json:"dispute_timeout"`
	CreatedAt         time.Time              `json:"created_at"`
	ClosedAt          *time.Time             `json:"closed_at,omitempty"`
	OnChainTxHash     string                 `json:"on_chain_tx_hash"`
	mutex             sync.RWMutex
}

// ChannelState represents a state within a channel
type ChannelState struct {
	StateNumber   int                 `json:"state_number"`
	Balances      map[string]*big.Int `json:"balances"`
	Nonce         int64               `json:"nonce"`
	Timestamp     time.Time           `json:"timestamp"`
	Signatures    map[string]string   `json:"signatures"`
	Hash          string              `json:"hash"`
	Data          map[string]interface{} `json:"data,omitempty"`
}

// PaymentChannelTx represents a payment within a channel
type PaymentChannelTx struct {
	ID        string    `json:"id"`
	ChannelID string    `json:"channel_id"`
	From      string    `json:"from"`
	To        string    `json:"to"`
	Amount    *big.Int  `json:"amount"`
	Nonce     int64     `json:"nonce"`
	Timestamp time.Time `json:"timestamp"`
	Signature string    `json:"signature"`
}

// DisputeData represents dispute information
type DisputeData struct {
	ChannelID     string      `json:"channel_id"`
	Challenger    string      `json:"challenger"`
	DisputedState *ChannelState `json:"disputed_state"`
	Evidence      []string    `json:"evidence"`
	Timestamp     time.Time   `json:"timestamp"`
	Status        string      `json:"status"` // pending, resolved, timeout
}

// StateChannelManager manages multiple state channels
type StateChannelManager struct {
	Channels        map[string]*StateChannel   `json:"channels"`
	Disputes        map[string]*DisputeData    `json:"disputes"`
	PaymentQueue    []PaymentChannelTx         `json:"payment_queue"`
	DefaultTimeout  time.Duration              `json:"default_timeout"`
	DisputePeriod   time.Duration              `json:"dispute_period"`
	MainchainRef    MainchainInterface         `json:"-"`
	mutex           sync.RWMutex
}

// NewStateChannelManager creates a new state channel manager
func NewStateChannelManager(mainchain MainchainInterface) *StateChannelManager {
	return &StateChannelManager{
		Channels:       make(map[string]*StateChannel),
		Disputes:       make(map[string]*DisputeData),
		PaymentQueue:   make([]PaymentChannelTx, 0),
		DefaultTimeout: 24 * time.Hour,   // 24 hours default
		DisputePeriod:  2 * time.Hour,    // 2 hours dispute period
		MainchainRef:   mainchain,
	}
}

// OpenChannel opens a new state channel between participants
func (scm *StateChannelManager) OpenChannel(participants []string, initialBalances map[string]*big.Int, timeout time.Duration) (*StateChannel, error) {
	scm.mutex.Lock()
	defer scm.mutex.Unlock()
	
	if len(participants) < 2 {
		return nil, errors.New("channel requires at least 2 participants")
	}
	
	channelID := scm.generateChannelID(participants, time.Now())
	
	if timeout == 0 {
		timeout = scm.DefaultTimeout
	}
	
	channel := &StateChannel{
		ID:              channelID,
		Participants:    participants,
		InitialBalances: make(map[string]*big.Int),
		CurrentBalances: make(map[string]*big.Int),
		States:          make([]*ChannelState, 0),
		Status:          "open",
		Timeout:         time.Now().Add(timeout),
		DisputeTimeout:  scm.DisputePeriod,
		CreatedAt:       time.Now(),
	}
	
	// Copy initial balances
	for participant, balance := range initialBalances {
		channel.InitialBalances[participant] = new(big.Int).Set(balance)
		channel.CurrentBalances[participant] = new(big.Int).Set(balance)
	}
	
	// Create initial state
	initialState := &ChannelState{
		StateNumber: 0,
		Balances:    make(map[string]*big.Int),
		Nonce:       0,
		Timestamp:   time.Now(),
		Signatures:  make(map[string]string),
	}
	
	for participant, balance := range initialBalances {
		initialState.Balances[participant] = new(big.Int).Set(balance)
	}
	
	initialState.Hash = scm.calculateStateHash(initialState)
	channel.States = append(channel.States, initialState)
	
	scm.Channels[channelID] = channel
	
	return channel, nil
}

// SendPayment sends a payment through a state channel
func (scm *StateChannelManager) SendPayment(channelID, from, to string, amount *big.Int) error {
	scm.mutex.RLock()
	channel, exists := scm.Channels[channelID]
	scm.mutex.RUnlock()
	
	if !exists {
		return errors.New("channel not found")
	}
	
	channel.mutex.Lock()
	defer channel.mutex.Unlock()
	
	if channel.Status != "open" {
		return errors.New("channel is not open")
	}
	
	// Check if sender has sufficient balance
	if channel.CurrentBalances[from].Cmp(amount) < 0 {
		return errors.New("insufficient balance")
	}
	
	// Create new state
	newState := &ChannelState{
		StateNumber: len(channel.States),
		Balances:    make(map[string]*big.Int),
		Nonce:       time.Now().UnixNano(),
		Timestamp:   time.Now(),
		Signatures:  make(map[string]string),
	}
	
	// Copy current balances and apply payment
	for participant, balance := range channel.CurrentBalances {
		newState.Balances[participant] = new(big.Int).Set(balance)
	}
	
	newState.Balances[from].Sub(newState.Balances[from], amount)
	newState.Balances[to].Add(newState.Balances[to], amount)
	
	newState.Hash = scm.calculateStateHash(newState)
	
	// Update channel state
	channel.States = append(channel.States, newState)
	for participant, balance := range newState.Balances {
		channel.CurrentBalances[participant] = new(big.Int).Set(balance)
	}
	
	// Create payment transaction record
	payment := PaymentChannelTx{
		ID:        generatePaymentTxID(),
		ChannelID: channelID,
		From:      from,
		To:        to,
		Amount:    amount,
		Nonce:     newState.Nonce,
		Timestamp: time.Now(),
	}
	
	scm.mutex.Lock()
	scm.PaymentQueue = append(scm.PaymentQueue, payment)
	scm.mutex.Unlock()
	
	return nil
}

// CloseChannel closes a state channel cooperatively
func (scm *StateChannelManager) CloseChannel(channelID string, signatures map[string]string) error {
	scm.mutex.Lock()
	defer scm.mutex.Unlock()
	
	channel, exists := scm.Channels[channelID]
	if !exists {
		return errors.New("channel not found")
	}
	
	channel.mutex.Lock()
	defer channel.mutex.Unlock()
	
	if channel.Status != "open" {
		return errors.New("channel is not open")
	}
	
	// Validate signatures from all participants
	if len(signatures) != len(channel.Participants) {
		return errors.New("signatures required from all participants")
	}
	
	// In a real implementation, would verify cryptographic signatures
	for _, participant := range channel.Participants {
		if signatures[participant] == "" {
			return errors.New("missing signature from participant: " + participant)
		}
	}
	
	// Mark channel as closed
	channel.Status = "closed"
	now := time.Now()
	channel.ClosedAt = &now
	
	// Submit final state to main chain (simplified)
	if scm.MainchainRef != nil {
		// Would submit the final balances to the main chain
		fmt.Printf("Submitting final state to mainchain for channel %s\n", channelID)
	}
	
	return nil
}

// ForceCloseChannel initiates a force close with dispute period
func (scm *StateChannelManager) ForceCloseChannel(channelID string, challenger string, finalState *ChannelState) error {
	scm.mutex.Lock()
	defer scm.mutex.Unlock()
	
	channel, exists := scm.Channels[channelID]
	if !exists {
		return errors.New("channel not found")
	}
	
	channel.mutex.Lock()
	defer channel.mutex.Unlock()
	
	if channel.Status != "open" {
		return errors.New("channel is not open")
	}
	
	// Mark channel as disputed
	channel.Status = "disputed"
	
	// Create dispute
	dispute := &DisputeData{
		ChannelID:     channelID,
		Challenger:    challenger,
		DisputedState: finalState,
		Evidence:      make([]string, 0),
		Timestamp:     time.Now(),
		Status:        "pending",
	}
	
	scm.Disputes[channelID] = dispute
	
	// Start dispute timeout
	go scm.handleDisputeTimeout(channelID)
	
	return nil
}

// ChallengeState allows participants to challenge a disputed state
func (scm *StateChannelManager) ChallengeState(channelID, challenger string, challengeState *ChannelState, evidence []string) error {
	scm.mutex.Lock()
	defer scm.mutex.Unlock()
	
	dispute, exists := scm.Disputes[channelID]
	if !exists {
		return errors.New("no active dispute for channel")
	}
	
	if dispute.Status != "pending" {
		return errors.New("dispute is not pending")
	}
	
	// Compare state numbers (higher is more recent)
	if challengeState.StateNumber > dispute.DisputedState.StateNumber {
		dispute.DisputedState = challengeState
		dispute.Evidence = evidence
		dispute.Challenger = challenger
		fmt.Printf("Dispute updated with newer state %d\n", challengeState.StateNumber)
	}
	
	return nil
}

// handleDisputeTimeout handles the timeout for disputed channels
func (scm *StateChannelManager) handleDisputeTimeout(channelID string) {
	time.Sleep(scm.DisputePeriod)
	
	scm.mutex.Lock()
	defer scm.mutex.Unlock()
	
	dispute, exists := scm.Disputes[channelID]
	if !exists || dispute.Status != "pending" {
		return
	}
	
	// Timeout reached, finalize the dispute
	dispute.Status = "resolved"
	
	channel := scm.Channels[channelID]
	channel.mutex.Lock()
	channel.Status = "closed"
	now := time.Now()
	channel.ClosedAt = &now
	channel.mutex.Unlock()
	
	// Submit final state to main chain
	if scm.MainchainRef != nil {
		fmt.Printf("Submitting disputed final state to mainchain for channel %s\n", channelID)
	}
}

// Utility functions

func (scm *StateChannelManager) generateChannelID(participants []string, timestamp time.Time) string {
	data := fmt.Sprintf("%v%d", participants, timestamp.UnixNano())
	hash := sha256.Sum256([]byte(data))
	return hex.EncodeToString(hash[:16])
}

func (scm *StateChannelManager) calculateStateHash(state *ChannelState) string {
	data := fmt.Sprintf("%d%d%s", state.StateNumber, state.Nonce, state.Timestamp.String())
	
	for participant, balance := range state.Balances {
		data += participant + balance.String()
	}
	
	hash := sha256.Sum256([]byte(data))
	return hex.EncodeToString(hash[:])
}

func generatePaymentTxID() string {
	timestamp := time.Now().UnixNano()
	hash := sha256.Sum256([]byte(fmt.Sprintf("payment_%d", timestamp)))
	return hex.EncodeToString(hash[:8])
}

// GetChannel returns a channel by ID
func (scm *StateChannelManager) GetChannel(channelID string) (*StateChannel, error) {
	scm.mutex.RLock()
	defer scm.mutex.RUnlock()
	
	channel, exists := scm.Channels[channelID]
	if !exists {
		return nil, errors.New("channel not found")
	}
	
	return channel, nil
}

// GetChannelBalance returns the current balance of a participant in a channel
func (scm *StateChannelManager) GetChannelBalance(channelID, participant string) (*big.Int, error) {
	channel, err := scm.GetChannel(channelID)
	if err != nil {
		return nil, err
	}
	
	channel.mutex.RLock()
	defer channel.mutex.RUnlock()
	
	balance, exists := channel.CurrentBalances[participant]
	if !exists {
		return big.NewInt(0), nil
	}
	
	return new(big.Int).Set(balance), nil
}

// ListChannels returns all channels for a participant
func (scm *StateChannelManager) ListChannels(participant string) []*StateChannel {
	scm.mutex.RLock()
	defer scm.mutex.RUnlock()
	
	channels := make([]*StateChannel, 0)
	
	for _, channel := range scm.Channels {
		for _, p := range channel.Participants {
			if p == participant {
				channels = append(channels, channel)
				break
			}
		}
	}
	
	return channels
}

// GetChannelStats returns statistics about state channels
func (scm *StateChannelManager) GetChannelStats() map[string]interface{} {
	scm.mutex.RLock()
	defer scm.mutex.RUnlock()
	
	stats := make(map[string]interface{})
	
	openChannels := 0
	closedChannels := 0
	disputedChannels := 0
	
	for _, channel := range scm.Channels {
		switch channel.Status {
		case "open":
			openChannels++
		case "closed":
			closedChannels++
		case "disputed":
			disputedChannels++
		}
	}
	
	stats["total_channels"] = len(scm.Channels)
	stats["open_channels"] = openChannels
	stats["closed_channels"] = closedChannels
	stats["disputed_channels"] = disputedChannels
	stats["active_disputes"] = len(scm.Disputes)
	stats["payment_queue_size"] = len(scm.PaymentQueue)
	
	return stats
}

// CleanupExpiredChannels removes expired channels and resolves timeouts
func (scm *StateChannelManager) CleanupExpiredChannels() {
	scm.mutex.Lock()
	defer scm.mutex.Unlock()
	
	now := time.Now()
	
	for channelID, channel := range scm.Channels {
		if channel.Status == "open" && now.After(channel.Timeout) {
			channel.mutex.Lock()
			channel.Status = "closed"
			channel.ClosedAt = &now
			channel.mutex.Unlock()
			
			fmt.Printf("Channel %s automatically closed due to timeout\n", channelID)
		}
	}
}