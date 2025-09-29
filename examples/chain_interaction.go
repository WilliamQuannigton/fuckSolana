package examples

import (
	"context"
	"fmt"
	"log"
	"time"

	"solana-go-assignment/internal/config"
	"solana-go-assignment/internal/utils"
	"solana-go-assignment/pkg/chain"

	"github.com/gagliardetto/solana-go"
)

func RunChainInteractionDemo() {
	ctx := context.Background()

	// Get configuration
	cfg := config.GetDefaultConfig()
	fmt.Printf("🌐 Connecting to Solana %s network\n", cfg.Network)
	fmt.Printf("📡 RPC Endpoint: %s\n\n", cfg.RPCEndpoint)

	// Create client
	client, err := chain.NewClient(cfg.RPCEndpoint, cfg.WSEndpoint, cfg.Network)
	if err != nil {
		log.Fatalf("Failed to create client: %v", err)
	}
	defer client.Close()

	// Demonstrate basic chain interactions
	fmt.Println("=== Solana Chain Interaction Demo ===\n")

	// 1. Get latest block information
	fmt.Println("1. 📦 Latest Block Information")
	err = demonstrateBlockQuery(ctx, client)
	if err != nil {
		log.Printf("Block query error: %v", err)
	}
	fmt.Println()

	// 2. Query account balances
	fmt.Println("2. 💰 Account Balance Queries")
	err = demonstrateBalanceQuery(ctx, client)
	if err != nil {
		log.Printf("Balance query error: %v", err)
	}
	fmt.Println()

	// 3. Create transfer transaction (simulation)
	fmt.Println("3. 🔄 Transfer Transaction Creation")
	err = demonstrateTransferCreation(ctx, client)
	if err != nil {
		log.Printf("Transfer creation error: %v", err)
	}
	fmt.Println()

	fmt.Println("✅ Chain interaction demo completed!")
}

// demonstrateBlockQuery shows how to query blockchain information
func demonstrateBlockQuery(ctx context.Context, client *chain.Client) error {
	// Get current slot
	slot, err := client.GetSlot(ctx)
	if err != nil {
		return fmt.Errorf("failed to get current slot: %w", err)
	}

	fmt.Printf("   Current Slot: %d\n", slot)

	// Get latest blockhash
	blockInfo, err := client.GetLatestBlockhash(ctx)
	if err != nil {
		return fmt.Errorf("failed to get latest blockhash: %w", err)
	}

	fmt.Printf("   Latest Blockhash: %s\n", blockInfo.Blockhash)

	// Get detailed block information for current slot
	detailedBlock, err := client.GetBlockInfo(ctx, slot)
	if err != nil {
		// Current slot might not be finalized yet, try previous slot
		if slot > 0 {
			detailedBlock, err = client.GetBlockInfo(ctx, slot-1)
		}
		if err != nil {
			return fmt.Errorf("failed to get block info: %w", err)
		}
	}

	fmt.Printf("   Block Slot: %d\n", detailedBlock.Slot)
	fmt.Printf("   Parent Slot: %d\n", detailedBlock.ParentSlot)
	fmt.Printf("   Timestamp: %s\n", utils.TimestampToTime(detailedBlock.Timestamp).Format(time.RFC3339))
	fmt.Printf("   Transaction Count: %d\n", detailedBlock.TransactionCount)

	return nil
}

// demonstrateBalanceQuery shows how to query account balances
func demonstrateBalanceQuery(ctx context.Context, client *chain.Client) error {
	// Define some well-known accounts to query
	accounts := []struct {
		name    string
		address string
	}{
		{"System Program", "11111111111111111111111111111111"},
		{"SOL Token Program", "TokenkegQfeZyiNwAJbNbGKPFXCWuBvf9Ss623VQ5DA"},
		{"Serum DEX Program", "9WzDXwBbmkg8ZTbNMqUxvQRAyrZzDsGYdLVL9zYtAWWM"},
	}

	for _, acc := range accounts {
		fmt.Printf("   📊 %s (%s)\n", acc.name, utils.FormatAddress(solana.MustPublicKeyFromBase58(acc.address)))

		accountInfo, err := client.GetAccountBalance(ctx, acc.address)
		if err != nil {
			fmt.Printf("      ❌ Error: %v\n", err)
			continue
		}

		fmt.Printf("      Balance: %s (%s)\n",
			utils.FormatSOL(accountInfo.Balance),
			utils.FormatLamports(accountInfo.Balance))
		fmt.Printf("      Owner: %s\n", utils.FormatAddress(solana.MustPublicKeyFromBase58(accountInfo.Owner)))
		fmt.Printf("      Executable: %t\n", accountInfo.Executable)

		// Generate explorer link
		explorerURL := utils.GenerateExplorerURL(acc.address, "account", client.GetNetwork())
		fmt.Printf("      🔗 Explorer: %s\n", explorerURL)
		fmt.Println()
	}

	return nil
}

// demonstrateTransferCreation shows how to create transfer transactions
func demonstrateTransferCreation(ctx context.Context, client *chain.Client) error {
	// Generate test keypairs (for demonstration only)
	fromKeypair := solana.NewWallet()
	toKeypair := solana.NewWallet()

	fmt.Printf("   From Address: %s\n", fromKeypair.PublicKey())
	fmt.Printf("   To Address: %s\n", toKeypair.PublicKey())

	// Amount to transfer (0.1 SOL)
	transferAmount := utils.SOLToLamports(0.1)
	fmt.Printf("   Transfer Amount: %s\n", utils.FormatSOL(transferAmount))

	// Create transfer transaction
	tx, err := client.CreateTransferTransaction(
		ctx,
		fromKeypair.PrivateKey,
		toKeypair.PublicKey(),
		transferAmount,
	)
	if err != nil {
		return fmt.Errorf("failed to create transfer transaction: %w", err)
	}

	fmt.Printf("   ✅ Transaction created successfully\n")
	fmt.Printf("   Transaction Message: %d instructions\n", len(tx.Message.Instructions))
	fmt.Printf("   Recent Blockhash: %s\n", tx.Message.RecentBlockhash)
	fmt.Printf("   Fee Payer: %s\n", tx.Message.AccountKeys[0])

	// Note: We don't actually send this transaction since the accounts have no balance
	fmt.Printf("   📝 Note: Transaction not sent (demo accounts have no balance)\n")

	// Show transaction structure
	fmt.Printf("   📋 Transaction Structure:\n")
	fmt.Printf("      - Instructions: %d\n", len(tx.Message.Instructions))
	fmt.Printf("      - Account Keys: %d\n", len(tx.Message.AccountKeys))
	fmt.Printf("      - Signatures Required: %d\n", int(tx.Message.Header.NumRequiredSignatures))

	return nil
}

// Example of sending an actual transaction (requires funded account)
func demonstrateActualTransfer(ctx context.Context, client *chain.Client, fromPrivateKey string, toAddress string, amount float64) error {
	// Parse private key
	privateKey, err := solana.PrivateKeyFromBase58(fromPrivateKey)
	if err != nil {
		return fmt.Errorf("invalid private key: %w", err)
	}

	// Parse destination address
	toPublicKey, err := solana.PublicKeyFromBase58(toAddress)
	if err != nil {
		return fmt.Errorf("invalid destination address: %w", err)
	}

	// Convert SOL to lamports
	lamports := utils.SOLToLamports(amount)

	// Check sender balance
	fromAccount, err := client.GetAccountBalance(ctx, privateKey.PublicKey().String())
	if err != nil {
		return fmt.Errorf("failed to get sender balance: %w", err)
	}

	if fromAccount.Balance < lamports {
		return fmt.Errorf("insufficient balance: have %s, need %s",
			utils.FormatSOL(fromAccount.Balance),
			utils.FormatSOL(lamports))
	}

	// Create and send transaction
	tx, err := client.CreateTransferTransaction(ctx, privateKey, toPublicKey, lamports)
	if err != nil {
		return fmt.Errorf("failed to create transaction: %w", err)
	}

	// Send and confirm transaction
	result, err := client.SendAndConfirmTransaction(ctx, tx)
	if err != nil {
		return fmt.Errorf("transaction failed: %w", err)
	}

	fmt.Printf("✅ Transaction successful!\n")
	fmt.Printf("   Signature: %s\n", result.Signature)

	// Generate explorer link
	explorerURL := utils.GenerateExplorerURL(result.Signature, "tx", client.GetNetwork())
	fmt.Printf("   🔗 Explorer: %s\n", explorerURL)

	return nil
}
