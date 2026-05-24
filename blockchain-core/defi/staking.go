package defi

import (
	"errors"
	"fmt"
	"math/big"
	"sync"
	"time"
)

// StakingProtocol represents a DeFi staking protocol
type StakingProtocol struct {
	Name           string                    `json:"name"`
	Validators     map[string]*Validator     `json:"validators"`
	Delegators     map[string]*Delegator     `json:"delegators"`
	StakingPools   map[string]*StakingPool   `json:"staking_pools"`
	TotalStaked    *big.Int                  `json:"total_staked"`
	RewardRate     *big.Int                  `json:"reward_rate"`     // Annual reward rate in basis points
	SlashingRate   *big.Int                  `json:"slashing_rate"`   // Slashing penalty in basis points
	MinStake       *big.Int                  `json:"min_stake"`       // Minimum stake required
	UnbondingPeriod time.Duration            `json:"unbonding_period"` // Time to wait before unstaking
	mutex          sync.RWMutex
}

// Validator represents a network validator
type Validator struct {
	Address            string              `json:"address"`
	Name               string              `json:"name"`
	SelfStake          *big.Int            `json:"self_stake"`
	TotalDelegated     *big.Int            `json:"total_delegated"`
	Commission         *big.Int            `json:"commission"`      // Commission rate in basis points
	Status             string              `json:"status"`          // active, jailed, unbonding
	VotingPower        *big.Int            `json:"voting_power"`
	Delegators         map[string]*big.Int `json:"delegators"`      // delegator -> amount
	AccumulatedRewards *big.Int            `json:"accumulated_rewards"`
	SlashingHistory    []SlashingEvent     `json:"slashing_history"`
	JoinedAt           time.Time           `json:"joined_at"`
	LastRewardTime     time.Time           `json:"last_reward_time"`
	mutex              sync.RWMutex
}

// Delegator represents a user who delegates tokens to validators
type Delegator struct {
	Address            string                    `json:"address"`
	Delegations        map[string]*Delegation    `json:"delegations"`        // validator -> delegation
	UnbondingDelegations []UnbondingDelegation   `json:"unbonding_delegations"`
	AccumulatedRewards *big.Int                  `json:"accumulated_rewards"`
	LastRewardClaim    time.Time                 `json:"last_reward_claim"`
	mutex              sync.RWMutex
}

// Delegation represents a delegation to a validator
type Delegation struct {
	ValidatorAddress string    `json:"validator_address"`
	Amount           *big.Int  `json:"amount"`
	StartHeight      int       `json:"start_height"`
	StartTime        time.Time `json:"start_time"`
	LastRewardTime   time.Time `json:"last_reward_time"`
}

// UnbondingDelegation represents a delegation in the unbonding process
type UnbondingDelegation struct {
	ValidatorAddress string    `json:"validator_address"`
	Amount           *big.Int  `json:"amount"`
	CompletionTime   time.Time `json:"completion_time"`
	StartTime        time.Time `json:"start_time"`
}

// StakingPool represents a staking pool for a specific token or purpose
type StakingPool struct {
	ID                 string              `json:"id"`
	Name               string              `json:"name"`
	Token              string              `json:"token"`
	TotalStaked        *big.Int            `json:"total_staked"`
	RewardRate         *big.Int            `json:"reward_rate"`
	RewardToken        string              `json:"reward_token"`
	Stakers            map[string]*Stake   `json:"stakers"`
	LockupPeriod       time.Duration       `json:"lockup_period"`
	MinimumStake       *big.Int            `json:"minimum_stake"`
	Active             bool                `json:"active"`
	CreatedAt          time.Time           `json:"created_at"`
	LastRewardUpdate   time.Time           `json:"last_reward_update"`
	mutex              sync.RWMutex
}

// Stake represents an individual stake in a pool
type Stake struct {
	Amount         *big.Int  `json:"amount"`
	StartTime      time.Time `json:"start_time"`
	LastRewardTime time.Time `json:"last_reward_time"`
	PendingRewards *big.Int  `json:"pending_rewards"`
	LockupEnd      time.Time `json:"lockup_end"`
}

// SlashingEvent represents a slashing event
type SlashingEvent struct {
	Reason         string    `json:"reason"`
	Amount         *big.Int  `json:"amount"`
	Timestamp      time.Time `json:"timestamp"`
	AffectedHeight int       `json:"affected_height"`
}

// RewardDistribution represents reward distribution information
type RewardDistribution struct {
	Validator      string    `json:"validator"`
	TotalReward    *big.Int  `json:"total_reward"`
	Commission     *big.Int  `json:"commission"`
	DelegatorReward *big.Int `json:"delegator_reward"`
	Timestamp      time.Time `json:"timestamp"`
}

// NewStakingProtocol creates a new staking protocol
func NewStakingProtocol(name string) *StakingProtocol {
	return &StakingProtocol{
		Name:            name,
		Validators:      make(map[string]*Validator),
		Delegators:      make(map[string]*Delegator),
		StakingPools:    make(map[string]*StakingPool),
		TotalStaked:     big.NewInt(0),
		RewardRate:      big.NewInt(1000), // 10% annual
		SlashingRate:    big.NewInt(500),  // 5% slashing penalty
		MinStake:        big.NewInt(1000), // Minimum 1000 tokens
		UnbondingPeriod: 21 * 24 * time.Hour, // 21 days
	}
}

// RegisterValidator registers a new validator
func (sp *StakingProtocol) RegisterValidator(address, name string, selfStake *big.Int, commission *big.Int) error {
	sp.mutex.Lock()
	defer sp.mutex.Unlock()
	
	if _, exists := sp.Validators[address]; exists {
		return errors.New("validator already exists")
	}
	
	if selfStake.Cmp(sp.MinStake) < 0 {
		return errors.New("self stake below minimum requirement")
	}
	
	if commission.Cmp(big.NewInt(10000)) > 0 { // More than 100%
		return errors.New("commission rate cannot exceed 100%")
	}
	
	validator := &Validator{
		Address:            address,
		Name:               name,
		SelfStake:          new(big.Int).Set(selfStake),
		TotalDelegated:     big.NewInt(0),
		Commission:         new(big.Int).Set(commission),
		Status:             "active",
		VotingPower:        new(big.Int).Set(selfStake),
		Delegators:         make(map[string]*big.Int),
		AccumulatedRewards: big.NewInt(0),
		SlashingHistory:    make([]SlashingEvent, 0),
		JoinedAt:           time.Now(),
		LastRewardTime:     time.Now(),
	}
	
	sp.Validators[address] = validator
	sp.TotalStaked.Add(sp.TotalStaked, selfStake)
	
	return nil
}

// DelegateTokens allows a user to delegate tokens to a validator
func (sp *StakingProtocol) DelegateTokens(delegatorAddr, validatorAddr string, amount *big.Int) error {
	sp.mutex.RLock()
	validator, exists := sp.Validators[validatorAddr]
	sp.mutex.RUnlock()
	
	if !exists {
		return errors.New("validator not found")
	}
	
	if validator.Status != "active" {
		return errors.New("validator is not active")
	}
	
	// Get or create delegator
	delegator := sp.getOrCreateDelegator(delegatorAddr)
	
	// Update rewards before changing delegation
	sp.updateValidatorRewards(validatorAddr)
	sp.updateDelegatorRewards(delegatorAddr)
	
	delegator.mutex.Lock()
	validator.mutex.Lock()
	
	// Add delegation
	if delegator.Delegations[validatorAddr] == nil {
		delegator.Delegations[validatorAddr] = &Delegation{
			ValidatorAddress: validatorAddr,
			Amount:           big.NewInt(0),
			StartTime:        time.Now(),
			LastRewardTime:   time.Now(),
		}
	}
	
	delegator.Delegations[validatorAddr].Amount.Add(delegator.Delegations[validatorAddr].Amount, amount)
	
	// Update validator
	if validator.Delegators[delegatorAddr] == nil {
		validator.Delegators[delegatorAddr] = big.NewInt(0)
	}
	validator.Delegators[delegatorAddr].Add(validator.Delegators[delegatorAddr], amount)
	validator.TotalDelegated.Add(validator.TotalDelegated, amount)
	validator.VotingPower.Add(validator.VotingPower, amount)
	
	validator.mutex.Unlock()
	delegator.mutex.Unlock()
	
	sp.mutex.Lock()
	sp.TotalStaked.Add(sp.TotalStaked, amount)
	sp.mutex.Unlock()
	
	return nil
}

// UndelegateTokens starts the unbonding process for delegated tokens
func (sp *StakingProtocol) UndelegateTokens(delegatorAddr, validatorAddr string, amount *big.Int) error {
	sp.mutex.RLock()
	validator, exists := sp.Validators[validatorAddr]
	sp.mutex.RUnlock()
	
	if !exists {
		return errors.New("validator not found")
	}
	
	delegator := sp.getOrCreateDelegator(delegatorAddr)
	
	// Update rewards before changing delegation
	sp.updateValidatorRewards(validatorAddr)
	sp.updateDelegatorRewards(delegatorAddr)
	
	delegator.mutex.Lock()
	validator.mutex.Lock()
	defer delegator.mutex.Unlock()
	defer validator.mutex.Unlock()
	
	// Check if delegator has enough delegated
	delegation := delegator.Delegations[validatorAddr]
	if delegation == nil || delegation.Amount.Cmp(amount) < 0 {
		return errors.New("insufficient delegated amount")
	}
	
	// Create unbonding delegation
	unbondingDelegation := UnbondingDelegation{
		ValidatorAddress: validatorAddr,
		Amount:           new(big.Int).Set(amount),
		CompletionTime:   time.Now().Add(sp.UnbondingPeriod),
		StartTime:        time.Now(),
	}
	
	delegator.UnbondingDelegations = append(delegator.UnbondingDelegations, unbondingDelegation)
	
	// Reduce delegation
	delegation.Amount.Sub(delegation.Amount, amount)
	validator.Delegators[delegatorAddr].Sub(validator.Delegators[delegatorAddr], amount)
	validator.TotalDelegated.Sub(validator.TotalDelegated, amount)
	validator.VotingPower.Sub(validator.VotingPower, amount)
	
	return nil
}

// CompleteUnbonding completes the unbonding process for matured unbonding delegations
func (sp *StakingProtocol) CompleteUnbonding(delegatorAddr string) (*big.Int, error) {
	delegator := sp.getOrCreateDelegator(delegatorAddr)
	
	delegator.mutex.Lock()
	defer delegator.mutex.Unlock()
	
	now := time.Now()
	totalUnbonded := big.NewInt(0)
	newUnbondingDelegations := make([]UnbondingDelegation, 0)
	
	// Check for matured unbonding delegations
	for _, unbonding := range delegator.UnbondingDelegations {
		if now.After(unbonding.CompletionTime) {
			totalUnbonded.Add(totalUnbonded, unbonding.Amount)
		} else {
			newUnbondingDelegations = append(newUnbondingDelegations, unbonding)
		}
	}
	
	delegator.UnbondingDelegations = newUnbondingDelegations
	
	sp.mutex.Lock()
	sp.TotalStaked.Sub(sp.TotalStaked, totalUnbonded)
	sp.mutex.Unlock()
	
	return totalUnbonded, nil
}

// CreateStakingPool creates a new staking pool
func (sp *StakingProtocol) CreateStakingPool(id, name, token, rewardToken string, rewardRate *big.Int, lockupPeriod time.Duration, minStake *big.Int) (*StakingPool, error) {
	sp.mutex.Lock()
	defer sp.mutex.Unlock()
	
	if _, exists := sp.StakingPools[id]; exists {
		return nil, errors.New("staking pool already exists")
	}
	
	pool := &StakingPool{
		ID:               id,
		Name:             name,
		Token:            token,
		TotalStaked:      big.NewInt(0),
		RewardRate:       new(big.Int).Set(rewardRate),
		RewardToken:      rewardToken,
		Stakers:          make(map[string]*Stake),
		LockupPeriod:     lockupPeriod,
		MinimumStake:     new(big.Int).Set(minStake),
		Active:           true,
		CreatedAt:        time.Now(),
		LastRewardUpdate: time.Now(),
	}
	
	sp.StakingPools[id] = pool
	return pool, nil
}

// StakeInPool allows users to stake tokens in a staking pool
func (sp *StakingProtocol) StakeInPool(poolID, userAddr string, amount *big.Int) error {
	sp.mutex.RLock()
	pool, exists := sp.StakingPools[poolID]
	sp.mutex.RUnlock()
	
	if !exists {
		return errors.New("staking pool not found")
	}
	
	if !pool.Active {
		return errors.New("staking pool is not active")
	}
	
	if amount.Cmp(pool.MinimumStake) < 0 {
		return errors.New("stake amount below minimum")
	}
	
	pool.mutex.Lock()
	defer pool.mutex.Unlock()
	
	// Update pool rewards before adding new stake
	sp.updatePoolRewards(poolID)
	
	now := time.Now()
	
	// Add to existing stake or create new one
	if existingStake, exists := pool.Stakers[userAddr]; exists {
		// Add pending rewards to existing stake
		existingStake.Amount.Add(existingStake.Amount, amount)
		existingStake.LockupEnd = now.Add(pool.LockupPeriod)
	} else {
		pool.Stakers[userAddr] = &Stake{
			Amount:         new(big.Int).Set(amount),
			StartTime:      now,
			LastRewardTime: now,
			PendingRewards: big.NewInt(0),
			LockupEnd:      now.Add(pool.LockupPeriod),
		}
	}
	
	pool.TotalStaked.Add(pool.TotalStaked, amount)
	
	return nil
}

// UnstakeFromPool allows users to unstake tokens from a staking pool
func (sp *StakingProtocol) UnstakeFromPool(poolID, userAddr string, amount *big.Int) error {
	sp.mutex.RLock()
	pool, exists := sp.StakingPools[poolID]
	sp.mutex.RUnlock()
	
	if !exists {
		return errors.New("staking pool not found")
	}
	
	pool.mutex.Lock()
	defer pool.mutex.Unlock()
	
	stake, exists := pool.Stakers[userAddr]
	if !exists {
		return errors.New("no stake found for user")
	}
	
	if time.Now().Before(stake.LockupEnd) {
		return errors.New("stake is still in lockup period")
	}
	
	if stake.Amount.Cmp(amount) < 0 {
		return errors.New("insufficient staked amount")
	}
	
	// Update rewards before unstaking
	sp.updatePoolRewards(poolID)
	sp.updateStakeRewards(pool, userAddr)
	
	// Reduce stake
	stake.Amount.Sub(stake.Amount, amount)
	pool.TotalStaked.Sub(pool.TotalStaked, amount)
	
	// Remove stake if amount is zero
	if stake.Amount.Cmp(big.NewInt(0)) == 0 {
		delete(pool.Stakers, userAddr)
	}
	
	return nil
}

// ClaimRewards allows users to claim accumulated rewards
func (sp *StakingProtocol) ClaimRewards(userAddr string) (*big.Int, error) {
	delegator := sp.getOrCreateDelegator(userAddr)
	
	// Update all delegation rewards
	sp.updateDelegatorRewards(userAddr)
	
	delegator.mutex.Lock()
	defer delegator.mutex.Unlock()
	
	totalRewards := new(big.Int).Set(delegator.AccumulatedRewards)
	delegator.AccumulatedRewards = big.NewInt(0)
	delegator.LastRewardClaim = time.Now()
	
	return totalRewards, nil
}

// ClaimPoolRewards allows users to claim rewards from staking pools
func (sp *StakingProtocol) ClaimPoolRewards(poolID, userAddr string) (*big.Int, error) {
	sp.mutex.RLock()
	pool, exists := sp.StakingPools[poolID]
	sp.mutex.RUnlock()
	
	if !exists {
		return nil, errors.New("staking pool not found")
	}
	
	pool.mutex.Lock()
	defer pool.mutex.Unlock()
	
	stake, exists := pool.Stakers[userAddr]
	if !exists {
		return nil, errors.New("no stake found for user")
	}
	
	// Update rewards
	sp.updateStakeRewards(pool, userAddr)
	
	rewards := new(big.Int).Set(stake.PendingRewards)
	stake.PendingRewards = big.NewInt(0)
	
	return rewards, nil
}

// SlashValidator slashes a validator for misbehavior
func (sp *StakingProtocol) SlashValidator(validatorAddr, reason string, slashingFraction *big.Int) error {
	sp.mutex.RLock()
	validator, exists := sp.Validators[validatorAddr]
	sp.mutex.RUnlock()
	
	if !exists {
		return errors.New("validator not found")
	}
	
	validator.mutex.Lock()
	defer validator.mutex.Unlock()
	
	// Calculate slashing amount
	totalStake := new(big.Int).Add(validator.SelfStake, validator.TotalDelegated)
	slashingAmount := new(big.Int).Div(new(big.Int).Mul(totalStake, slashingFraction), big.NewInt(10000))
	
	// Slash self stake first
	selfSlashing := slashingAmount
	if selfSlashing.Cmp(validator.SelfStake) > 0 {
		selfSlashing = new(big.Int).Set(validator.SelfStake)
	}
	validator.SelfStake.Sub(validator.SelfStake, selfSlashing)
	slashingAmount.Sub(slashingAmount, selfSlashing)
	
	// Slash delegated stake proportionally
	if slashingAmount.Cmp(big.NewInt(0)) > 0 && validator.TotalDelegated.Cmp(big.NewInt(0)) > 0 {
		for delegatorAddr, delegatedAmount := range validator.Delegators {
			delegatorSlashing := new(big.Int).Div(new(big.Int).Mul(slashingAmount, delegatedAmount), validator.TotalDelegated)
			validator.Delegators[delegatorAddr].Sub(validator.Delegators[delegatorAddr], delegatorSlashing)
			
			// Update delegator's record
			if delegator, exists := sp.Delegators[delegatorAddr]; exists {
				if delegation := delegator.Delegations[validatorAddr]; delegation != nil {
					delegation.Amount.Sub(delegation.Amount, delegatorSlashing)
				}
			}
		}
	}
	
	// Record slashing event
	slashingEvent := SlashingEvent{
		Reason:    reason,
		Amount:    slashingAmount,
		Timestamp: time.Now(),
	}
	validator.SlashingHistory = append(validator.SlashingHistory, slashingEvent)
	
	// Jail validator if slashing is significant
	if slashingFraction.Cmp(big.NewInt(100)) > 0 { // More than 1%
		validator.Status = "jailed"
	}
	
	return nil
}

// Helper functions

func (sp *StakingProtocol) getOrCreateDelegator(delegatorAddr string) *Delegator {
	sp.mutex.Lock()
	defer sp.mutex.Unlock()
	
	if delegator, exists := sp.Delegators[delegatorAddr]; exists {
		return delegator
	}
	
	delegator := &Delegator{
		Address:              delegatorAddr,
		Delegations:          make(map[string]*Delegation),
		UnbondingDelegations: make([]UnbondingDelegation, 0),
		AccumulatedRewards:   big.NewInt(0),
		LastRewardClaim:      time.Now(),
	}
	
	sp.Delegators[delegatorAddr] = delegator
	return delegator
}

func (sp *StakingProtocol) updateValidatorRewards(validatorAddr string) {
	validator := sp.Validators[validatorAddr]
	if validator == nil {
		return
	}
	
	validator.mutex.Lock()
	defer validator.mutex.Unlock()
	
	now := time.Now()
	timeDiff := now.Sub(validator.LastRewardTime).Seconds()
	
	if timeDiff > 0 && validator.VotingPower.Cmp(big.NewInt(0)) > 0 {
		// Calculate validator rewards based on voting power and time
		annualReward := new(big.Int).Div(new(big.Int).Mul(validator.VotingPower, sp.RewardRate), big.NewInt(10000))
		reward := new(big.Int).Div(new(big.Int).Mul(annualReward, big.NewInt(int64(timeDiff))), big.NewInt(365*24*3600))
		
		validator.AccumulatedRewards.Add(validator.AccumulatedRewards, reward)
		validator.LastRewardTime = now
	}
}

func (sp *StakingProtocol) updateDelegatorRewards(delegatorAddr string) {
	delegator := sp.Delegators[delegatorAddr]
	if delegator == nil {
		return
	}
	
	delegator.mutex.Lock()
	defer delegator.mutex.Unlock()
	
	for validatorAddr, delegation := range delegator.Delegations {
		validator := sp.Validators[validatorAddr]
		if validator == nil {
			continue
		}
		
		now := time.Now()
		timeDiff := now.Sub(delegation.LastRewardTime).Seconds()
		
		if timeDiff > 0 && delegation.Amount.Cmp(big.NewInt(0)) > 0 {
			// Calculate delegator rewards
			annualReward := new(big.Int).Div(new(big.Int).Mul(delegation.Amount, sp.RewardRate), big.NewInt(10000))
			reward := new(big.Int).Div(new(big.Int).Mul(annualReward, big.NewInt(int64(timeDiff))), big.NewInt(365*24*3600))
			
			// Subtract validator commission
			commission := new(big.Int).Div(new(big.Int).Mul(reward, validator.Commission), big.NewInt(10000))
			delegatorReward := new(big.Int).Sub(reward, commission)
			
			delegator.AccumulatedRewards.Add(delegator.AccumulatedRewards, delegatorReward)
			delegation.LastRewardTime = now
		}
	}
}

func (sp *StakingProtocol) updatePoolRewards(poolID string) {
	pool := sp.StakingPools[poolID]
	if pool == nil {
		return
	}
	
	now := time.Now()
	timeDiff := now.Sub(pool.LastRewardUpdate).Seconds()
	
	if timeDiff > 0 {
		for userAddr := range pool.Stakers {
			sp.updateStakeRewards(pool, userAddr)
		}
		pool.LastRewardUpdate = now
	}
}

func (sp *StakingProtocol) updateStakeRewards(pool *StakingPool, userAddr string) {
	stake := pool.Stakers[userAddr]
	if stake == nil {
		return
	}
	
	now := time.Now()
	timeDiff := now.Sub(stake.LastRewardTime).Seconds()
	
	if timeDiff > 0 && stake.Amount.Cmp(big.NewInt(0)) > 0 {
		// Calculate stake rewards
		annualReward := new(big.Int).Div(new(big.Int).Mul(stake.Amount, pool.RewardRate), big.NewInt(10000))
		reward := new(big.Int).Div(new(big.Int).Mul(annualReward, big.NewInt(int64(timeDiff))), big.NewInt(365*24*3600))
		
		stake.PendingRewards.Add(stake.PendingRewards, reward)
		stake.LastRewardTime = now
	}
}

// Query functions

func (sp *StakingProtocol) GetValidator(address string) (*Validator, error) {
	sp.mutex.RLock()
	defer sp.mutex.RUnlock()
	
	validator, exists := sp.Validators[address]
	if !exists {
		return nil, errors.New("validator not found")
	}
	
	return validator, nil
}

func (sp *StakingProtocol) GetDelegator(address string) (*Delegator, error) {
	sp.mutex.RLock()
	defer sp.mutex.RUnlock()
	
	delegator, exists := sp.Delegators[address]
	if !exists {
		return nil, errors.New("delegator not found")
	}
	
	return delegator, nil
}

func (sp *StakingProtocol) GetStakingPool(poolID string) (*StakingPool, error) {
	sp.mutex.RLock()
	defer sp.mutex.RUnlock()
	
	pool, exists := sp.StakingPools[poolID]
	if !exists {
		return nil, errors.New("staking pool not found")
	}
	
	return pool, nil
}

func (sp *StakingProtocol) GetProtocolStats() map[string]interface{} {
	sp.mutex.RLock()
	defer sp.mutex.RUnlock()
	
	stats := make(map[string]interface{})
	stats["name"] = sp.Name
	stats["total_validators"] = len(sp.Validators)
	stats["total_delegators"] = len(sp.Delegators)
	stats["total_staking_pools"] = len(sp.StakingPools)
	stats["total_staked"] = sp.TotalStaked
	stats["reward_rate"] = sp.RewardRate
	stats["unbonding_period_hours"] = sp.UnbondingPeriod.Hours()
	
	// Count active validators
	activeValidators := 0
	for _, validator := range sp.Validators {
		if validator.Status == "active" {
			activeValidators++
		}
	}
	stats["active_validators"] = activeValidators
	
	return stats
}

// generateTxID generates a unique transaction ID
func generateTxID() string {
	return fmt.Sprintf("tx_%d", time.Now().UnixNano())
}