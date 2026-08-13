package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/google/uuid"
)

// AgentAction represents an intent or action an agent wants to perform.
type AgentAction struct {
	AgentID    string      `json:"agentId"`
	ActionType string      `json:"actionType"` // e.g., "web_search", "file_write", "api_call"
	Payload    interface{} `json:"payload"`    // Arbitrary data for the action
}

// LogEntry represents a single, approved agent action recorded in the chain.
type LogEntry struct {
	ID        string      `json:"id"`
	Timestamp time.Time   `json:"timestamp"`
	AgentAction AgentAction `json:"agentAction"`
	PrevHash  string      `json:"prevHash"` // Hash of the previous log entry
	Hash      string      `json:"hash"`     // Hash of this log entry (including prevHash)
}

// Global state for the log chain and its mutex
var (
	logChain []LogEntry
	chainMu  sync.Mutex
)

// calculateHash generates a SHA256 hash for a LogEntry.
// It includes ID, Timestamp, AgentAction (marshaled JSON), and PrevHash to ensure tamper-evidence.
func calculateHash(entry LogEntry) (string, error) {
	entryBytes, err := json.Marshal(struct {
		ID        string      `json:"id"`
		Timestamp time.Time   `json:"timestamp"`
		AgentAction AgentAction `json:"agentAction"`
		PrevHash  string      `json:"prevHash"`
	}{
		ID:        entry.ID,
		Timestamp: entry.Timestamp,
		AgentAction: entry.AgentAction,
		PrevHash:  entry.PrevHash,
	})
	if err != nil {
		return "", fmt.Errorf("failed to marshal log entry for hashing: %w", err)
	}
	hash := sha256.Sum256(entryBytes)
	return hex.EncodeToString(hash[:]), nil
}

// appendToLogChain appends a new, approved action to the tamper-evident log chain.
func appendToLogChain(action AgentAction) (string, error) {
	chainMu.Lock()
	defer chainMu.Unlock()

	newEntry := LogEntry{
		ID:        uuid.New().String(),
		Timestamp: time.Now().UTC(),
		AgentAction: action,
		PrevHash:  "", // Will be set to the hash of the last entry
	}

	if len(logChain) > 0 {
		newEntry.PrevHash = logChain[len(logChain)-1].Hash
	}

	hash, err := calculateHash(newEntry)
	if err != nil {
		return "", fmt.Errorf("failed to calculate hash for new log entry: %w", err)
	}
	newEntry.Hash = hash

	logChain = append(logChain, newEntry)
	log.Printf("Appended new log entry (ID: %s, Hash: %s)", newEntry.ID, newEntry.Hash)
	return newEntry.Hash, nil
}

// executeHandler processes agent action requests.
func executeHandler(w http.ResponseWriter, r *http.Request) {
	var action AgentAction
	if err := json.NewDecoder(r.Body).Decode(&action); err != nil {
		http.Error(w, fmt.Sprintf("Invalid request body: %v", err), http.StatusBadRequest)
		return
	}

	// 1. Policy Enforcement
	policyResult := EnforcePolicy(action)
	if !policyResult.Approved {
		log.Printf("Action denied for agent %s: %s", action.AgentID, policyResult.Reason)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusForbidden)
		json.NewEncoder(w).Encode(map[string]string{
			"status": "denied",
			"reason": policyResult.Reason,
		})
		return
	}

	// 2. Log Approved Action
	logEntryHash, err := appendToLogChain(action)
	if err != nil {
		log.Printf("Failed to append to log chain for agent %s: %v", action.AgentID, err)
		http.Error(w, "Failed to log action", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{
		"status":        "approved",
		"logEntryHash": logEntryHash,
	})
	log.Printf("Action approved and logged for agent %s (Hash: %s)", action.AgentID, logEntryHash)
}

// getLogHandler returns the entire tamper-evident log chain.
func getLogHandler(w http.ResponseWriter, r *http.Request) {
	chainMu.Lock()
	defer chainMu.Unlock()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(logChain)
}

func main() {
	r := chi.NewRouter()

	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	r.Post("/execute", executeHandler)
	r.Get("/log", getLogHandler)

	log.Println("Agent Safety Proxy service starting on :8080")
	http.ListenAndServe(":8080", r)
}
