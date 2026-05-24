package defi

import (
	"errors"
	"fmt"
	"math/big"
	"sync"
	"time"
)

// DEX represents a decentralized exchange
type DEX struct {
	Name          string                    `json:"name"`
	LiquidityPools map[string]*LiquidityPool `json:"liquidity_pools"`
	OrderBooks    map[string]*OrderBook     `json:"order_books"`
	Trades        []Trade                   `json:"trades"`
	Fees          *DEXFees                  `json:"fees"`
	mutex         sync.RWMutex
}

// LiquidityPool represents an AMM liquidity pool
type LiquidityPool struct {
	ID              string    `json:"id"`
	TokenA          string    `json:"token_a"`
	TokenB          string    `json:"token_b"`
	ReserveA        *big.Int  `json:"reserve_a"`
	ReserveB        *big.Int  `json:"reserve_b"`
	LPTokenSupply   *big.Int  `json:"lp_token_supply"`
	LPTokenHolders  map[string]*big.Int `json:"lp_token_holders"`
	Fee             *big.Int  `json:"fee"` // in basis points (100 = 1%)
	CreatedAt       time.Time `json:"created_at"`
	mutex           sync.RWMutex
}

// OrderBook represents a traditional order book
type OrderBook struct {
	TradingPair string   `json:"trading_pair"`
	BuyOrders   []Order  `json:"buy_orders"`
	SellOrders  []Order  `json:"sell_orders"`
	mutex       sync.RWMutex
}

// Order represents a trading order
type Order struct {
	ID          string    `json:"id"`
	UserAddress string    `json:"user_address"`
	Type        string    `json:"type"` // buy, sell
	Amount      *big.Int  `json:"amount"`
	Price       *big.Int  `json:"price"`
	Filled      *big.Int  `json:"filled"`
	Status      string    `json:"status"` // open, filled, cancelled
	CreatedAt   time.Time `json:"created_at"`
	ExpiresAt   time.Time `json:"expires_at"`
}

// Trade represents a completed trade
type Trade struct {
	ID          string    `json:"id"`
	BuyerAddr   string    `json:"buyer_address"`
	SellerAddr  string    `json:"seller_address"`
	TokenA      string    `json:"token_a"`
	TokenB      string    `json:"token_b"`
	AmountA     *big.Int  `json:"amount_a"`
	AmountB     *big.Int  `json:"amount_b"`
	Price       *big.Int  `json:"price"`
	Fee         *big.Int  `json:"fee"`
	TradeType   string    `json:"trade_type"` // amm, orderbook
	Timestamp   time.Time `json:"timestamp"`
}

// DEXFees represents fee structure
type DEXFees struct {
	TradingFee    *big.Int `json:"trading_fee"`    // in basis points
	WithdrawFee   *big.Int `json:"withdraw_fee"`   // in basis points
	LiquidityFee  *big.Int `json:"liquidity_fee"`  // in basis points
}

// NewDEX creates a new decentralized exchange
func NewDEX(name string) *DEX {
	return &DEX{
		Name:           name,
		LiquidityPools: make(map[string]*LiquidityPool),
		OrderBooks:     make(map[string]*OrderBook),
		Trades:         make([]Trade, 0),
		Fees: &DEXFees{
			TradingFee:   big.NewInt(30),  // 0.3%
			WithdrawFee:  big.NewInt(10),  // 0.1%
			LiquidityFee: big.NewInt(25),  // 0.25%
		},
	}
}

// CreateLiquidityPool creates a new AMM liquidity pool
func (dex *DEX) CreateLiquidityPool(tokenA, tokenB string, initialReserveA, initialReserveB *big.Int, creator string) (*LiquidityPool, error) {
	dex.mutex.Lock()
	defer dex.mutex.Unlock()
	
	poolID := fmt.Sprintf("%s-%s", tokenA, tokenB)
	
	if _, exists := dex.LiquidityPools[poolID]; exists {
		return nil, errors.New("liquidity pool already exists")
	}
	
	// Calculate initial LP tokens (geometric mean)
	lpTokens := new(big.Int).Sqrt(new(big.Int).Mul(initialReserveA, initialReserveB))
	
	pool := &LiquidityPool{
		ID:            poolID,
		TokenA:        tokenA,
		TokenB:        tokenB,
		ReserveA:      new(big.Int).Set(initialReserveA),
		ReserveB:      new(big.Int).Set(initialReserveB),
		LPTokenSupply: new(big.Int).Set(lpTokens),
		LPTokenHolders: make(map[string]*big.Int),
		Fee:           big.NewInt(30), // 0.3%
		CreatedAt:     time.Now(),
	}
	
	pool.LPTokenHolders[creator] = new(big.Int).Set(lpTokens)
	dex.LiquidityPools[poolID] = pool
	
	return pool, nil
}

// AddLiquidity adds liquidity to an AMM pool
func (dex *DEX) AddLiquidity(poolID string, userAddr string, amountA, amountB *big.Int) (*big.Int, error) {
	dex.mutex.RLock()
	pool, exists := dex.LiquidityPools[poolID]
	dex.mutex.RUnlock()
	
	if !exists {
		return nil, errors.New("liquidity pool not found")
	}
	
	pool.mutex.Lock()
	defer pool.mutex.Unlock()
	
	// Calculate LP tokens to mint
	lpTokensA := new(big.Int).Div(new(big.Int).Mul(amountA, pool.LPTokenSupply), pool.ReserveA)
	lpTokensB := new(big.Int).Div(new(big.Int).Mul(amountB, pool.LPTokenSupply), pool.ReserveB)
	
	// Use the smaller amount to maintain ratio
	lpTokens := lpTokensA
	if lpTokensB.Cmp(lpTokensA) < 0 {
		lpTokens = lpTokensB
	}
	
	// Update reserves
	pool.ReserveA.Add(pool.ReserveA, amountA)
	pool.ReserveB.Add(pool.ReserveB, amountB)
	pool.LPTokenSupply.Add(pool.LPTokenSupply, lpTokens)
	
	// Update user's LP tokens
	if pool.LPTokenHolders[userAddr] == nil {
		pool.LPTokenHolders[userAddr] = big.NewInt(0)
	}
	pool.LPTokenHolders[userAddr].Add(pool.LPTokenHolders[userAddr], lpTokens)
	
	return lpTokens, nil
}

// RemoveLiquidity removes liquidity from an AMM pool
func (dex *DEX) RemoveLiquidity(poolID string, userAddr string, lpTokenAmount *big.Int) (*big.Int, *big.Int, error) {
	dex.mutex.RLock()
	pool, exists := dex.LiquidityPools[poolID]
	dex.mutex.RUnlock()
	
	if !exists {
		return nil, nil, errors.New("liquidity pool not found")
	}
	
	pool.mutex.Lock()
	defer pool.mutex.Unlock()
	
	// Check user has enough LP tokens
	userLPTokens := pool.LPTokenHolders[userAddr]
	if userLPTokens == nil || userLPTokens.Cmp(lpTokenAmount) < 0 {
		return nil, nil, errors.New("insufficient LP tokens")
	}
	
	// Calculate token amounts to return
	amountA := new(big.Int).Div(new(big.Int).Mul(lpTokenAmount, pool.ReserveA), pool.LPTokenSupply)
	amountB := new(big.Int).Div(new(big.Int).Mul(lpTokenAmount, pool.ReserveB), pool.LPTokenSupply)
	
	// Update reserves
	pool.ReserveA.Sub(pool.ReserveA, amountA)
	pool.ReserveB.Sub(pool.ReserveB, amountB)
	pool.LPTokenSupply.Sub(pool.LPTokenSupply, lpTokenAmount)
	
	// Update user's LP tokens
	pool.LPTokenHolders[userAddr].Sub(pool.LPTokenHolders[userAddr], lpTokenAmount)
	
	return amountA, amountB, nil
}

// SwapExactTokensForTokens performs an AMM swap
func (dex *DEX) SwapExactTokensForTokens(poolID string, userAddr string, tokenIn string, amountIn *big.Int, minAmountOut *big.Int) (*big.Int, error) {
	dex.mutex.RLock()
	pool, exists := dex.LiquidityPools[poolID]
	dex.mutex.RUnlock()
	
	if !exists {
		return nil, errors.New("liquidity pool not found")
	}
	
	pool.mutex.Lock()
	defer pool.mutex.Unlock()
	
	var reserveIn, reserveOut *big.Int
	var tokenOut string
	
	if tokenIn == pool.TokenA {
		reserveIn = pool.ReserveA
		reserveOut = pool.ReserveB
		tokenOut = pool.TokenB
	} else if tokenIn == pool.TokenB {
		reserveIn = pool.ReserveB
		reserveOut = pool.ReserveA
		tokenOut = pool.TokenA
	} else {
		return nil, errors.New("token not in pool")
	}
	
	// Calculate output amount using constant product formula
	// amountOut = (reserveOut * amountIn * (10000 - fee)) / (reserveIn * 10000 + amountIn * (10000 - fee))
	feeAdjustedInput := new(big.Int).Mul(amountIn, new(big.Int).Sub(big.NewInt(10000), pool.Fee))
	numerator := new(big.Int).Mul(reserveOut, feeAdjustedInput)
	denominator := new(big.Int).Add(new(big.Int).Mul(reserveIn, big.NewInt(10000)), feeAdjustedInput)
	amountOut := new(big.Int).Div(numerator, denominator)
	
	if amountOut.Cmp(minAmountOut) < 0 {
		return nil, errors.New("insufficient output amount")
	}
	
	// Update reserves
	if tokenIn == pool.TokenA {
		pool.ReserveA.Add(pool.ReserveA, amountIn)
		pool.ReserveB.Sub(pool.ReserveB, amountOut)
	} else {
		pool.ReserveB.Add(pool.ReserveB, amountIn)
		pool.ReserveA.Sub(pool.ReserveA, amountOut)
	}
	
	// Calculate fee
	fee := new(big.Int).Div(new(big.Int).Mul(amountIn, pool.Fee), big.NewInt(10000))
	
	// Record trade
	trade := Trade{
		ID:        generateTradeID(),
		BuyerAddr: userAddr,
		TokenA:    tokenIn,
		TokenB:    tokenOut,
		AmountA:   amountIn,
		AmountB:   amountOut,
		Fee:       fee,
		TradeType: "amm",
		Timestamp: time.Now(),
	}
	
	dex.mutex.Lock()
	dex.Trades = append(dex.Trades, trade)
	dex.mutex.Unlock()
	
	return amountOut, nil
}

// CreateOrderBook creates a new order book for a trading pair
func (dex *DEX) CreateOrderBook(tradingPair string) *OrderBook {
	dex.mutex.Lock()
	defer dex.mutex.Unlock()
	
	if _, exists := dex.OrderBooks[tradingPair]; exists {
		return dex.OrderBooks[tradingPair]
	}
	
	orderBook := &OrderBook{
		TradingPair: tradingPair,
		BuyOrders:   make([]Order, 0),
		SellOrders:  make([]Order, 0),
	}
	
	dex.OrderBooks[tradingPair] = orderBook
	return orderBook
}

// PlaceOrder places a new order in the order book
func (dex *DEX) PlaceOrder(tradingPair, userAddr, orderType string, amount, price *big.Int, expirationHours int) (*Order, error) {
	dex.mutex.RLock()
	orderBook, exists := dex.OrderBooks[tradingPair]
	dex.mutex.RUnlock()
	
	if !exists {
		orderBook = dex.CreateOrderBook(tradingPair)
	}
	
	order := &Order{
		ID:          generateOrderID(),
		UserAddress: userAddr,
		Type:        orderType,
		Amount:      new(big.Int).Set(amount),
		Price:       new(big.Int).Set(price),
		Filled:      big.NewInt(0),
		Status:      "open",
		CreatedAt:   time.Now(),
		ExpiresAt:   time.Now().Add(time.Duration(expirationHours) * time.Hour),
	}
	
	orderBook.mutex.Lock()
	defer orderBook.mutex.Unlock()
	
	if orderType == "buy" {
		orderBook.BuyOrders = append(orderBook.BuyOrders, *order)
		// Sort buy orders by price (highest first)
		dex.sortBuyOrders(orderBook)
	} else {
		orderBook.SellOrders = append(orderBook.SellOrders, *order)
		// Sort sell orders by price (lowest first)
		dex.sortSellOrders(orderBook)
	}
	
	// Try to match orders immediately
	go dex.matchOrders(tradingPair)
	
	return order, nil
}

// matchOrders matches buy and sell orders
func (dex *DEX) matchOrders(tradingPair string) {
	dex.mutex.RLock()
	orderBook, exists := dex.OrderBooks[tradingPair]
	dex.mutex.RUnlock()
	
	if !exists {
		return
	}
	
	orderBook.mutex.Lock()
	defer orderBook.mutex.Unlock()
	
	for i := 0; i < len(orderBook.BuyOrders); i++ {
		buyOrder := &orderBook.BuyOrders[i]
		if buyOrder.Status != "open" {
			continue
		}
		
		for j := 0; j < len(orderBook.SellOrders); j++ {
			sellOrder := &orderBook.SellOrders[j]
			if sellOrder.Status != "open" {
				continue
			}
			
			// Check if orders can be matched (buy price >= sell price)
			if buyOrder.Price.Cmp(sellOrder.Price) >= 0 {
				// Calculate trade amount
				remainingBuy := new(big.Int).Sub(buyOrder.Amount, buyOrder.Filled)
				remainingSell := new(big.Int).Sub(sellOrder.Amount, sellOrder.Filled)
				
				tradeAmount := remainingBuy
				if remainingSell.Cmp(remainingBuy) < 0 {
					tradeAmount = remainingSell
				}
				
				// Execute trade at seller's price
				tradePrice := sellOrder.Price
				totalValue := new(big.Int).Mul(tradeAmount, tradePrice)
				
				// Update filled amounts
				buyOrder.Filled.Add(buyOrder.Filled, tradeAmount)
				sellOrder.Filled.Add(sellOrder.Filled, tradeAmount)
				
				// Mark orders as filled if completely filled
				if buyOrder.Filled.Cmp(buyOrder.Amount) == 0 {
					buyOrder.Status = "filled"
				}
				if sellOrder.Filled.Cmp(sellOrder.Amount) == 0 {
					sellOrder.Status = "filled"
				}
				
				// Calculate fee
				fee := new(big.Int).Div(new(big.Int).Mul(totalValue, dex.Fees.TradingFee), big.NewInt(10000))
				
				// Record trade
				trade := Trade{
					ID:        generateTradeID(),
					BuyerAddr: buyOrder.UserAddress,
					SellerAddr: sellOrder.UserAddress,
					AmountA:    tradeAmount,
					AmountB:    totalValue,
					Price:      tradePrice,
					Fee:        fee,
					TradeType:  "orderbook",
					Timestamp:  time.Now(),
				}
				
				dex.mutex.Lock()
				dex.Trades = append(dex.Trades, trade)
				dex.mutex.Unlock()
			}
		}
	}
}

// Helper functions for sorting orders
func (dex *DEX) sortBuyOrders(orderBook *OrderBook) {
	// Simple bubble sort for buy orders (highest price first)
	for i := 0; i < len(orderBook.BuyOrders)-1; i++ {
		for j := 0; j < len(orderBook.BuyOrders)-i-1; j++ {
			if orderBook.BuyOrders[j].Price.Cmp(orderBook.BuyOrders[j+1].Price) < 0 {
				orderBook.BuyOrders[j], orderBook.BuyOrders[j+1] = orderBook.BuyOrders[j+1], orderBook.BuyOrders[j]
			}
		}
	}
}

func (dex *DEX) sortSellOrders(orderBook *OrderBook) {
	// Simple bubble sort for sell orders (lowest price first)
	for i := 0; i < len(orderBook.SellOrders)-1; i++ {
		for j := 0; j < len(orderBook.SellOrders)-i-1; j++ {
			if orderBook.SellOrders[j].Price.Cmp(orderBook.SellOrders[j+1].Price) > 0 {
				orderBook.SellOrders[j], orderBook.SellOrders[j+1] = orderBook.SellOrders[j+1], orderBook.SellOrders[j]
			}
		}
	}
}

// Utility functions
func generateTradeID() string {
	return fmt.Sprintf("trade_%d", time.Now().UnixNano())
}

func generateOrderID() string {
	return fmt.Sprintf("order_%d", time.Now().UnixNano())
}

// GetPoolInfo returns information about a liquidity pool
func (dex *DEX) GetPoolInfo(poolID string) (*LiquidityPool, error) {
	dex.mutex.RLock()
	defer dex.mutex.RUnlock()
	
	pool, exists := dex.LiquidityPools[poolID]
	if !exists {
		return nil, errors.New("pool not found")
	}
	
	return pool, nil
}

// GetOrderBook returns the order book for a trading pair
func (dex *DEX) GetOrderBook(tradingPair string) (*OrderBook, error) {
	dex.mutex.RLock()
	defer dex.mutex.RUnlock()
	
	orderBook, exists := dex.OrderBooks[tradingPair]
	if !exists {
		return nil, errors.New("order book not found")
	}
	
	return orderBook, nil
}

// GetUserTrades returns all trades for a user
func (dex *DEX) GetUserTrades(userAddr string) []Trade {
	dex.mutex.RLock()
	defer dex.mutex.RUnlock()
	
	userTrades := make([]Trade, 0)
	for _, trade := range dex.Trades {
		if trade.BuyerAddr == userAddr || trade.SellerAddr == userAddr {
			userTrades = append(userTrades, trade)
		}
	}
	
	return userTrades
}

// GetDEXStats returns DEX statistics
func (dex *DEX) GetDEXStats() map[string]interface{} {
	dex.mutex.RLock()
	defer dex.mutex.RUnlock()
	
	stats := make(map[string]interface{})
	
	stats["name"] = dex.Name
	stats["liquidity_pools"] = len(dex.LiquidityPools)
	stats["order_books"] = len(dex.OrderBooks)
	stats["total_trades"] = len(dex.Trades)
	
	// Calculate total liquidity
	totalLiquidity := big.NewInt(0)
	for _, pool := range dex.LiquidityPools {
		// Simplified: just add reserve A values
		totalLiquidity.Add(totalLiquidity, pool.ReserveA)
	}
	stats["total_liquidity"] = totalLiquidity
	
	return stats
}