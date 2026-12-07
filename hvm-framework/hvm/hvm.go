// Package hvm — HashBurst Virtual Machine (standalone runtime)
//
// Minimal HVM service for use alongside the hashburst/blockchain production node.
// Exposes a REST API for deploying and querying HBT-20 and HBT-721 contracts.
// No external dependencies — stdlib only.
package hvm

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync"
)

// Version is the canonical release version of the standalone HVM Framework runtime.
const Version = "2.0.0"

// Contract represents a deployed smart contract.
type Contract struct {
	Address string                 `json:"address"`
	Type    string                 `json:"type"` // "HBT-20" | "HBT-721"
	Owner   string                 `json:"owner"`
	Name    string                 `json:"name"`
	Symbol  string                 `json:"symbol"`
	State   map[string]interface{} `json:"state"`
}

// HVM is the HashBurst Virtual Machine.
type HVM struct {
	contracts map[string]*Contract
	mu        sync.RWMutex
	port      int
}

// New creates a new HVM instance.
func New(port int) *HVM {
	return &HVM{contracts: make(map[string]*Contract), port: port}
}

// Start starts the HVM HTTP API server.
func (h *HVM) Start() {
	mux := http.NewServeMux()

	mux.HandleFunc("/health", h.handleHealth)
	mux.HandleFunc("/api/contracts", h.handleContracts)
	mux.HandleFunc("/api/contracts/", h.handleContractByAddress)

	addr := fmt.Sprintf("0.0.0.0:%d", h.port)
	log.Printf("HVM listening on %s", addr)
	log.Fatal(http.ListenAndServe(addr, mux))
}

func (h *HVM) handleHealth(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == "/favicon.ico" {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	h.mu.RLock()
	count := len(h.contracts)
	h.mu.RUnlock()
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status":    "ok",
		"contracts": count,
		"version":   Version,
	})
}

func (h *HVM) handleContracts(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	switch r.Method {
	case http.MethodGet:
		h.mu.RLock()
		contracts := make([]*Contract, 0, len(h.contracts))
		for _, c := range h.contracts {
			contracts = append(contracts, c)
		}
		h.mu.RUnlock()
		json.NewEncoder(w).Encode(contracts)

	case http.MethodPost:
		var c Contract
		if err := json.NewDecoder(r.Body).Decode(&c); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if c.Type != "HBT-20" && c.Type != "HBT-721" {
			http.Error(w, `{"error":"type must be HBT-20 or HBT-721"}`,
				http.StatusBadRequest)
			return
		}

		h.mu.Lock()
		c.Address = fmt.Sprintf("0x%04x%04x", len(h.contracts)+1, h.port)
		if c.State == nil {
			c.State = map[string]interface{}{}
		}
		h.contracts[c.Address] = &c
		h.mu.Unlock()

		log.Printf("Contract deployed: %s (%s) owner=%s", c.Address, c.Type, c.Owner)
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(c)

	default:
		http.Error(w, `{"error":"method not allowed"}`, http.StatusMethodNotAllowed)
	}
}

func (h *HVM) handleContractByAddress(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	addr := r.URL.Path[len("/api/contracts/"):]
	if addr == "" {
		http.Error(w, `{"error":"address required"}`, http.StatusBadRequest)
		return
	}
	h.mu.RLock()
	c, ok := h.contracts[addr]
	h.mu.RUnlock()
	if !ok {
		http.Error(w, `{"error":"contract not found"}`, http.StatusNotFound)
		return
	}
	json.NewEncoder(w).Encode(c)
}
