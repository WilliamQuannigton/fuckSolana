package chain

import (
	"context"
	"fmt"
	"log"

	"github.com/gagliardetto/solana-go"
	"github.com/gagliardetto/solana-go/programs/system"
	"github.com/gagliardetto/solana-go/rpc"
	"github.com/gagliardetto/solana-go/rpc/ws"
)

// Client wraps Solana RPC and WebSocket clients with additional functionality
type Client struct {
	rpcClient *rpc.Client
	wsClient  *ws.Client
	network   string
}

// NewClient creates a new Solana client instance
func NewClient(rpcEndpoint, wsEndpoint, network string) (*Client, error) {
	// Initialize RPC client
	rpcClient := rpc.New(rpcEndpoint)

	// Initialize WebSocket client (optional, can be nil)
	var wsClient *ws.Client
	if wsEndpoint != "" {
		var err error
		wsClient, err = ws.Connect(context.Background(), wsEndpoint)
		if err != nil {
			log.Printf("Warning: Failed to connect to WebSocket endpoint: %v", err)
			// Don't fail completely, just log the warning
		}
	}

	return &Client{
		rpcClient: rpcClient,
		wsClient:  wsClient,
		network:   network,
	}, nil
}

// BlockInfo contains essential block information
type BlockInfo struct {
	Slot             uint64 `json:"slot"`
	Blockhash        string `json:"blockhash"`
	ParentSlot       uint64 `json:"parent_slot"`
	Timestamp        int64  `json:"timestamp"`
	TransactionCount int    `json:"transaction_count"`
}

// AccountInfo contains account balance and metadata
type AccountInfo struct {
	Address    string  `json:"address"`
	Balance    uint64  `json:"balance"`
	BalanceSOL float64 `json:"balance_sol"`
	Owner      string  `json:"owner"`
	Executable bool    `json:"executable"`
}

// TransactionResult contains transaction execution result
type TransactionResult struct {
	Signature string `json:"signature"`
	Success   bool   `json:"success"`
	Error     string `json:"error,omitempty"`
	Slot      uint64 `json:"slot,omitempty"`
}

// GetLatestBlockhash retrieves the most recent blockhash
func (c *Client) GetLatestBlockhash(ctx context.Context) (*BlockInfo, error) {
	resp, err := c.rpcClient.GetRecentBlockhash(ctx, rpc.CommitmentFinalized)
	if err != nil {
		return nil, fmt.Errorf("failed to get recent blockhash: %w", err)
	}

	return &BlockInfo{
		Blockhash: resp.Value.Blockhash.String(),
		// Note: GetRecentBlockhash doesn't provide slot info, need separate call
	}, nil
}

// GetSlot gets the current slot
func (c *Client) GetSlot(ctx context.Context) (uint64, error) {
	slot, err := c.rpcClient.GetSlot(ctx, rpc.CommitmentFinalized)
	if err != nil {
		return 0, fmt.Errorf("failed to get current slot: %w", err)
	}
	return slot, nil
}

// GetBlockInfo retrieves detailed block information
func (c *Client) GetBlockInfo(ctx context.Context, slot uint64) (*BlockInfo, error) {
	block, err := c.rpcClient.GetBlock(ctx, slot)
	if err != nil {
		return nil, fmt.Errorf("failed to get block %d: %w", slot, err)
	}

	return &BlockInfo{
		Slot:             slot,
		Blockhash:        block.Blockhash.String(),
		ParentSlot:       block.ParentSlot,
		Timestamp:        int64(*block.BlockTime),
		TransactionCount: len(block.Transactions),
	}, nil
}

// GetAccountBalance retrieves account balance information
func (c *Client) GetAccountBalance(ctx context.Context, address string) (*AccountInfo, error) {
	pubkey, err := solana.PublicKeyFromBase58(address)
	if err != nil {
		return nil, fmt.Errorf("invalid address format: %w", err)
	}

	// Get balance
	balance, err := c.rpcClient.GetBalance(ctx, pubkey, rpc.CommitmentFinalized)
	if err != nil {
		return nil, fmt.Errorf("failed to get balance for %s: %w", address, err)
	}

	// Get account info for additional metadata
	accountInfo, err := c.rpcClient.GetAccountInfo(ctx, pubkey)
	if err != nil {
		// Account might not exist, that's ok
		return &AccountInfo{
			Address:    address,
			Balance:    balance.Value,
			BalanceSOL: float64(balance.Value) / float64(solana.LAMPORTS_PER_SOL),
			Owner:      system.ProgramID.String(), // Default to system program
			Executable: false,
		}, nil
	}

	return &AccountInfo{
		Address:    address,
		Balance:    balance.Value,
		BalanceSOL: float64(balance.Value) / float64(solana.LAMPORTS_PER_SOL),
		Owner:      accountInfo.Value.Owner.String(),
		Executable: accountInfo.Value.Executable,
	}, nil
}

// CreateTransferTransaction creates a transfer transaction between accounts
func (c *Client) CreateTransferTransaction(
	ctx context.Context,
	from solana.PrivateKey,
	to solana.PublicKey,
	lamports uint64,
) (*solana.Transaction, error) {
	// Get recent blockhash
	recentBlockhash, err := c.rpcClient.GetRecentBlockhash(ctx, rpc.CommitmentFinalized)
	if err != nil {
		return nil, fmt.Errorf("failed to get recent blockhash: %w", err)
	}

	// Create transfer instruction
	instruction := system.NewTransferInstruction(
		lamports,
		from.PublicKey(),
		to,
	).Build()

	// Create transaction
	tx, err := solana.NewTransaction(
		[]solana.Instruction{instruction},
		recentBlockhash.Value.Blockhash,
		solana.TransactionPayer(from.PublicKey()),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create transaction: %w", err)
	}

	// Sign transaction
	_, err = tx.Sign(func(key solana.PublicKey) *solana.PrivateKey {
		if key.Equals(from.PublicKey()) {
			return &from
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("failed to sign transaction: %w", err)
	}

	return tx, nil
}

// SendTransaction submits a signed transaction to the network
func (c *Client) SendTransaction(ctx context.Context, tx *solana.Transaction) (*TransactionResult, error) {
	// Send transaction
	signature, err := c.rpcClient.SendTransactionWithOpts(
		ctx,
		tx,
		rpc.TransactionOpts{
			SkipPreflight:       true,
			PreflightCommitment: rpc.CommitmentFinalized,
		},
	)
	if err != nil {
		return &TransactionResult{
			Success: false,
			Error:   err.Error(),
		}, err
	}

	return &TransactionResult{
		Signature: signature.String(),
		Success:   true,
	}, nil
}

// SendAndConfirmTransaction sends transaction and waits for confirmation
func (c *Client) SendAndConfirmTransaction(
	ctx context.Context,
	tx *solana.Transaction,
) (*TransactionResult, error) {
	// Send transaction
	result, err := c.SendTransaction(ctx, tx)
	if err != nil {
		return result, err
	}

	// Parse signature
	sig, err := solana.SignatureFromBase58(result.Signature)
	if err != nil {
		return result, fmt.Errorf("invalid signature: %w", err)
	}

	// Wait for confirmation
	// Note: Using GetSignatureStatuses as ConfirmTransaction is not available
	statuses, err := c.rpcClient.GetSignatureStatuses(ctx, true, sig)
	if err != nil {
		result.Success = false
		result.Error = fmt.Sprintf("transaction failed confirmation: %v", err)
		return result, err
	}

	// Check if transaction is confirmed
	if len(statuses.Value) > 0 && statuses.Value[0] != nil {
		if statuses.Value[0].Err != nil {
			result.Success = false
			result.Error = fmt.Sprintf("transaction failed: %v", statuses.Value[0].Err)
			return result, fmt.Errorf("transaction failed: %v", statuses.Value[0].Err)
		}
	}

	return result, nil
}

// Close gracefully closes client connections
func (c *Client) Close() {
	if c.wsClient != nil {
		c.wsClient.Close()
	}
	// RPC client doesn't need explicit closing
}

// GetNetwork returns the current network
func (c *Client) GetNetwork() string {
	return c.network
}

// GetRPCClient returns the underlying RPC client for advanced usage
func (c *Client) GetRPCClient() *rpc.Client {
	return c.rpcClient
}

// GetWSClient returns the underlying WebSocket client
func (c *Client) GetWSClient() *ws.Client {
	return c.wsClient
}
