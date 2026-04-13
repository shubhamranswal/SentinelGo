package audit

import (
	"crypto/sha256"
	"encoding/hex"
	"sync"
	"time"
)

type Entry struct {
	Timestamp time.Time `json:"timestamp"`
	Role      string    `json:"role"`
	Action    string    `json:"action"`
	Decision  string    `json:"decision"`
	PrevHash  string    `json:"prev_hash"`
	Hash      string    `json:"hash"`
}

type Logger struct {
	mu      sync.Mutex
	entries []Entry
}

func New() *Logger {
	return &Logger{}
}

func (l *Logger) Append(role, action, decision string) Entry {
	l.mu.Lock()
	defer l.mu.Unlock()

	var prevHash string
	if len(l.entries) > 0 {
		prevHash = l.entries[len(l.entries)-1].Hash
	}

	timestamp := time.Now().UTC()
	payload := prevHash + role + action + decision + timestamp.String()

	hashBytes := sha256.Sum256([]byte(payload))
	hash := hex.EncodeToString(hashBytes[:])

	entry := Entry{
		Timestamp: timestamp,
		Role:      role,
		Action:    action,
		Decision:  decision,
		PrevHash:  prevHash,
		Hash:      hash,
	}

	l.entries = append(l.entries, entry)
	return entry
}

func (l *Logger) All() []Entry {
	l.mu.Lock()
	defer l.mu.Unlock()

	// Return a copy to preserve immutability
	cpy := make([]Entry, len(l.entries))
	copy(cpy, l.entries)
	return cpy
}

func (l *Logger) Verify() bool {
	l.mu.Lock()
	defer l.mu.Unlock()

	for i := 1; i < len(l.entries); i++ {
		prev := l.entries[i-1]
		curr := l.entries[i]

		payload := prev.Hash + curr.Role + curr.Action +
			curr.Decision + curr.Timestamp.String()

		expected := sha256.Sum256([]byte(payload))
		if curr.Hash != hex.EncodeToString(expected[:]) {
			return false
		}
	}
	return true
}
