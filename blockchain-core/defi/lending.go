package defi

import (
	"errors"
	"math/big"
	"sync"
	"time"
)

// LendingProtocol represents a DeFi lending protocol
type LendingProtocol struct {
	Name             string                    `json:"name"`
	Markets          map[string]*LendingMarket `json:"markets"`
	Users            map[string]*UserAccount   `json:"users"`
	GlobalStats      *GlobalLendingStats       `json:"global_stats"`
	InterestModel    InterestRateModel         `json:"interest_model"`
	CollateralFactor *big.Int                  `json:"collateral_factor"` // 75% = 7500 basis points
	LiquidationBonus *big.Int                  `json:"liquidation_bonus"` // 5% = 500 basis points
	mutex            sync.RWMutex
}

// LendingMarket represents a market for a specific token
type LendingMarket struct {
	Token               string    `json:"token"`
	TotalSupplied       *big.Int  `json:"total_supplied"`
	TotalBorrowed       *big.Int  `json:"total_borrowed"`
	SupplyAPY           *big.Int  `json:"supply_apy"`     // Annual Percentage Yield in basis points
	BorrowAPY           *big.Int  `json:"borrow_apy"`     // Annual Percentage Yield in basis points
	CollateralFactor    *big.Int  `json:"collateral_factor"` // How much can be borrowed against this collateral
	ReserveFactor       *big.Int  `json:"reserve_factor"`    // Percentage of interest that goes to reserves
	LastUpdateTimestamp time.Time `json:"last_update_timestamp"`
	mutex               sync.RWMutex
}

// UserAccount represents a user's account in the lending protocol
type UserAccount struct {
	Address          string                    `json:"address"`
	SuppliedBalances map[string]*big.Int       `json:"supplied_balances"`  // token -> amount
	BorrowedBalances map[string]*big.Int       `json:"borrowed_balances"`  // token -> amount
	CollateralTokens []string                  `json:"collateral_tokens"`
	Health           *big.Int                  `json:"health"` // health factor (100% = 10000)
	LastUpdate       time.Time                 `json:"last_update"`
	mutex            sync.RWMutex
}

// LendingPosition represents a specific lending or borrowing position
type LendingPosition struct {
	ID           string    `json:"id"`
	UserAddress  string    `json:"user_address"`
	Token        string    `json:"token"`
	Type         string    `json:"type"` // "supply" or "borrow"
	Amount       *big.Int  `json:"amount"`
	InterestRate *big.Int  `json:"interest_rate"`
	StartTime    time.Time `json:"start_time"`
	LastUpdate   time.Time `json:"last_update"`
}

// GlobalLendingStats represents global statistics for the lending protocol
type GlobalLendingStats struct {
	TotalValueLocked  *big.Int `json:"total_value_locked"`
	TotalBorrowed     *big.Int `json:"total_borrowed"`
	TotalReserves     *big.Int `json:"total_reserves"`
	ActiveUsers       int      `json:"active_users"`
	TotalLiquidations int      `json:"total_liquidations"`
}

// InterestRateModel defines how interest rates are calculated
type InterestRateModel struct {
	BaseRate       *big.Int `json:"base_rate"`        // Base interest rate in basis points
	Multiplier     *big.Int `json:"multiplier"`       // Interest rate multiplier
	OptimalUtilization *big.Int `json:"optimal_utilization"` // Optimal utilization rate
	JumpMultiplier *big.Int `json:"jump_multiplier"`  // Jump multiplier for high utilization
}

// NewLendingProtocol creates a new lending protocol
func NewLendingProtocol(name string) *LendingProtocol {
	return &LendingProtocol{
		Name:    name,
		Markets: make(map[string]*LendingMarket),
		Users:   make(map[string]*UserAccount),
		GlobalStats: &GlobalLendingStats{
			TotalValueLocked:  big.NewInt(0),
			TotalBorrowed:     big.NewInt(0),
			TotalReserves:     big.NewInt(0),
			ActiveUsers:       0,
			TotalLiquidations: 0,
		},
		InterestModel: InterestRateModel{
			BaseRate:           big.NewInt(200),  // 2%
			Multiplier:         big.NewInt(1000), // 10%
			OptimalUtilization: big.NewInt(8000), // 80%
			JumpMultiplier:     big.NewInt(5000), // 50%
		},
		CollateralFactor: big.NewInt(7500), // 75%
		LiquidationBonus: big.NewInt(500),  // 5%
	}
}

// CreateMarket creates a new lending market for a token
func (lp *LendingProtocol) CreateMarket(token string, collateralFactor *big.Int) (*LendingMarket, error) {
	lp.mutex.Lock()
	defer lp.mutex.Unlock()
	
	if _, exists := lp.Markets[token]; exists {
		return nil, errors.New("market already exists")
	}
	
	market := &LendingMarket{
		Token:               token,
		TotalSupplied:       big.NewInt(0),
		TotalBorrowed:       big.NewInt(0),
		SupplyAPY:           big.NewInt(0),
		BorrowAPY:           big.NewInt(0),
		CollateralFactor:    collateralFactor,
		ReserveFactor:       big.NewInt(1000), // 10%
		LastUpdateTimestamp: time.Now(),
	}
	
	lp.Markets[token] = market
	return market, nil
}

// Supply allows a user to supply tokens to earn interest
func (lp *LendingProtocol) Supply(userAddr, token string, amount *big.Int) error {
	lp.mutex.RLock()
	market, exists := lp.Markets[token]
	lp.mutex.RUnlock()
	
	if !exists {
		return errors.New("market not found")
	}
	
	// Get or create user account
	user := lp.getOrCreateUser(userAddr)
	
	// Update interest before making changes
	lp.updateMarketInterest(token)
	lp.updateUserInterest(userAddr)
	
	user.mutex.Lock()
	market.mutex.Lock()
	
	// Add to user's supplied balance
	if user.SuppliedBalances[token] == nil {
		user.SuppliedBalances[token] = big.NewInt(0)
	}
	user.SuppliedBalances[token].Add(user.SuppliedBalances[token], amount)
	
	// Add to market's total supplied
	market.TotalSupplied.Add(market.TotalSupplied, amount)
	
	user.LastUpdate = time.Now()
	market.LastUpdateTimestamp = time.Now()
	
	market.mutex.Unlock()
	user.mutex.Unlock()
	
	// Update interest rates
	lp.updateInterestRates(token)
	
	return nil
}

// Withdraw allows a user to withdraw supplied tokens
func (lp *LendingProtocol) Withdraw(userAddr, token string, amount *big.Int) error {
	lp.mutex.RLock()
	market, exists := lp.Markets[token]
	lp.mutex.RUnlock()
	
	if !exists {
		return errors.New("market not found")
	}
	
	user := lp.getOrCreateUser(userAddr)
	
	// Update interest before making changes
	lp.updateMarketInterest(token)
	lp.updateUserInterest(userAddr)
	
	user.mutex.Lock()
	market.mutex.Lock()
	defer user.mutex.Unlock()
	defer market.mutex.Unlock()
	
	// Check if user has enough supplied
	if user.SuppliedBalances[token] == nil || user.SuppliedBalances[token].Cmp(amount) < 0 {
		return errors.New("insufficient supplied balance")
	}
	
	// Check if withdrawal would make user undercollateralized
	user.SuppliedBalances[token].Sub(user.SuppliedBalances[token], amount)
	healthFactor := lp.calculateHealthFactor(user)
	if healthFactor.Cmp(big.NewInt(10000)) < 0 { // Less than 100%
		user.SuppliedBalances[token].Add(user.SuppliedBalances[token], amount) // Revert
		return errors.New("withdrawal would make account undercollateralized")
	}
	
	// Update market's total supplied
	market.TotalSupplied.Sub(market.TotalSupplied, amount)
	
	user.LastUpdate = time.Now()
	market.LastUpdateTimestamp = time.Now()
	
	// Update interest rates
	lp.updateInterestRates(token)
	
	return nil
}

// Borrow allows a user to borrow tokens against collateral
func (lp *LendingProtocol) Borrow(userAddr, token string, amount *big.Int) error {
	lp.mutex.RLock()
	market, exists := lp.Markets[token]
	lp.mutex.RUnlock()
	
	if !exists {
		return errors.New("market not found")
	}
	
	user := lp.getOrCreateUser(userAddr)
	
	// Update interest before making changes
	lp.updateMarketInterest(token)
	lp.updateUserInterest(userAddr)
	
	user.mutex.Lock()
	market.mutex.Lock()
	defer user.mutex.Unlock()
	defer market.mutex.Unlock()
	
	// Check if there's enough liquidity
	availableLiquidity := new(big.Int).Sub(market.TotalSupplied, market.TotalBorrowed)
	if availableLiquidity.Cmp(amount) < 0 {
		return errors.New("insufficient liquidity")
	}
	
	// Add to user's borrowed balance temporarily to check health
	if user.BorrowedBalances[token] == nil {
		user.BorrowedBalances[token] = big.NewInt(0)
	}
	user.BorrowedBalances[token].Add(user.BorrowedBalances[token], amount)
	
	// Check if borrow would make user undercollateralized
	healthFactor := lp.calculateHealthFactor(user)
	if healthFactor.Cmp(big.NewInt(10000)) < 0 { // Less than 100%
		user.BorrowedBalances[token].Sub(user.BorrowedBalances[token], amount) // Revert
		return errors.New("borrow would make account undercollateralized")
	}
	
	// Update market's total borrowed
	market.TotalBorrowed.Add(market.TotalBorrowed, amount)
	
	user.LastUpdate = time.Now()
	market.LastUpdateTimestamp = time.Now()
	
	// Update interest rates
	lp.updateInterestRates(token)
	
	return nil
}

// Repay allows a user to repay borrowed tokens
func (lp *LendingProtocol) Repay(userAddr, token string, amount *big.Int) error {
	lp.mutex.RLock()
	market, exists := lp.Markets[token]
	lp.mutex.RUnlock()
	
	if !exists {
		return errors.New("market not found")
	}
	
	user := lp.getOrCreateUser(userAddr)
	
	// Update interest before making changes
	lp.updateMarketInterest(token)
	lp.updateUserInterest(userAddr)
	
	user.mutex.Lock()
	market.mutex.Lock()
	defer user.mutex.Unlock()
	defer market.mutex.Unlock()
	
	// Check if user has debt to repay
	if user.BorrowedBalances[token] == nil {
		return errors.New("no debt to repay")
	}
	
	// Cap repayment at borrowed amount
	repayAmount := amount
	if repayAmount.Cmp(user.BorrowedBalances[token]) > 0 {
		repayAmount = new(big.Int).Set(user.BorrowedBalances[token])
	}
	
	// Update user's borrowed balance
	user.BorrowedBalances[token].Sub(user.BorrowedBalances[token], repayAmount)
	
	// Update market's total borrowed
	market.TotalBorrowed.Sub(market.TotalBorrowed, repayAmount)
	
	user.LastUpdate = time.Now()
	market.LastUpdateTimestamp = time.Now()
	
	// Update interest rates
	lp.updateInterestRates(token)
	
	return nil
}

// Liquidate allows liquidation of undercollateralized positions
func (lp *LendingProtocol) Liquidate(liquidatorAddr, borrowerAddr, collateralToken, repayToken string, repayAmount *big.Int) error {
	borrower := lp.getOrCreateUser(borrowerAddr)
	liquidator := lp.getOrCreateUser(liquidatorAddr)
	
	// Update interest for both users
	lp.updateUserInterest(borrowerAddr)
	lp.updateUserInterest(liquidatorAddr)
	
	borrower.mutex.Lock()
	defer borrower.mutex.Unlock()
	
	// Check if borrower is liquidatable (health factor < 100%)
	healthFactor := lp.calculateHealthFactor(borrower)
	if healthFactor.Cmp(big.NewInt(10000)) >= 0 {
		return errors.New("account is not liquidatable")
	}
	
	// Check if borrower has the debt
	if borrower.BorrowedBalances[repayToken] == nil || borrower.BorrowedBalances[repayToken].Cmp(repayAmount) < 0 {
		return errors.New("insufficient debt to liquidate")
	}
	
	// Check if borrower has the collateral
	if borrower.SuppliedBalances[collateralToken] == nil {
		return errors.New("no collateral available")
	}
	
	// Calculate collateral to seize (with liquidation bonus)
	// collateralAmount = repayAmount * (1 + liquidationBonus) * price_ratio
	collateralToSeize := new(big.Int).Mul(repayAmount, new(big.Int).Add(big.NewInt(10000), lp.LiquidationBonus))
	collateralToSeize.Div(collateralToSeize, big.NewInt(10000))
	
	// Cap at available collateral
	if collateralToSeize.Cmp(borrower.SuppliedBalances[collateralToken]) > 0 {
		collateralToSeize = new(big.Int).Set(borrower.SuppliedBalances[collateralToken])
	}
	
	liquidator.mutex.Lock()
	defer liquidator.mutex.Unlock()
	
	// Transfer collateral from borrower to liquidator
	borrower.SuppliedBalances[collateralToken].Sub(borrower.SuppliedBalances[collateralToken], collateralToSeize)
	if liquidator.SuppliedBalances[collateralToken] == nil {
		liquidator.SuppliedBalances[collateralToken] = big.NewInt(0)
	}
	liquidator.SuppliedBalances[collateralToken].Add(liquidator.SuppliedBalances[collateralToken], collateralToSeize)
	
	// Reduce borrower's debt
	borrower.BorrowedBalances[repayToken].Sub(borrower.BorrowedBalances[repayToken], repayAmount)
	
	// Update market totals
	lp.mutex.Lock()
	if repayMarket, exists := lp.Markets[repayToken]; exists {
		repayMarket.TotalBorrowed.Sub(repayMarket.TotalBorrowed, repayAmount)
	}
	lp.GlobalStats.TotalLiquidations++
	lp.mutex.Unlock()
	
	return nil
}

// Helper functions

func (lp *LendingProtocol) getOrCreateUser(userAddr string) *UserAccount {
	lp.mutex.Lock()
	defer lp.mutex.Unlock()
	
	if user, exists := lp.Users[userAddr]; exists {
		return user
	}
	
	user := &UserAccount{
		Address:          userAddr,
		SuppliedBalances: make(map[string]*big.Int),
		BorrowedBalances: make(map[string]*big.Int),
		CollateralTokens: make([]string, 0),
		Health:           big.NewInt(10000), // 100%
		LastUpdate:       time.Now(),
	}
	
	lp.Users[userAddr] = user
	lp.GlobalStats.ActiveUsers++
	
	return user
}

func (lp *LendingProtocol) calculateHealthFactor(user *UserAccount) *big.Int {
	totalCollateral := big.NewInt(0)
	totalDebt := big.NewInt(0)
	
	// Calculate total collateral value
	for token, amount := range user.SuppliedBalances {
		if market, exists := lp.Markets[token]; exists {
			collateralValue := new(big.Int).Mul(amount, market.CollateralFactor)
			collateralValue.Div(collateralValue, big.NewInt(10000))
			totalCollateral.Add(totalCollateral, collateralValue)
		}
	}
	
	// Calculate total debt value
	for _, amount := range user.BorrowedBalances {
		totalDebt.Add(totalDebt, amount)
	}
	
	if totalDebt.Cmp(big.NewInt(0)) == 0 {
		return big.NewInt(100000) // Infinite health if no debt
	}
	
	// Health factor = (total collateral / total debt) * 100%
	healthFactor := new(big.Int).Div(new(big.Int).Mul(totalCollateral, big.NewInt(10000)), totalDebt)
	return healthFactor
}

func (lp *LendingProtocol) updateInterestRates(token string) {
	market, exists := lp.Markets[token]
	if !exists {
		return
	}
	
	market.mutex.Lock()
	defer market.mutex.Unlock()
	
	if market.TotalSupplied.Cmp(big.NewInt(0)) == 0 {
		market.SupplyAPY = big.NewInt(0)
		market.BorrowAPY = lp.InterestModel.BaseRate
		return
	}
	
	// Calculate utilization rate
	utilization := new(big.Int).Div(new(big.Int).Mul(market.TotalBorrowed, big.NewInt(10000)), market.TotalSupplied)
	
	var borrowRate *big.Int
	
	if utilization.Cmp(lp.InterestModel.OptimalUtilization) <= 0 {
		// Below optimal utilization
		slope := new(big.Int).Div(new(big.Int).Mul(lp.InterestModel.Multiplier, utilization), lp.InterestModel.OptimalUtilization)
		borrowRate = new(big.Int).Add(lp.InterestModel.BaseRate, slope)
	} else {
		// Above optimal utilization
		excessUtilization := new(big.Int).Sub(utilization, lp.InterestModel.OptimalUtilization)
		jumpRate := new(big.Int).Div(new(big.Int).Mul(lp.InterestModel.JumpMultiplier, excessUtilization), 
			new(big.Int).Sub(big.NewInt(10000), lp.InterestModel.OptimalUtilization))
		borrowRate = new(big.Int).Add(new(big.Int).Add(lp.InterestModel.BaseRate, lp.InterestModel.Multiplier), jumpRate)
	}
	
	// Supply rate = borrow rate * utilization * (1 - reserve factor)
	supplyRate := new(big.Int).Mul(borrowRate, utilization)
	supplyRate.Mul(supplyRate, new(big.Int).Sub(big.NewInt(10000), market.ReserveFactor))
	supplyRate.Div(supplyRate, new(big.Int).Mul(big.NewInt(10000), big.NewInt(10000)))
	
	market.BorrowAPY = borrowRate
	market.SupplyAPY = supplyRate
}

func (lp *LendingProtocol) updateMarketInterest(token string) {
	// Simplified interest accrual - would be more complex in production
	market, exists := lp.Markets[token]
	if !exists {
		return
	}
	
	market.mutex.Lock()
	defer market.mutex.Unlock()
	
	now := time.Now()
	timeDiff := now.Sub(market.LastUpdateTimestamp).Seconds()
	
	if timeDiff > 0 && market.TotalBorrowed.Cmp(big.NewInt(0)) > 0 {
		// Calculate interest accrued (simplified annual rate to seconds)
		interestRate := new(big.Int).Div(market.BorrowAPY, big.NewInt(365*24*3600)) // per second
		interest := new(big.Int).Mul(market.TotalBorrowed, interestRate)
		interest.Mul(interest, big.NewInt(int64(timeDiff)))
		interest.Div(interest, big.NewInt(10000))
		
		market.TotalBorrowed.Add(market.TotalBorrowed, interest)
	}
	
	market.LastUpdateTimestamp = now
}

func (lp *LendingProtocol) updateUserInterest(userAddr string) {
	// Simplified user interest update
	user, exists := lp.Users[userAddr]
	if !exists {
		return
	}
	
	user.mutex.Lock()
	defer user.mutex.Unlock()
	
	now := time.Now()
	timeDiff := now.Sub(user.LastUpdate).Seconds()
	
	if timeDiff > 0 {
		// Update each borrowed position
		for token, amount := range user.BorrowedBalances {
			if market, exists := lp.Markets[token]; exists {
				interestRate := new(big.Int).Div(market.BorrowAPY, big.NewInt(365*24*3600))
				interest := new(big.Int).Mul(amount, interestRate)
				interest.Mul(interest, big.NewInt(int64(timeDiff)))
				interest.Div(interest, big.NewInt(10000))
				
				user.BorrowedBalances[token].Add(user.BorrowedBalances[token], interest)
			}
		}
		
		// Update each supplied position
		for token, amount := range user.SuppliedBalances {
			if market, exists := lp.Markets[token]; exists {
				interestRate := new(big.Int).Div(market.SupplyAPY, big.NewInt(365*24*3600))
				interest := new(big.Int).Mul(amount, interestRate)
				interest.Mul(interest, big.NewInt(int64(timeDiff)))
				interest.Div(interest, big.NewInt(10000))
				
				user.SuppliedBalances[token].Add(user.SuppliedBalances[token], interest)
			}
		}
	}
	
	user.LastUpdate = now
	user.Health = lp.calculateHealthFactor(user)
}

// Query functions

func (lp *LendingProtocol) GetUserAccount(userAddr string) (*UserAccount, error) {
	lp.mutex.RLock()
	defer lp.mutex.RUnlock()
	
	user, exists := lp.Users[userAddr]
	if !exists {
		return nil, errors.New("user not found")
	}
	
	return user, nil
}

func (lp *LendingProtocol) GetMarket(token string) (*LendingMarket, error) {
	lp.mutex.RLock()
	defer lp.mutex.RUnlock()
	
	market, exists := lp.Markets[token]
	if !exists {
		return nil, errors.New("market not found")
	}
	
	return market, nil
}

func (lp *LendingProtocol) GetProtocolStats() map[string]interface{} {
	lp.mutex.RLock()
	defer lp.mutex.RUnlock()
	
	stats := make(map[string]interface{})
	stats["name"] = lp.Name
	stats["total_markets"] = len(lp.Markets)
	stats["active_users"] = lp.GlobalStats.ActiveUsers
	stats["total_liquidations"] = lp.GlobalStats.TotalLiquidations
	
	totalSupplied := big.NewInt(0)
	totalBorrowed := big.NewInt(0)
	
	for _, market := range lp.Markets {
		totalSupplied.Add(totalSupplied, market.TotalSupplied)
		totalBorrowed.Add(totalBorrowed, market.TotalBorrowed)
	}
	
	stats["total_supplied"] = totalSupplied
	stats["total_borrowed"] = totalBorrowed
	
	if totalSupplied.Cmp(big.NewInt(0)) > 0 {
		utilization := new(big.Int).Div(new(big.Int).Mul(totalBorrowed, big.NewInt(10000)), totalSupplied)
		stats["global_utilization"] = utilization
	} else {
		stats["global_utilization"] = big.NewInt(0)
	}
	
	return stats
}