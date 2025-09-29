package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"solana-go-assignment/examples"
	"solana-go-assignment/internal/config"
	"solana-go-assignment/pkg/chain"
	"solana-go-assignment/pkg/events"
)

// Application represents the main application
type Application struct {
	client     *chain.Client
	subscriber *events.SimpleSubscriber
	config     *config.Config
}

// NewApplication creates a new application instance
func NewApplication(cfg *config.Config) (*Application, error) {
	// Create chain client
	client, err := chain.NewClient(cfg.RPCEndpoint, cfg.WSEndpoint, cfg.Network)
	if err != nil {
		return nil, fmt.Errorf("failed to create chain client: %w", err)
	}

	// Create simple event subscriber (using RPC polling)
	subscriber, err := events.NewSimpleSubscriber(cfg.RPCEndpoint, cfg.Network)
	if err != nil {
		client.Close()
		return nil, fmt.Errorf("failed to create event subscriber: %w", err)
	}

	return &Application{
		client:     client,
		subscriber: subscriber,
		config:     cfg,
	}, nil
}

// Start starts the application
func (app *Application) Start(ctx context.Context) error {
	fmt.Printf("🚀 Starting Solana-Go Assignment Application\n")
	fmt.Printf("🌐 Network: %s\n", app.config.Network)
	fmt.Printf("📡 RPC: %s\n", app.config.RPCEndpoint)
	fmt.Printf("🔌 WebSocket: %s\n", app.config.WSEndpoint)
	fmt.Println()

	// Setup event handlers
	app.setupEventHandlers()

	// Subscribe to events (using simple subscriber)
	if err := app.setupSimpleSubscriptions(); err != nil {
		return fmt.Errorf("failed to setup subscriptions: %w", err)
	}

	// Demo basic chain operations
	if err := app.demoChainOperations(ctx); err != nil {
		log.Printf("Chain operations demo error: %v", err)
	}

	// Run example demos
	go func() {
		time.Sleep(5 * time.Second) // Wait a bit before running demos
		fmt.Println("\n🎯 Running example demos...")
		examples.RunSimpleEventDemo()
		examples.RunSimpleSwapDemo()
	}()

	fmt.Println("✅ Application started successfully. Press Ctrl+C to exit.")

	// Keep the application running
	<-ctx.Done()
	return ctx.Err()
}

// setupEventHandlers configures event handlers
func (app *Application) setupEventHandlers() {
	// Slot change handler
	app.subscriber.AddHandler(events.EventTypeSlotChange, func(event *events.Event) error {
		slotEvent := event.Data.(*events.SlotChangeEvent)
		fmt.Printf("🔄 [%s] New Slot: %d\n",
			event.Timestamp.Format("15:04:05"),
			slotEvent.Slot)
		return nil
	})

	// Account change handler
	app.subscriber.AddHandler(events.EventTypeAccountChange, func(event *events.Event) error {
		accEvent := event.Data.(*events.AccountChangeEvent)
		fmt.Printf("📊 [%s] Account Change: %s (Balance: %d lamports)\n",
			event.Timestamp.Format("15:04:05"),
			accEvent.Account[:8]+"...",
			accEvent.Lamports)
		return nil
	})

	// Signature event handler
	app.subscriber.AddHandler(events.EventTypeSignature, func(event *events.Event) error {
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

// setupSimpleSubscriptions sets up simple event subscriptions
func (app *Application) setupSimpleSubscriptions() error {
	fmt.Println("📡 Setting up event subscriptions...")

	// Start polling for slot changes
	if err := app.subscriber.StartPolling(); err != nil {
		return fmt.Errorf("failed to start polling: %w", err)
	}
	fmt.Println("   ✅ Started slot polling")

	// Subscribe to well-known program changes
	programs := map[string]string{
		"System Program": "11111111111111111111111111111111",
		"Token Program":  "TokenkegQfeZyiNwAJbNbGKPFXCWuBvf9Ss623VQ5DA",
	}

	for name, programID := range programs {
		if err := app.subscriber.MonitorAccount(programID); err != nil {
			log.Printf("Warning: Failed to monitor %s: %v", name, err)
		} else {
			fmt.Printf("   ✅ Monitoring %s\n", name)
		}
	}

	return nil
}

// demoChainOperations demonstrates basic chain operations
func (app *Application) demoChainOperations(ctx context.Context) error {
	fmt.Println("🔗 Running chain operations demo...")

	// Get current slot
	slot, err := app.client.GetSlot(ctx)
	if err != nil {
		return fmt.Errorf("failed to get slot: %w", err)
	}
	fmt.Printf("   Current Slot: %d\n", slot)

	// Get latest blockhash
	blockInfo, err := app.client.GetLatestBlockhash(ctx)
	if err != nil {
		return fmt.Errorf("failed to get blockhash: %w", err)
	}
	fmt.Printf("   Latest Blockhash: %s\n", blockInfo.Blockhash[:8]+"...")

	// Check some well-known account balances
	accounts := []struct {
		name    string
		address string
	}{
		{"System Program", "11111111111111111111111111111111"},
		{"Token Program", "TokenkegQfeZyiNwAJbNbGKPFXCWuBvf9Ss623VQ5DA"},
	}

	for _, acc := range accounts {
		accountInfo, err := app.client.GetAccountBalance(ctx, acc.address)
		if err != nil {
			log.Printf("   Warning: Failed to get %s balance: %v", acc.name, err)
			continue
		}
		fmt.Printf("   %s Balance: %.9f SOL\n", acc.name, accountInfo.BalanceSOL)
	}

	fmt.Println("   ✅ Chain operations demo completed")
	return nil
}

// Close gracefully closes the application
func (app *Application) Close() error {
	fmt.Println("🔄 Closing application...")

	if app.subscriber != nil {
		app.subscriber.Close()
	}

	if app.client != nil {
		app.client.Close()
	}

	fmt.Println("✅ Application closed")
	return nil
}

func main() {
	// Parse command line flags
	var (
		network = flag.String("network", "devnet", "Solana network (mainnet/testnet/devnet)")
		rpc     = flag.String("rpc", "", "Custom RPC endpoint")
		ws      = flag.String("ws", "", "Custom WebSocket endpoint")
	)
	flag.Parse()

	// Get configuration
	var cfg *config.Config
	if *rpc != "" && *ws != "" {
		cfg = &config.Config{
			RPCEndpoint: *rpc,
			WSEndpoint:  *ws,
			Network:     *network,
		}
	} else {
		networkConfig := config.GetNetworkConfig(*network)
		cfg = &config.Config{
			RPCEndpoint: networkConfig.RPC,
			WSEndpoint:  networkConfig.WS,
			Network:     *network,
		}
	}

	// Create application
	app, err := NewApplication(cfg)
	if err != nil {
		log.Fatalf("Failed to create application: %v", err)
	}
	defer app.Close()

	// Setup graceful shutdown
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Handle interrupt signals
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	// Start application
	done := make(chan error, 1)
	go func() {
		done <- app.Start(ctx)
	}()

	// Wait for completion or signal
	select {
	case <-sigChan:
		fmt.Println("\n📡 Received shutdown signal...")
		cancel()

		// Wait for graceful shutdown with timeout
		select {
		case <-done:
			fmt.Println("✅ Application stopped gracefully")
		case <-time.After(5 * time.Second):
			fmt.Println("⚠️  Shutdown timeout, forcing exit")
		}

	case err := <-done:
		if err != nil && err != context.Canceled {
			log.Printf("Application error: %v", err)
			os.Exit(1)
		}
	}
}
