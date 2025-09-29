package events

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/gagliardetto/solana-go"
	"github.com/gagliardetto/solana-go/rpc"
)

// EventType defines the type of blockchain event
type EventType string

const (
	EventTypeTransaction   EventType = "transaction"
	EventTypeAccountChange EventType = "account_change"
	EventTypeSlotChange    EventType = "slot_change"
	EventTypeProgramLog    EventType = "program_log"
	EventTypeSignature     EventType = "signature"
)

// Event represents a blockchain event
type Event struct {
	Type      EventType   `json:"type"`
	Timestamp time.Time   `json:"timestamp"`
	Data      interface{} `json:"data"`
	Slot      uint64      `json:"slot,omitempty"`
	Signature string      `json:"signature,omitempty"`
}

// TransactionEvent contains transaction-specific data
type TransactionEvent struct {
	Signature   string               `json:"signature"`
	Slot        uint64               `json:"slot"`
	BlockTime   *int64               `json:"block_time"`
	Transaction *solana.Transaction  `json:"transaction"`
	Meta        *rpc.TransactionMeta `json:"meta"`
	Accounts    []string             `json:"accounts"`
}

// AccountChangeEvent contains account change data
type AccountChangeEvent struct {
	Account    string `json:"account"`
	Data       []byte `json:"data"`
	Executable bool   `json:"executable"`
	Lamports   uint64 `json:"lamports"`
	Owner      string `json:"owner"`
	RentEpoch  uint64 `json:"rent_epoch"`
}

// SlotChangeEvent contains slot update information
type SlotChangeEvent struct {
	Slot   uint64 `json:"slot"`
	Parent uint64 `json:"parent"`
	Root   uint64 `json:"root"`
}

// SignatureEvent contains signature status information
type SignatureEvent struct {
	Signature string      `json:"signature"`
	Value     interface{} `json:"value"`
}

// EventHandler defines the callback function for handling events
type EventHandler func(event *Event) error

// SimpleSubscriber provides basic event subscription using RPC polling
type SimpleSubscriber struct {
	rpcClient   *rpc.Client
	ctx         context.Context
	cancel      context.CancelFunc
	handlers    map[EventType][]EventHandler
	handlersMux sync.RWMutex
	network     string

	// Polling configuration
	pollInterval time.Duration
	lastSlot     uint64
}

// NewSimpleSubscriber creates a new simple event subscriber using RPC polling
func NewSimpleSubscriber(rpcEndpoint, network string) (*SimpleSubscriber, error) {
	ctx, cancel := context.WithCancel(context.Background())

	rpcClient := rpc.New(rpcEndpoint)

	return &SimpleSubscriber{
		rpcClient:    rpcClient,
		ctx:          ctx,
		cancel:       cancel,
		handlers:     make(map[EventType][]EventHandler),
		network:      network,
		pollInterval: 2 * time.Second, // Poll every 2 seconds
	}, nil
}

// AddHandler adds an event handler for specific event type
func (s *SimpleSubscriber) AddHandler(eventType EventType, handler EventHandler) {
	s.handlersMux.Lock()
	defer s.handlersMux.Unlock()

	s.handlers[eventType] = append(s.handlers[eventType], handler)
}

// RemoveHandlers removes all handlers for specific event type
func (s *SimpleSubscriber) RemoveHandlers(eventType EventType) {
	s.handlersMux.Lock()
	defer s.handlersMux.Unlock()

	delete(s.handlers, eventType)
}

// StartPolling starts polling for slot changes and events
func (s *SimpleSubscriber) StartPolling() error {
	// Get initial slot
	initialSlot, err := s.rpcClient.GetSlot(s.ctx, rpc.CommitmentFinalized)
	if err != nil {
		return fmt.Errorf("failed to get initial slot: %w", err)
	}
	s.lastSlot = initialSlot

	// Start polling goroutine
	go s.pollLoop()

	return nil
}

// pollLoop continuously polls for new slots
func (s *SimpleSubscriber) pollLoop() {
	ticker := time.NewTicker(s.pollInterval)
	defer ticker.Stop()

	for {
		select {
		case <-s.ctx.Done():
			return
		case <-ticker.C:
			s.checkForNewSlots()
		}
	}
}

// checkForNewSlots checks for new slots and publishes slot change events
func (s *SimpleSubscriber) checkForNewSlots() {
	currentSlot, err := s.rpcClient.GetSlot(s.ctx, rpc.CommitmentFinalized)
	if err != nil {
		log.Printf("Failed to get current slot: %v", err)
		return
	}

	if currentSlot > s.lastSlot {
		// New slot detected
		event := &Event{
			Type:      EventTypeSlotChange,
			Timestamp: time.Now(),
			Slot:      currentSlot,
			Data: &SlotChangeEvent{
				Slot:   currentSlot,
				Parent: s.lastSlot,
				Root:   s.lastSlot - 1, // Simplified
			},
		}

		s.publishEvent(event)
		s.lastSlot = currentSlot
	}
}

// MonitorAccount polls for account changes
func (s *SimpleSubscriber) MonitorAccount(account string) error {
	pubkey, err := solana.PublicKeyFromBase58(account)
	if err != nil {
		return fmt.Errorf("invalid account address: %w", err)
	}

	go s.accountMonitorLoop(pubkey, account)
	return nil
}

// accountMonitorLoop continuously monitors an account for changes
func (s *SimpleSubscriber) accountMonitorLoop(pubkey solana.PublicKey, address string) {
	ticker := time.NewTicker(s.pollInterval)
	defer ticker.Stop()

	var lastBalance uint64

	for {
		select {
		case <-s.ctx.Done():
			return
		case <-ticker.C:
			// Get current account info
			accountInfo, err := s.rpcClient.GetAccountInfo(s.ctx, pubkey)
			if err != nil {
				continue // Skip errors, account might not exist
			}

			if accountInfo.Value == nil {
				continue
			}

			currentBalance := accountInfo.Value.Lamports
			if currentBalance != lastBalance {
				// Balance changed
				event := &Event{
					Type:      EventTypeAccountChange,
					Timestamp: time.Now(),
					Data: &AccountChangeEvent{
						Account:    address,
						Data:       accountInfo.Value.Data.GetBinary(),
						Executable: accountInfo.Value.Executable,
						Lamports:   currentBalance,
						Owner:      accountInfo.Value.Owner.String(),
						RentEpoch:  accountInfo.Value.RentEpoch.Uint64(),
					},
				}

				s.publishEvent(event)
				lastBalance = currentBalance
			}
		}
	}
}

// MonitorTransaction polls for transaction confirmation
func (s *SimpleSubscriber) MonitorTransaction(signature string) error {
	sig, err := solana.SignatureFromBase58(signature)
	if err != nil {
		return fmt.Errorf("invalid signature: %w", err)
	}

	go s.transactionMonitorLoop(sig, signature)
	return nil
}

// transactionMonitorLoop monitors transaction status
func (s *SimpleSubscriber) transactionMonitorLoop(sig solana.Signature, signature string) {
	ticker := time.NewTicker(time.Second) // Check every second for transactions
	defer ticker.Stop()

	timeout := time.After(60 * time.Second) // Timeout after 60 seconds

	for {
		select {
		case <-s.ctx.Done():
			return
		case <-timeout:
			// Transaction timeout
			event := &Event{
				Type:      EventTypeSignature,
				Timestamp: time.Now(),
				Signature: signature,
				Data: &SignatureEvent{
					Signature: signature,
					Value:     map[string]interface{}{"error": "timeout"},
				},
			}
			s.publishEvent(event)
			return
		case <-ticker.C:
			// Check transaction status
			statuses, err := s.rpcClient.GetSignatureStatuses(s.ctx, true, sig)
			if err != nil {
				continue
			}

			if len(statuses.Value) > 0 && statuses.Value[0] != nil {
				status := statuses.Value[0]

				event := &Event{
					Type:      EventTypeSignature,
					Timestamp: time.Now(),
					Signature: signature,
					Data: &SignatureEvent{
						Signature: signature,
						Value:     status,
					},
				}

				s.publishEvent(event)
				return // Transaction confirmed or failed
			}
		}
	}
}

// publishEvent sends event to all registered handlers
func (s *SimpleSubscriber) publishEvent(event *Event) {
	s.handlersMux.RLock()
	handlers := s.handlers[event.Type]
	s.handlersMux.RUnlock()

	// Execute handlers concurrently
	var wg sync.WaitGroup
	for _, handler := range handlers {
		wg.Add(1)
		go func(h EventHandler) {
			defer wg.Done()
			if err := h(event); err != nil {
				log.Printf("Event handler error: %v", err)
			}
		}(handler)
	}
	wg.Wait()
}

// GetActiveMonitors returns information about active monitoring
func (s *SimpleSubscriber) GetActiveMonitors() map[string]interface{} {
	return map[string]interface{}{
		"network":       s.network,
		"poll_interval": s.pollInterval,
		"last_slot":     s.lastSlot,
		"active":        s.ctx.Err() == nil,
	}
}

// Close gracefully shuts down the subscriber
func (s *SimpleSubscriber) Close() error {
	s.cancel()
	return nil
}

// GetNetwork returns the current network
func (s *SimpleSubscriber) GetNetwork() string {
	return s.network
}

// SetPollInterval sets the polling interval
func (s *SimpleSubscriber) SetPollInterval(interval time.Duration) {
	s.pollInterval = interval
}
