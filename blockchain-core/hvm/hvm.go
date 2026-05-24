package hvm

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"math/big"
	"strings"
	"time"
)

// HVM - Hashburst Virtual Machine
type HVM struct {
	Contracts map[string]*SmartContract
	GasLimit  uint64
	GasPrice  *big.Int
	State     map[string]interface{}
}

// SmartContract represents a deployed smart contract
type SmartContract struct {
	Address     string                 `json:"address"`
	Creator     string                 `json:"creator"`
	Bytecode    string                 `json:"bytecode"`
	ABI         string                 `json:"abi"`
	State       map[string]interface{} `json:"state"`
	Balance     *big.Int               `json:"balance"`
	CreatedAt   time.Time              `json:"created_at"`
	TokenType   string                 `json:"token_type"` // HBT-20, HBT-721, or empty
}

// Contract execution context
type ExecutionContext struct {
	Sender     string
	Value      *big.Int
	GasLimit   uint64
	GasUsed    uint64
	BlockTime  time.Time
	Contract   *SmartContract
}

// Token standards interface
type TokenStandard interface {
	Transfer(from, to string, amount *big.Int) error
	BalanceOf(owner string) *big.Int
	TotalSupply() *big.Int
}

// HBT-20 Token (Fungible Token Standard)
type HBT20Token struct {
	Name        string               `json:"name"`
	Symbol      string               `json:"symbol"`
	Decimals    uint8                `json:"decimals"`
	TotalSupply *big.Int             `json:"total_supply"`
	Balances    map[string]*big.Int  `json:"balances"`
	Allowances  map[string]map[string]*big.Int `json:"allowances"`
	Owner       string               `json:"owner"`
}

// HBT-721 Token (Non-Fungible Token Standard)
type HBT721Token struct {
	Name            string            `json:"name"`
	Symbol          string            `json:"symbol"`
	TokenURIs       map[string]string `json:"token_uris"`
	TokenOwners     map[string]string `json:"token_owners"`
	TokenApprovals  map[string]string `json:"token_approvals"`
	OperatorApprovals map[string]map[string]bool `json:"operator_approvals"`
	TokenCounter    *big.Int          `json:"token_counter"`
	Owner           string            `json:"owner"`
}

// NewHVM creates a new Hashburst Virtual Machine instance
func NewHVM() *HVM {
	return &HVM{
		Contracts: make(map[string]*SmartContract),
		GasLimit:  1000000,
		GasPrice:  big.NewInt(1000000000), // 1 Gwei equivalent
		State:     make(map[string]interface{}),
	}
}

// DeployContract deploys a new smart contract to the HVM
func (hvm *HVM) DeployContract(creator, bytecode, abi string, tokenType string) (*SmartContract, error) {
	// Generate contract address
	address := hvm.generateContractAddress(creator, bytecode)
	
	contract := &SmartContract{
		Address:   address,
		Creator:   creator,
		Bytecode:  bytecode,
		ABI:       abi,
		State:     make(map[string]interface{}),
		Balance:   big.NewInt(0),
		CreatedAt: time.Now(),
		TokenType: tokenType,
	}
	
	// Initialize token state based on type
	if tokenType == "HBT-20" {
		token := &HBT20Token{
			Name:        "Hashburst Token",
			Symbol:      "HBT",
			Decimals:    18,
			TotalSupply: big.NewInt(0),
			Balances:    make(map[string]*big.Int),
			Allowances:  make(map[string]map[string]*big.Int),
			Owner:       creator,
		}
		contract.State["token"] = token
	} else if tokenType == "HBT-721" {
		token := &HBT721Token{
			Name:              "Hashburst NFT",
			Symbol:            "HBNFT",
			TokenURIs:         make(map[string]string),
			TokenOwners:       make(map[string]string),
			TokenApprovals:    make(map[string]string),
			OperatorApprovals: make(map[string]map[string]bool),
			TokenCounter:      big.NewInt(0),
			Owner:             creator,
		}
		contract.State["token"] = token
	}
	
	hvm.Contracts[address] = contract
	return contract, nil
}

// CallContract executes a function on a deployed smart contract
func (hvm *HVM) CallContract(contractAddress, method string, args ...interface{}) (interface{}, error) {
	contract, exists := hvm.Contracts[contractAddress]
	if !exists {
		return nil, errors.New("contract not found")
	}
	
	ctx := &ExecutionContext{
		Contract:  contract,
		GasLimit:  hvm.GasLimit,
		GasUsed:   0,
		BlockTime: time.Now(),
	}
	
	// Route to appropriate token method
	if contract.TokenType == "HBT-20" {
		return hvm.executeHBT20Method(ctx, method, args...)
	} else if contract.TokenType == "HBT-721" {
		return hvm.executeHBT721Method(ctx, method, args...)
	}
	
	// Generic contract execution
	return hvm.executeGenericMethod(ctx, method, args...)
}

// HBT-20 Token Methods
func (hvm *HVM) executeHBT20Method(ctx *ExecutionContext, method string, args ...interface{}) (interface{}, error) {
	tokenData, ok := ctx.Contract.State["token"].(*HBT20Token)
	if !ok {
		return nil, errors.New("invalid HBT-20 token state")
	}
	
	switch method {
	case "mint":
		if len(args) < 2 {
			return nil, errors.New("mint requires recipient and amount")
		}
		recipient := args[0].(string)
		amount := args[1].(*big.Int)
		
		if tokenData.Balances[recipient] == nil {
			tokenData.Balances[recipient] = big.NewInt(0)
		}
		tokenData.Balances[recipient].Add(tokenData.Balances[recipient], amount)
		tokenData.TotalSupply.Add(tokenData.TotalSupply, amount)
		
		return fmt.Sprintf("Minted %s tokens to %s", amount.String(), recipient), nil
		
	case "transfer":
		if len(args) < 3 {
			return nil, errors.New("transfer requires from, to, and amount")
		}
		from := args[0].(string)
		to := args[1].(string)
		amount := args[2].(*big.Int)
		
		if tokenData.Balances[from] == nil || tokenData.Balances[from].Cmp(amount) < 0 {
			return nil, errors.New("insufficient balance")
		}
		
		if tokenData.Balances[to] == nil {
			tokenData.Balances[to] = big.NewInt(0)
		}
		
		tokenData.Balances[from].Sub(tokenData.Balances[from], amount)
		tokenData.Balances[to].Add(tokenData.Balances[to], amount)
		
		return fmt.Sprintf("Transferred %s tokens from %s to %s", amount.String(), from, to), nil
		
	case "balanceOf":
		if len(args) < 1 {
			return nil, errors.New("balanceOf requires account address")
		}
		account := args[0].(string)
		balance := tokenData.Balances[account]
		if balance == nil {
			balance = big.NewInt(0)
		}
		return balance, nil
		
	case "totalSupply":
		return tokenData.TotalSupply, nil
		
	default:
		return nil, fmt.Errorf("unknown HBT-20 method: %s", method)
	}
}

// HBT-721 Token Methods  
func (hvm *HVM) executeHBT721Method(ctx *ExecutionContext, method string, args ...interface{}) (interface{}, error) {
	tokenData, ok := ctx.Contract.State["token"].(*HBT721Token)
	if !ok {
		return nil, errors.New("invalid HBT-721 token state")
	}
	
	switch method {
	case "mint":
		if len(args) < 2 {
			return nil, errors.New("mint requires recipient and tokenURI")
		}
		recipient := args[0].(string)
		tokenURI := args[1].(string)
		
		tokenData.TokenCounter.Add(tokenData.TokenCounter, big.NewInt(1))
		tokenId := tokenData.TokenCounter.String()
		
		tokenData.TokenOwners[tokenId] = recipient
		tokenData.TokenURIs[tokenId] = tokenURI
		
		return fmt.Sprintf("Minted NFT #%s to %s", tokenId, recipient), nil
		
	case "transfer":
		if len(args) < 3 {
			return nil, errors.New("transfer requires from, to, and tokenId")
		}
		from := args[0].(string)
		to := args[1].(string) 
		tokenId := args[2].(string)
		
		if tokenData.TokenOwners[tokenId] != from {
			return nil, errors.New("not owner of token")
		}
		
		tokenData.TokenOwners[tokenId] = to
		delete(tokenData.TokenApprovals, tokenId)
		
		return fmt.Sprintf("Transferred NFT #%s from %s to %s", tokenId, from, to), nil
		
	case "ownerOf":
		if len(args) < 1 {
			return nil, errors.New("ownerOf requires tokenId")
		}
		tokenId := args[0].(string)
		owner := tokenData.TokenOwners[tokenId]
		if owner == "" {
			return nil, errors.New("token does not exist")
		}
		return owner, nil
		
	case "tokenURI":
		if len(args) < 1 {
			return nil, errors.New("tokenURI requires tokenId")
		}
		tokenId := args[0].(string)
		return tokenData.TokenURIs[tokenId], nil
		
	default:
		return nil, fmt.Errorf("unknown HBT-721 method: %s", method)
	}
}

// Generic contract method execution
func (hvm *HVM) executeGenericMethod(ctx *ExecutionContext, method string, args ...interface{}) (interface{}, error) {
	// Implement generic contract logic here
	return fmt.Sprintf("Executed %s with args %v", method, args), nil
}

// Generate a deterministic contract address
func (hvm *HVM) generateContractAddress(creator, bytecode string) string {
	data := creator + bytecode + fmt.Sprintf("%d", time.Now().UnixNano())
	hash := sha256.Sum256([]byte(data))
	return "0x" + hex.EncodeToString(hash[:20])
}

// GetContract returns a contract by address
func (hvm *HVM) GetContract(address string) (*SmartContract, error) {
	contract, exists := hvm.Contracts[address]
	if !exists {
		return nil, errors.New("contract not found")
	}
	return contract, nil
}

// ListContracts returns all deployed contracts
func (hvm *HVM) ListContracts() map[string]*SmartContract {
	return hvm.Contracts
}

// Cross-chain compatibility methods
func (hvm *HVM) GenerateERCBytecode(tokenType string, name, symbol string) string {
	// Generate ERC-20/721 compatible bytecode
	if tokenType == "HBT-20" {
		return hvm.generateERC20Bytecode(name, symbol)
	} else if tokenType == "HBT-721" {
		return hvm.generateERC721Bytecode(name, symbol)
	}
	return ""
}

func (hvm *HVM) generateERC20Bytecode(name, symbol string) string {
	// Simplified ERC-20 bytecode generation
	template := `pragma solidity ^0.8.0;
contract %s {
    string public name = "%s";
    string public symbol = "%s";
    uint8 public decimals = 18;
    uint256 public totalSupply;
    mapping(address => uint256) public balanceOf;
    mapping(address => mapping(address => uint256)) public allowance;
    
    event Transfer(address indexed from, address indexed to, uint256 value);
    event Approval(address indexed owner, address indexed spender, uint256 value);
    
    function transfer(address to, uint256 value) public returns (bool) {
        require(balanceOf[msg.sender] >= value);
        balanceOf[msg.sender] -= value;
        balanceOf[to] += value;
        emit Transfer(msg.sender, to, value);
        return true;
    }
    
    function approve(address spender, uint256 value) public returns (bool) {
        allowance[msg.sender][spender] = value;
        emit Approval(msg.sender, spender, value);
        return true;
    }
}`
	return fmt.Sprintf(template, strings.ReplaceAll(name, " ", ""), name, symbol)
}

func (hvm *HVM) generateERC721Bytecode(name, symbol string) string {
	// Simplified ERC-721 bytecode generation  
	template := `pragma solidity ^0.8.0;
import "@openzeppelin/contracts/token/ERC721/ERC721.sol";

contract %s is ERC721 {
    uint256 private _tokenCounter;
    
    constructor() ERC721("%s", "%s") {}
    
    function mint(address to, string memory tokenURI) public returns (uint256) {
        _tokenCounter++;
        uint256 tokenId = _tokenCounter;
        _mint(to, tokenId);
        _setTokenURI(tokenId, tokenURI);
        return tokenId;
    }
}`
	return fmt.Sprintf(template, strings.ReplaceAll(name, " ", ""), name, symbol)
}