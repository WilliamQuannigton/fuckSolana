package examples

import (
	"context"
	"fmt"
	"log"
	"time"

	"solana-go-assignment/internal/config"
	"solana-go-assignment/pkg/events"
)

// RunSimpleEventDemo demonstrates simple event monitoring
func RunSimpleEventDemo() {
	_ = context.Background() // Context for future use

	// Get configuration
	cfg := config.GetDefaultConfig()
	fmt.Printf("🌐 Simple Event Monitor on %s network\n", cfg.Network)
	fmt.Printf("📡 RPC Endpoint: %s\n\n", cfg.RPCEndpoint)

	// Create simple subscriber (using RPC polling)
	subscriber, err := events.NewSimpleSubscriber(cfg.RPCEndpoint, cfg.Network)
	if err != nil {
		log.Fatalf("Failed to create subscriber: %v", err)
	}
	defer subscriber.Close()

	// Setup event handlers
	setupSimpleEventHandlers(subscriber)

	// Start polling for events
	fmt.Println("🚀 Starting event monitoring...")
	if err := subscriber.StartPolling(); err != nil {
		log.Fatalf("Failed to start polling: %v", err)
	}

	// Monitor some well-known accounts
	accounts := []struct {
		name    string
		address string
	}{
		{"System Program", "11111111111111111111111111111111"},
		{"Token Program", "TokenkegQfeZyiNwAJbNbGKPFXCWuBvf9Ss623VQ5DA"},
	}

	for _, acc := range accounts {
		fmt.Printf("👀 Monitoring account: %s (%s)\n", acc.name, acc.address[:8]+"...")
		if err := subscriber.MonitorAccount(acc.address); err != nil {
			log.Printf("Warning: Failed to monitor %s: %v", acc.name, err)
		}
	}

	fmt.Println("\n✅ Event monitoring active. Will run for 60 seconds...")

	// Run for 60 seconds then stop
	time.Sleep(60 * time.Second)

	// Show final statistics
	stats := subscriber.GetActiveMonitors()
	fmt.Printf("\n📊 Final Statistics:\n")
	for key, value := range stats {
		fmt.Printf("   %s: %v\n", key, value)
	}

	fmt.Println("\n🛑 Event monitoring demo completed!")
}

// setupSimpleEventHandlers configures event handlers
func setupSimpleEventHandlers(subscriber *events.SimpleSubscriber) {
	// Slot change handler
	subscriber.AddHandler(events.EventTypeSlotChange, func(event *events.Event) error {
		slotEvent := event.Data.(*events.SlotChangeEvent)
		fmt.Printf("🔄 [%s] New Slot: %d (Parent: %d)\n",
			event.Timestamp.Format("15:04:05"),
			slotEvent.Slot,
			slotEvent.Parent)
		return nil
	})

	// Account change handler
	subscriber.AddHandler(events.EventTypeAccountChange, func(event *events.Event) error {
		accEvent := event.Data.(*events.AccountChangeEvent)
		fmt.Printf("📊 [%s] Account Change: %s (Balance: %d lamports)\n",
			event.Timestamp.Format("15:04:05"),
			accEvent.Account[:8]+"...",
			accEvent.Lamports)
		return nil
	})

	// Signature event handler
	subscriber.AddHandler(events.EventTypeSignature, func(event *events.Event) error {
		sigEvent := event.Data.(*events.SignatureEvent)
		status := "✅ Confirmed"
		if sigData, ok := sigEvent.Value.(map[string]interface{}); ok {
			if _, hasError := sigData["error"]; hasError {
				status = "❌ Failed/Timeout"
			}
		}
		fmt.Printf("🔐 [%s] Transaction %s: %s\n",
			event.Timestamp.Format("15:04:05"),
			status,
			sigEvent.Signature[:8]+"...")
		return nil
	})
}
